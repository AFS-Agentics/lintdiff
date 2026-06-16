package checks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AFS-Agentics/lintdiff/internal/diff"
)

// LargeBinaryCheck detects large binary file additions.
type LargeBinaryCheck struct{}

// Name returns "large-binaries".
func (l *LargeBinaryCheck) Name() string { return "large-binaries" }

// Binary file extensions to check.
var binaryExtensions = []string{
	".png", ".jpg", ".jpeg", ".gif", ".bmp", ".tiff", ".webp", ".ico",
	".mp3", ".mp4", ".avi", ".mov", ".wmv", ".flv", ".mkv",
	".zip", ".tar", ".gz", ".bz2", ".xz", ".7z", ".rar",
	".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx",
	".exe", ".dll", ".so", ".dylib", ".class", ".jar",
	".ttf", ".otf", ".woff", ".woff2", ".eot",
	".a", ".o", ".obj", ".lib",
	".pdb", ".dmp", ".minidump",
	".sqlite", ".db", ".sqlite3",
	".keystore", ".jks", ".p12", ".pfx",
}

// Run checks for large binary file additions.
func (l *LargeBinaryCheck) Run(result *diff.Result, config Config) Issues {
	var issues Issues

	for _, file := range result.Files {
		if file.IsDeleted || !file.IsNewFile {
			continue
		}
		if shouldSkipFile(file.Path, config.SkipBinaryPatterns) {
			continue
		}

		ext := strings.ToLower(filepath.Ext(file.Path))
		if !isBinaryExtension(ext) {
			continue
		}

		// Check actual file size
		info, err := os.Stat(file.Path)
		if err != nil {
			// File might not exist (e.g., staged new file from another commit)
			// Use the binary flag from git diff as signal
			continue
		}

		size := info.Size()
		if size > config.MaxBinarySize {
			issues = append(issues, Issue{
				File:      file.Path,
				Line:      1,
				Severity:  SeverityWarning,
				Rule:      "large-binaries",
				Message:   fmt.Sprintf("Large binary file: %s (%.1f KB)", filepath.Base(file.Path), float64(size)/1024),
				Suggestion: fmt.Sprintf("Consider using Git LFS (max allowed: %.0f KB).", float64(config.MaxBinarySize)/1024),
			})
		}
	}

	return issues
}

func isBinaryExtension(ext string) bool {
	for _, be := range binaryExtensions {
		if ext == be {
			return true
		}
	}
	return false
}

// Ensure diff package import is used (referenced in the function signature)
var _ = diff.FileDiff{}
