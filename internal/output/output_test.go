package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/AFS-Agentics/lintdiff/internal/checks"
)

func TestRenderTerminalEmpty(t *testing.T) {
	var buf bytes.Buffer
	opts := DefaultOptions()
	opts.Writer = &buf
	opts.Color = false

	err := Render(checks.Issues{}, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No issues found") {
		t.Errorf("expected 'No issues found', got: %q", output)
	}
}

func TestRenderTerminalWithIssues(t *testing.T) {
	var buf bytes.Buffer
	issues := checks.Issues{
		{File: "main.go", Line: 10, Severity: checks.SeverityError, Rule: "secrets", Message: "Hardcoded API key"},
		{File: "app.py", Line: 25, Severity: checks.SeverityWarning, Rule: "debug", Message: "print() call"},
	}

	opts := DefaultOptions()
	opts.Writer = &buf
	opts.Color = false

	err := Render(issues, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "main.go:10") {
		t.Errorf("expected main.go:10 in output, got: %q", output)
	}
	if !strings.Contains(output, "app.py:25") {
		t.Errorf("expected app.py:25 in output, got: %q", output)
	}
	if !strings.Contains(output, "Summary") {
		t.Errorf("expected Summary in output, got: %q", output)
	}
}

func TestRenderJSON(t *testing.T) {
	var buf bytes.Buffer
	issues := checks.Issues{
		{File: "test.go", Line: 5, Severity: checks.SeverityWarning, Rule: "debug", Message: "console.log"},
	}

	opts := DefaultOptions()
	opts.Writer = &buf
	opts.Format = FormatJSON

	err := Render(issues, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"file": "test.go"`) {
		t.Errorf("expected JSON with test.go, got: %q", output)
	}

	// Verify it's valid JSON
	var result map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Errorf("invalid JSON output: %v", err)
	}
}

func TestRenderGitHub(t *testing.T) {
	var buf bytes.Buffer
	issues := checks.Issues{
		{File: "src/main.go", Line: 42, Severity: checks.SeverityError, Rule: "secrets", Message: "Hardcoded AWS key"},
		{File: "src/util.py", Line: 0, Severity: checks.SeverityWarning, Rule: "debug", Message: "debug leftover"},
	}

	opts := DefaultOptions()
	opts.Writer = &buf
	opts.Format = FormatGitHub

	err := Render(issues, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "::error file=src/main.go,line=42,title=lintdiff/secrets::") {
		t.Errorf("unexpected GitHub annotation format, got: %q", output)
	}
	if !strings.Contains(output, "::warning file=src/util.py,line=1,title=lintdiff/debug::") {
		t.Errorf("unexpected GitHub annotation format for line=0, got: %q", output)
	}
}

func TestRenderColorized(t *testing.T) {
	var buf bytes.Buffer
	issues := checks.Issues{
		{File: "main.go", Line: 1, Severity: checks.SeverityError, Rule: "secrets", Message: "test"},
	}

	opts := DefaultOptions()
	opts.Writer = &buf
	opts.Color = true

	err := Render(issues, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	output := buf.String()
	// Should have ANSI escape codes
	if !strings.Contains(output, "\033[") {
		t.Errorf("expected ANSI color codes, got plain text: %q", output)
	}
}

func TestRenderEmptyIssuesSummary(t *testing.T) {
	var buf bytes.Buffer
	opts := DefaultOptions()
	opts.Writer = &buf
	opts.Color = false
	opts.ShowSummary = true

	err := Render(checks.Issues{}, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No issues found") {
		t.Errorf("expected clean message, got: %q", output)
	}
}
