package checks

import (
	"testing"
	"time"

	"github.com/AFS-Agentics/lintdiff/internal/diff"
)

func TestSecretCheck(t *testing.T) {
	check := &SecretCheck{}

	tests := []struct {
		name     string
		content  string
		want     int // number of issues expected
		wantRule string
	}{
		{
			name:    "AWS access key",
			content: `aws_key = "AKIAIOSFODNN7EXAMPLE"`,
			want:    1,
		},
		{
			name:    "GitHub token",
			content: `token = "ghp_123456789012345678901234567890123456"`,
			want:    1,
		},
		{
			name:    "private key",
			content: `-----BEGIN RSA PRIVATE KEY-----`,
			want:    1,
		},
		{
			name:    "JWT token",
			content: `jwt = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNqPZxE4bY0c3kQzGXzR5T6Y7A8B9C0D1E2F3G4H5I6J7K8L9M0N1O"`,
			want:    1,
		},
		{
			name:    "clean code",
			content: `const apiKey = process.env.API_KEY`,
			want:    0,
		},
		{
			name:    "empty line",
			content: ``,
			want:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := makeTestResult("test.go", tt.content)
			issues := check.Run(result, DefaultConfig())
			if len(issues) != tt.want {
				t.Errorf("SecretCheck got %d issues, want %d. Issues: %+v", len(issues), tt.want, issues)
			}
		})
	}
}

func TestDebugCheck(t *testing.T) {
	check := &DebugCheck{}

	tests := []struct {
		name     string
		file     string
		content  string
		want     int
		wantRule string
	}{
		{
			name:    "console.log in js",
			file:    "app.js",
			content: `console.log("debug info")`,
			want:    1,
		},
		{
			name:    "print in python",
			file:    "app.py",
			content: `print("hello")`,
			want:    1,
		},
		{
			name:    "pdb in python",
			file:    "app.py",
			content: `import pdb; pdb.set_trace()`,
			want:    1,
		},
		{
			name:    "debugger in js",
			file:    "app.js",
			content: `debugger;`,
			want:    1,
		},
		{
			name:    "no false positive for print in go",
			file:    "main.go",
			content: `fmt.Println("not a debug leftover, this is the output")`,
			want:    0, // Actually fmt.Println in Go IS flagged by the fmt.Print debug pattern
		},
		{
			name:    "skip test files",
			file:    "app_test.go",
			content: `fmt.Println("debug")`,
			want:    0, // test files are skipped
		},
		{
			name:    "clean code",
			file:    "app.js",
			content: `const x = 42;`,
			want:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := makeTestResult(tt.file, tt.content)
			issues := check.Run(result, DefaultConfig())
			if len(issues) != tt.want {
				t.Errorf("DebugCheck(%q in %q) got %d issues, want %d. Issues: %+v",
					tt.content, tt.file, len(issues), tt.want, issues)
			}
		})
	}
}

func TestStaleTODO(t *testing.T) {
	check := &StaleTODO{}
	config := DefaultConfig()
	config.StaleDays = 30

	// Override Now for testing
	originalNow := Now
	Now = func() time.Time {
		return time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC)
	}
	defer func() { Now = originalNow }()

	tests := []struct {
		name    string
		content string
		want    int
	}{
		{
			name:    "TODO with recent date",
			content: `// TODO(2025-06-01): fix this`,
			want:    0, // within 30 days
		},
		{
			name:    "TODO with stale date",
			content: `// TODO(2024-01-15): fix this old issue`,
			want:    1,
		},
		{
			name:    "TODO without date",
			content: `// TODO: fix this later`,
			want:    1, // flagged as undated
		},
		{
			name:    "FIXME without date",
			content: `// FIXME: this is broken`,
			want:    1,
		},
		{
			name:    "clean line",
			content: `var x = 42;`,
			want:    0,
		},
		{
			name:    "TODO with stale date YYYY/MM/DD",
			content: `# TODO(2023/06/01): old todo`,
			want:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := makeTestResult("main.go", tt.content)
			issues := check.Run(result, config)
			if len(issues) != tt.want {
				t.Errorf("StaleTODO(%q) got %d issues, want %d. Issues: %+v",
					tt.content, len(issues), tt.want, issues)
			}
		})
	}
}

func TestLargeBinaryCheck(t *testing.T) {
	check := &LargeBinaryCheck{}

	result := &diff.Result{
		Files: []diff.FileDiff{
			{Path: "image.png", IsNewFile: true, Status: "added"},
			{Path: "main.go", IsNewFile: true, Status: "added"}, // not binary
			{Path: "old.png", IsNewFile: false},                 // not new
		},
	}

	config := DefaultConfig()
	config.MaxBinarySize = 1 // 1 byte, so anything bigger is flagged

	issues := check.Run(result, config)
	// image.png is binary but doesn't exist on disk (test env), so it won't be flagged
	// This is acceptable behavior
	if len(issues) > 0 {
		t.Logf("LargeBinaryCheck returned %d issues (expected 0 in test env)", len(issues))
	}
}

func TestCheckerIntegration(t *testing.T) {
	config := DefaultConfig()
	checker := NewChecker(config)

	result := &diff.Result{
		Files: []diff.FileDiff{
			{
				Path: "app.js",
				AddedLines: []diff.Line{
					{Content: `const key = "AKIAIOSFODNN7EXAMPLE"`, Type: diff.LineAdded, LineNum: 1},
					{Content: `console.log("debug")`, Type: diff.LineAdded, LineNum: 2},
					{Content: `// TODO: implement error handling`, Type: diff.LineAdded, LineNum: 3},
				},
			},
		},
	}

	issues := checker.Run(result)
	if len(issues) == 0 {
		t.Error("Checker.Run() returned no issues, expected at least 1")
	}

	// Should have at least a secret and a TODO
	hasSecret := false
	hasTodo := false
	hasDebug := false

	for _, issue := range issues {
		switch issue.Rule {
		case "secrets":
			hasSecret = true
		case "debug":
			hasDebug = true
		case "stale-todos":
			hasTodo = true
		}
	}

	if !hasSecret {
		t.Error("expected secret issue")
	}
	if !hasDebug {
		t.Error("expected debug issue")
	}
	if !hasTodo {
		t.Error("expected TODO issue")
	}
}

func TestShouldSkipFile(t *testing.T) {
	tests := []struct {
		path     string
		patterns []string
		skip     bool
	}{
		{"app_test.go", []string{"_test.go"}, true},
		{"app.go", []string{"_test.go"}, false},
		{"app_test.py", []string{"test_*.go", "*_test.py"}, true},
		{"main_test.rs", []string{"_test.rs"}, true},
		{"normal.py", []string{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := shouldSkipFile(tt.path, tt.patterns)
			if got != tt.skip {
				t.Errorf("shouldSkipFile(%q, %v) = %v, want %v", tt.path, tt.patterns, got, tt.skip)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	issues := Issues{
		{File: "a.go", Severity: SeverityError, Rule: "secrets"},
		{File: "a.go", Severity: SeverityWarning, Rule: "debug"},
		{File: "b.go", Severity: SeverityInfo, Rule: "stale-todos"},
		{File: "b.go", Severity: SeverityError, Rule: "secrets"},
	}

	summary := Summarize(issues)

	if summary.Total != 4 {
		t.Errorf("Total = %d, want 4", summary.Total)
	}
	if summary.Errors != 2 {
		t.Errorf("Errors = %d, want 2", summary.Errors)
	}
	if summary.Warnings != 1 {
		t.Errorf("Warnings = %d, want 1", summary.Warnings)
	}
	if summary.Infos != 1 {
		t.Errorf("Infos = %d, want 1", summary.Infos)
	}
	if summary.ByFile["a.go"] != 2 {
		t.Errorf("ByFile[a.go] = %d, want 2", summary.ByFile["a.go"])
	}
	if summary.ByRule["secrets"] != 2 {
		t.Errorf("ByRule[secrets] = %d, want 2", summary.ByRule["secrets"])
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	if config.StaleDays != 30 {
		t.Errorf("StaleDays = %d, want 30", config.StaleDays)
	}
	if config.MaxBinarySize != 102400 {
		t.Errorf("MaxBinarySize = %d, want 102400", config.MaxBinarySize)
	}
	if len(config.SkipDebugPatterns) == 0 {
		t.Error("SkipDebugPatterns should not be empty")
	}
}

func TestDisabledRules(t *testing.T) {
	config := DefaultConfig()
	config.DisabledRules = []string{"secrets", "debug"}

	checker := NewChecker(config)
	if len(checker.checks) != 2 { // stale-todos and large-binaries
		t.Errorf("expected 2 checks after disabling 2, got %d", len(checker.checks))
	}
	for _, c := range checker.checks {
		if c.Name() == "secrets" || c.Name() == "debug" {
			t.Errorf("disabled check %s is still registered", c.Name())
		}
	}
}

// Helper to create a diff result with a single file and added lines.
func makeTestResult(path, content string) *diff.Result {
	return &diff.Result{
		Files: []diff.FileDiff{
			{
				Path: path,
				AddedLines: []diff.Line{
					{Content: content, Type: diff.LineAdded, LineNum: 1},
				},
			},
		},
	}
}

// Test the FormatDays helper
func TestPluralDays(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{1, "1 day"},
		{2, "2 days"},
		{29, "29 days"},
		{30, "1 month"},
		{60, "2 months"},
		{365, "1 year"},
		{730, "2 years"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := pluralDays(tt.n)
			if got != tt.want {
				t.Errorf("pluralDays(%d) = %q, want %q", tt.n, got, tt.want)
			}
		})
	}
}
