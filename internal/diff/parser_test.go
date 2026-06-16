package diff

import (
	"bytes"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantErr  bool
		wantLen  int // number of files
		wantAdds int // total added lines across all files
	}{
		{
			name: "empty diff",
			input: `diff --git a/file.go b/file.go
index abc..def 100644
--- a/file.go
+++ b/file.go
@@ -1,3 +1,4 @@
 line1
-line2
+new_line2
 line3
+line4
`,
			wantErr:  false,
			wantLen:  1,
			wantAdds: 2,
		},
		{
			name: "multiple files",
			input: `diff --git a/a.go b/a.go
index abc..def 100644
--- a/a.go
+++ b/a.go
@@ -1,1 +1,2 @@
 a
+b
diff --git a/b.go b/b.go
index ghi..jkl 100644
--- a/b.go
+++ b/b.go
@@ -1,1 +1,2 @@
 x
+y
`,
			wantErr:  false,
			wantLen:  2,
			wantAdds: 2,
		},
		{
			name: "no changes",
			input: `diff --git a/a.go b/a.go
index abc..def 100644
--- a/a.go
+++ b/a.go
@@ -1,3 +1,3 @@
 a
 b
 c
`,
			wantErr:  false,
			wantLen:  1,
			wantAdds: 0,
		},
		{
			name: "binary file",
			input: `diff --git a/image.png b/image.png
index abc..def 100644
Binary files /dev/null and b/image.png differ
`,
			wantErr:  false,
			wantLen:  1,
			wantAdds: 0,
		},
		{
			name:    "empty input",
			input:   "",
			wantErr: false,
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := bytes.NewReader([]byte(tt.input))
			result, err := Parse(r)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr = %v", err, tt.wantErr)
				return
			}
			if result == nil {
				t.Fatal("result is nil")
			}
			if len(result.Files) != tt.wantLen {
				t.Errorf("Parse() got %d files, want %d", len(result.Files), tt.wantLen)
			}
			totalAdds := 0
			for _, f := range result.Files {
				totalAdds += len(f.AddedLines)
			}
			if totalAdds != tt.wantAdds {
				t.Errorf("Parse() got %d added lines, want %d", totalAdds, tt.wantAdds)
			}
		})
	}
}

func TestParseHunkHeader(t *testing.T) {
	tests := []struct {
		name   string
		header string
		oldS   int
		oldC   int
		newS   int
		newC   int
	}{
		{"simple", "@@ -1,3 +1,4 @@", 1, 3, 1, 4},
		{"no count", "@@ -2 +2 @@", 2, 1, 2, 1},
		{"large numbers", "@@ -100,50 +105,55 @@", 100, 50, 105, 55},
		{"with context", "@@ -10,7 +10,6 @@ func foo() {", 10, 7, 10, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := parseHunkHeader(tt.header)
			if h.OldStart != tt.oldS || h.OldCount != tt.oldC ||
				h.NewStart != tt.newS || h.NewCount != tt.newC {
				t.Errorf("parseHunkHeader(%q) = {%d,%d,%d,%d}, want {%d,%d,%d,%d}",
					tt.header, h.OldStart, h.OldCount, h.NewStart, h.NewCount,
					tt.oldS, tt.oldC, tt.newS, tt.newC)
			}
		})
	}
}

func TestParseDiffLine(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		wType LineType
		want  string
	}{
		{"added", "+new content", LineAdded, "new content"},
		{"removed", "-old content", LineRemoved, "old content"},
		{"context", " context line", LineContext, "context line"},
		{"empty_added", "+", LineAdded, ""},
		{"empty_context", " ", LineContext, ""},
		{"unknown_type", "not_a_diff_line", LineContext, "not_a_diff_line"},
	}

	hunk := &Hunk{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseDiffLine(tt.line, hunk)
			if got.Type != tt.wType {
				t.Errorf("parseDiffLine(%q) Type = %v, want %v", tt.line, got.Type, tt.wType)
			}
			if got.Content != tt.want {
				t.Errorf("parseDiffLine(%q) Content = %q, want %q", tt.line, got.Content, tt.want)
			}
		})
	}
}

func TestResultMethods(t *testing.T) {
	input := `diff --git a/a.go b/a.go
index abc..def 100644
--- a/a.go
+++ b/a.go
@@ -1,3 +1,4 @@
 a
 b
 c
+d
diff --git a/b.py b/b.py
index ghi..jkl 100644
--- a/b.py
+++ b/b.py
@@ -1,1 +1,2 @@
 x
+y
`
	r := bytes.NewReader([]byte(input))
	result, err := Parse(r)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	t.Run("AddedLines", func(t *testing.T) {
		adds := result.AddedLines()
		if len(adds) != 2 {
			t.Errorf("AddedLines() got %d files, want 2", len(adds))
		}
		if len(adds["a.go"]) != 1 {
			t.Errorf("AddedLines() a.go has %d lines, want 1", len(adds["a.go"]))
		}
		if adds["a.go"][0].Content != "d" {
			t.Errorf("AddedLines() a.go content = %q, want 'd'", adds["a.go"][0].Content)
		}
	})

	t.Run("FileExtensions", func(t *testing.T) {
		exts := result.FileExtensions()
		if exts["a.go"] != ".go" {
			t.Errorf("FileExtensions() a.go = %q, want '.go'", exts["a.go"])
		}
		if exts["b.py"] != ".py" {
			t.Errorf("FileExtensions() b.py = %q, want '.py'", exts["b.py"])
		}
	})

	t.Run("HasFile", func(t *testing.T) {
		if !result.HasFile("a.go") {
			t.Error("HasFile() a.go = false, want true")
		}
		if result.HasFile("nonexistent.go") {
			t.Error("HasFile() nonexistent.go = true, want false")
		}
	})
}

func TestParseGitDiffError(t *testing.T) {
	// This should fail because we're not in a git repo
	_, err := ParseGitDiff(false, 3)
	if err == nil {
		t.Error("ParseGitDiff() expected error outside git repo, got nil")
	}
	if err != nil && !strings.Contains(err.Error(), "git diff failed") {
		t.Errorf("ParseGitDiff() error = %v, expected 'git diff failed'", err)
	}
}
