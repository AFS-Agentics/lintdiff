// Package gitignore provides .gitignore pattern matching for file exclusion.
package gitignore

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Matcher checks if a file path matches .gitignore patterns.
type Matcher struct {
	patterns []pattern
}

type pattern struct {
	raw       string
	prefix    string
	suffix    string
	isNegate  bool
	isLiteral bool
	isDirOnly bool
}

// NewMatcher creates a Matcher by parsing .gitignore files starting from the
// given directory and walking up to the root.
func NewMatcher(dir string) (*Matcher, error) {
	m := &Matcher{}

	// Try to load .gitignore from the current directory up to root
	current := dir
	for {
		gitignorePath := filepath.Join(current, ".gitignore")
		if _, err := os.Stat(gitignorePath); err == nil {
			if err := m.loadFile(gitignorePath); err != nil {
				return nil, fmt.Errorf("loading %s: %w", gitignorePath, err)
			}
		}

		// Check if we've reached the root
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	// Also load .git/info/exclude
	gitInfoExclude := filepath.Join(dir, ".git", "info", "exclude")
	if _, err := os.Stat(gitInfoExclude); err == nil {
		if err := m.loadFile(gitInfoExclude); err != nil {
			return nil, fmt.Errorf("loading %s: %w", gitInfoExclude, err)
		}
	}

	return m, nil
}

// loadFile parses a single gitignore-format file.
func (m *Matcher) loadFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if err := m.addPattern(line); err != nil {
			return err
		}
	}

	return scanner.Err()
}

// addPattern parses a single gitignore pattern line.
func (m *Matcher) addPattern(line string) error {
	// Skip empty lines and comments
	if line == "" || strings.HasPrefix(line, "#") {
		return nil
	}

	p := pattern{raw: line}

	// Check for negation
	if strings.HasPrefix(line, "!") {
		p.isNegate = true
		line = line[1:]
	}

	// Check for directory-only marker
	if strings.HasSuffix(line, "/") {
		p.isDirOnly = true
		line = strings.TrimSuffix(line, "/")
	}

	// Check for leading slash (anchored to root)
	if strings.HasPrefix(line, "/") {
		p.isLiteral = true
		line = line[1:]
	}

	// Handle glob patterns
	if strings.Contains(line, "**") {
		// Double-star pattern
		p.prefix = strings.ReplaceAll(line, "**", "")
		p.suffix = p.prefix
	} else if strings.HasPrefix(line, "*") {
		p.suffix = line[1:]
	} else if strings.HasSuffix(line, "*") {
		p.prefix = line[:len(line)-1]
	} else {
		p.prefix = line
		p.suffix = line
	}

	p.raw = line
	m.patterns = append(m.patterns, p)
	return nil
}

// Match checks if a file path matches any .gitignore pattern.
// Returns true if the file should be ignored.
func (m *Matcher) Match(path string) bool {
	// Normalize path separators
	path = filepath.ToSlash(path)

	matched := false
	for _, p := range m.patterns {
		if p.match(path) {
			if p.isNegate {
				matched = false
			} else {
				matched = true
			}
		}
	}

	return matched
}

// match checks if a path matches this specific pattern.
func (p *pattern) match(path string) bool {
	pattern := p.raw

	// Simple exact match
	if path == pattern {
		return true
	}

	// Suffix match (e.g., "*.py")
	if strings.HasPrefix(p.raw, "*") {
		suffix := p.raw[1:]
		return strings.HasSuffix(path, suffix)
	}

	// Prefix match (e.g., "build/")
	if strings.HasSuffix(p.raw, "/") || strings.HasSuffix(p.raw, "/**") {
		prefix := strings.TrimSuffix(p.raw, "/**")
		prefix = strings.TrimSuffix(prefix, "/")
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	// Directory match (e.g., "__pycache__/")
	if strings.HasSuffix(p.raw, "/") {
		dir := strings.TrimSuffix(p.raw, "/")
		if strings.HasPrefix(path, dir+"/") || path == dir {
			return true
		}
	}

	// Contains match (e.g., "node_modules")
	if !strings.Contains(p.raw, "/") && !strings.Contains(p.raw, "*") {
		// Pattern without slash matches anywhere in the path
		if strings.Contains(path, "/"+p.raw) || strings.HasPrefix(path, p.raw) {
			return true
		}
		return false
	}

	return false
}

// IsBinary checks if a file path has a binary extension.
func IsBinary(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	binaryExts := []string{
		".png", ".jpg", ".jpeg", ".gif", ".bmp", ".ico", ".webp", ".tiff",
		".mp3", ".mp4", ".avi", ".mov", ".wmv", ".flv", ".mpeg", ".mkv",
		".zip", ".tar", ".gz", ".bz2", ".xz", ".7z", ".rar", ".zst",
		".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx",
		".exe", ".dll", ".so", ".dylib", ".class", ".jar",
		".ttf", ".otf", ".woff", ".woff2", ".eot",
		".a", ".o", ".obj", ".lib",
		".pdb", ".dmp",
		".sqlite", ".db", ".sqlite3",
		".keystore", ".jks", ".p12", ".pfx",
	}
	for _, be := range binaryExts {
		if ext == be {
			return true
		}
	}
	return false
}

// IsTextFile checks if a file appears to be text by reading the first few bytes.
func IsTextFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil {
		return false
	}

	// Check for null bytes (binary indicator)
	for i := 0; i < n; i++ {
		if buf[i] == 0 {
			return false
		}
	}

	return true
}

// DefaultGitIgnore returns a matcher that ignores common patterns.
func DefaultGitIgnore() *Matcher {
	m := &Matcher{}
	defaultPatterns := []string{
		".git/",
		"node_modules/",
		"vendor/",
		".venv/",
		"venv/",
		"__pycache__/",
		"*.pyc",
		"*.pyo",
		".DS_Store",
		"Thumbs.db",
		"*.exe",
		"*.dll",
		"*.so",
		"*.dylib",
		"*.class",
		"*.jar",
		"target/",
		"build/",
		"dist/",
	}

	for _, pattern := range defaultPatterns {
		m.addPattern(pattern)
	}
	return m
}
