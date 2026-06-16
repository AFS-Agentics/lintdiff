package gitignore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultGitIgnore(t *testing.T) {
	m := DefaultGitIgnore()

	tests := []struct {
		path  string
		match bool
	}{
		{"src/main.go", false},
		{"node_modules/package/index.js", true},
		{".git/HEAD", true},
		{"__pycache__/cache.pyc", true},
		{".DS_Store", true},
		{"vendor/pkg/module.go", true},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := m.Match(tt.path)
			if got != tt.match {
				t.Errorf("Match(%q) = %v, want %v", tt.path, got, tt.match)
			}
		})
	}
}

func TestIsBinary(t *testing.T) {
	tests := []struct {
		path  string
		binary bool
	}{
		{"photo.png", true},
		{"document.pdf", true},
		{"archive.zip", true},
		{"main.go", false},
		{"main.py", false},
		{"README.md", false},
		{"noext", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := IsBinary(tt.path)
			if got != tt.binary {
				t.Errorf("IsBinary(%q) = %v, want %v", tt.path, got, tt.binary)
			}
		})
	}
}

func TestNewMatcher(t *testing.T) {
	// Create a temp dir with a .gitignore
	tmpDir := t.TempDir()
	gitignorePath := filepath.Join(tmpDir, ".gitignore")
	if err := os.WriteFile(gitignorePath, []byte("*.log\nbuild/\n!important.log\n"), 0644); err != nil {
		t.Fatalf("failed to write .gitignore: %v", err)
	}

	m, err := NewMatcher(tmpDir)
	if err != nil {
		t.Fatalf("NewMatcher() error = %v", err)
	}
	if m == nil {
		t.Fatal("NewMatcher() returned nil")
	}

	tests := []struct {
		path  string
		match bool
	}{
		{"debug.log", true},
		{"build/output.o", true},
		{"important.log", false}, // negated
		{"main.go", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := m.Match(tt.path)
			if got != tt.match {
				t.Errorf("Match(%q) = %v, want %v", tt.path, got, tt.match)
			}
		})
	}
}

func TestNewMatcherNoGitignore(t *testing.T) {
	tmpDir := t.TempDir()
	m, err := NewMatcher(tmpDir)
	if err != nil {
		t.Fatalf("NewMatcher() error = %v", err)
	}
	if m == nil {
		t.Fatal("NewMatcher() returned nil")
	}
	// Should not match anything
	if m.Match("file.go") {
		t.Error("Match returned true for file without gitignore")
	}
}

func TestIsTextFile(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a text file
	textPath := filepath.Join(tmpDir, "hello.txt")
	if err := os.WriteFile(textPath, []byte("Hello, World!\n"), 0644); err != nil {
		t.Fatalf("failed to write text file: %v", err)
	}

	if !IsTextFile(textPath) {
		t.Error("IsTextFile returned false for text file")
	}

	// Binary file can't easily be created with null bytes via WriteFile (it works)
	binaryPath := filepath.Join(tmpDir, "data.bin")
	if err := os.WriteFile(binaryPath, []byte{0x00, 0x01, 0x02, 0x03}, 0644); err != nil {
		t.Fatalf("failed to write binary file: %v", err)
	}

	if IsTextFile(binaryPath) {
		t.Error("IsTextFile returned true for binary file")
	}
}

func TestPatternMatching(t *testing.T) {
	m := &Matcher{}
	patterns := []string{
		"*.pyc",
		"node_modules/",
		"/build",
		"!important.pyc",
	}

	for _, p := range patterns {
		if err := m.addPattern(p); err != nil {
			t.Fatalf("addPattern(%q) error = %v", p, err)
		}
	}

	tests := []struct {
		path  string
		match bool
	}{
		{"file.pyc", true},
		{"sub/dir/cache.pyc", true},
		{"important.pyc", false}, // negated
		{"node_modules/pkg/index.js", true},
		{"build/output.o", true},
		{"src/main.go", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := m.Match(tt.path)
			if got != tt.match {
				t.Errorf("Match(%q) = %v, want %v", tt.path, got, tt.match)
			}
		})
	}
}
