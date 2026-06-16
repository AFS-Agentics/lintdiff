// Package diff parses git diff output into structured hunks of changed lines.
package diff

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// LineType indicates whether a line was added, removed, or is context.
type LineType int

const (
	LineContext LineType = iota
	LineAdded
	LineRemoved
)

// Line represents a single line from a diff hunk.
type Line struct {
	Type     LineType
	Content  string
	LineNum  int // Original line number (approximate for added lines)
	HunkNum  int
}

// FileDiff represents the diff for a single file.
type FileDiff struct {
	Path       string
	OldPath    string
	Status     string // "modified", "added", "deleted", "renamed"
	IsBinary   bool
	IsNewFile  bool
	IsDeleted  bool
	Hunks      []Hunk
	AddedLines []Line
}

// Hunk represents a contiguous block of changed lines.
type Hunk struct {
	OldStart int
	OldCount int
	NewStart int
	NewCount int
	Header   string
	Lines    []Line
}

// Result holds the complete diff parsing result.
type Result struct {
	Files []FileDiff
}

// ParseGitDiff runs git diff and parses the output.
// If staged is true, runs git diff --cached.
func ParseGitDiff(staged bool, contextLines int) (*Result, error) {
	args := []string{"diff"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "--no-color")

	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("git diff failed: %w", err)
	}

	return Parse(bytes.NewReader(out))
}

// Parse reads raw git diff output and returns structured results.
func Parse(r *bytes.Reader) (*Result, error) {
	result := &Result{}
	scanner := bufio.NewScanner(r)
	// Use a large buffer for binary files
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	var currentFile *FileDiff
	var currentHunk *Hunk
	hunkNum := 0
	addLineCounter := 0
	inHunk := false

	for scanner.Scan() {
		line := scanner.Text()

		switch {
		case strings.HasPrefix(line, "diff --git"):
			// Save previous file
			if currentFile != nil {
				if currentHunk != nil {
					currentFile.Hunks = append(currentFile.Hunks, *currentHunk)
					currentHunk = nil
				}
				result.Files = append(result.Files, *currentFile)
			}

			currentFile = &FileDiff{}
			currentHunk = nil
			inHunk = false
			hunkNum = 0

			// Extract file paths: diff --git a/path b/path
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				currentFile.OldPath = strings.TrimPrefix(parts[2], "a/")
				currentFile.Path = strings.TrimPrefix(parts[3], "b/")
			} else if len(parts) >= 3 {
				currentFile.Path = strings.TrimPrefix(parts[2], "b/")
			}

		case strings.HasPrefix(line, "--- "):
			// Source file header
			continue

		case strings.HasPrefix(line, "+++ "):
			// Destination file header
			continue

		case strings.HasPrefix(line, "new file mode"):
			if currentFile != nil {
				currentFile.IsNewFile = true
				currentFile.Status = "added"
			}

		case strings.HasPrefix(line, "deleted file mode"):
			if currentFile != nil {
				currentFile.IsDeleted = true
				currentFile.Status = "deleted"
			}

		case strings.HasPrefix(line, "rename from"):
			if currentFile != nil {
				currentFile.Status = "renamed"
			}

		case strings.HasPrefix(line, "Binary files") || strings.HasPrefix(line, "GIT binary patch"):
			if currentFile != nil {
				currentFile.IsBinary = true
			}
			inHunk = false

		case strings.HasPrefix(line, "@@"):
			if currentFile == nil {
				continue
			}
			// Save previous hunk
			if currentHunk != nil {
				currentFile.Hunks = append(currentFile.Hunks, *currentHunk)
			}

			inHunk = true
			hunkNum++
			addLineCounter = 0
			currentHunk = parseHunkHeader(line)
			currentHunk.Header = line

		default:
			if currentFile == nil || currentHunk == nil {
				continue
			}
			if !inHunk {
				continue
			}

			// Skip binary content
			if currentFile.IsBinary {
				continue
			}

			diffLine := parseDiffLine(line, currentHunk)
			if diffLine != nil {
				if diffLine.Type == LineAdded {
					addLineCounter++
					diffLine.LineNum = currentHunk.NewStart + addLineCounter - 1
					currentFile.AddedLines = append(currentFile.AddedLines, *diffLine)
				}
				currentHunk.Lines = append(currentHunk.Lines, *diffLine)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error scanning diff: %w", err)
	}

	// Save last file
	if currentFile != nil {
		if currentHunk != nil {
			currentFile.Hunks = append(currentFile.Hunks, *currentHunk)
		}
		result.Files = append(result.Files, *currentFile)
	}

	return result, nil
}

// parseHunkHeader extracts position info from a hunk header like:
// @@ -old,count +new,count @@
func parseHunkHeader(header string) *Hunk {
	h := &Hunk{}
	// Remove the @@ markers
	trimmed := strings.TrimPrefix(header, "@@ ")
	trimmed = strings.TrimSuffix(trimmed, " @@")
	if idx := strings.LastIndex(trimmed, " @@"); idx >= 0 {
		trimmed = trimmed[:idx]
	}

	parts := strings.Split(trimmed, " ")
	if len(parts) >= 2 {
		// Parse old position
		oldPart := strings.TrimPrefix(parts[0], "-")
		if commaIdx := strings.Index(oldPart, ","); commaIdx >= 0 {
			fmt.Sscanf(oldPart, "%d,%d", &h.OldStart, &h.OldCount)
		} else {
			fmt.Sscanf(oldPart, "%d", &h.OldStart)
			h.OldCount = 1
		}

		// Parse new position
		newPart := strings.TrimPrefix(parts[1], "+")
		if commaIdx := strings.Index(newPart, ","); commaIdx >= 0 {
			fmt.Sscanf(newPart, "%d,%d", &h.NewStart, &h.NewCount)
		} else {
			fmt.Sscanf(newPart, "%d", &h.NewStart)
			h.NewCount = 1
		}
	}

	return h
}

// parseDiffLine parses a single diff line.
func parseDiffLine(line string, hunk *Hunk) *Line {
	if len(line) == 0 {
		return &Line{Type: LineContext, Content: ""}
	}

	first := line[0]
	content := line[1:]

	switch first {
	case '+':
		return &Line{
			Type:    LineAdded,
			Content: content,
		}
	case '-':
		return &Line{
			Type:    LineRemoved,
			Content: content,
		}
	case ' ':
		return &Line{
			Type:    LineContext,
			Content: content,
		}
	default:
		// Fallback: could be a hunk header or other
		return &Line{
			Type:    LineContext,
			Content: line,
		}
	}
}

// AddedLines returns all added lines across all files.
func (r *Result) AddedLines() map[string][]Line {
	result := make(map[string][]Line)
	for _, f := range r.Files {
		if len(f.AddedLines) > 0 {
			result[f.Path] = f.AddedLines
		}
	}
	return result
}

// FileExtensions returns a map of file path to its extension.
func (r *Result) FileExtensions() map[string]string {
	exts := make(map[string]string)
	for _, f := range r.Files {
		exts[f.Path] = strings.ToLower(filepath.Ext(f.Path))
	}
	return exts
}

// HasFile returns true if the given file path is in the diff.
func (r *Result) HasFile(path string) bool {
	for _, f := range r.Files {
		if f.Path == path {
			return true
		}
	}
	return false
}
