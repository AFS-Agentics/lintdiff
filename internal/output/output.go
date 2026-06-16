// Package output formats lintdiff issues for terminal, JSON, and GitHub Actions.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/AFS-Agentics/lintdiff/internal/checks"
)

// Format determines how output is rendered.
type Format string

const (
	FormatTerminal Format = "terminal"
	FormatJSON     Format = "json"
	FormatGitHub   Format = "github"
)

// Options configures output behavior.
type Options struct {
	Format      Format
	Color       bool
	Verbose     bool
	ShowSummary bool
	Writer      io.Writer
}

// DefaultOptions returns sensible defaults.
func DefaultOptions() Options {
	return Options{
		Format:      FormatTerminal,
		Color:       true,
		Verbose:     false,
		ShowSummary: true,
		Writer:      os.Stdout,
	}
}

// Render outputs issues in the requested format.
func Render(issues checks.Issues, opts Options) error {
	switch opts.Format {
	case FormatJSON:
		return renderJSON(issues, opts)
	case FormatGitHub:
		return renderGitHub(issues, opts)
	case FormatTerminal:
		return renderTerminal(issues, opts)
	default:
		return renderTerminal(issues, opts)
	}
}

// renderJSON outputs issues as a JSON array.
func renderJSON(issues checks.Issues, opts Options) error {
	summary := checks.Summarize(issues)

	output := struct {
		Issues  checks.Issues  `json:"issues"`
		Summary checks.Summary `json:"summary"`
	}{
		Issues:  issues,
		Summary: summary,
	}

	enc := json.NewEncoder(opts.Writer)
	enc.SetIndent("", "  ")
	return enc.Encode(output)
}

// renderGitHub outputs issues in GitHub Actions annotation format.
func renderGitHub(issues checks.Issues, opts Options) error {
	for _, issue := range issues {
		severity := "warning"
		if issue.Severity == checks.SeverityError {
			severity = "error"
		}

		title := fmt.Sprintf("lintdiff/%s", issue.Rule)
		message := issue.Message

		message = strings.ReplaceAll(message, "\n", "%0A")
		message = strings.ReplaceAll(message, "\r", "%0D")
		message = strings.ReplaceAll(message, "%", "%25")

		line := issue.Line
		if line <= 0 {
			line = 1
		}

		fmt.Fprintf(opts.Writer, "::%s file=%s,line=%d,title=%s::%s\n",
			severity, issue.File, line, title, message,
		)
	}

	return nil
}

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
)

// renderTerminal outputs issues with optional colorized terminal output.
func renderTerminal(issues checks.Issues, opts Options) error {
	if len(issues) == 0 {
		fmt.Fprintln(opts.Writer, colorGreen+"✓ No issues found."+colorReset)
		return nil
	}

	currentFile := ""
	for _, issue := range issues {
		file := issue.File
		if file == "" {
			file = "(unknown)"
		}

		lineStr := fmt.Sprintf("%d", issue.Line)
		if issue.Line <= 0 {
			lineStr = "-"
		}

		severityStr := string(issue.Severity)
		if severityStr == "" {
			severityStr = "warning"
		}

		// Add blank line between files for readability
		if file != currentFile && currentFile != "" {
			fmt.Fprintln(opts.Writer)
		}
		currentFile = file

		if opts.Color {
			color := colorYellow
			switch issue.Severity {
			case checks.SeverityError:
				color = colorRed
			case checks.SeverityWarning:
				color = colorYellow
			case checks.SeverityInfo:
				color = colorCyan
			}

			fmt.Fprintf(opts.Writer, "%s%s:%s%s:%s %s[%s]%s %s%s%s\n",
				colorBold, file, lineStr, colorReset,
				color,
				severityStr, issue.Rule, colorReset,
				issue.Message, colorDim, colorReset,
			)
		} else {
			fmt.Fprintf(opts.Writer, "%s:%s [%s] %s: %s\n",
				file, lineStr, severityStr, issue.Rule, issue.Message,
			)
		}
	}

	// Print summary
	if opts.ShowSummary {
		summary := checks.Summarize(issues)
		fmt.Fprintln(opts.Writer)
		fmt.Fprintln(opts.Writer, "─── Summary ───────────────────────")
		if opts.Color {
			if summary.Errors > 0 {
				fmt.Fprintf(opts.Writer, "%s%d errors%s\n", colorRed+"● ", summary.Errors, colorReset)
			}
			if summary.Warnings > 0 {
				fmt.Fprintf(opts.Writer, "%s%d warnings%s\n", colorYellow+"● ", summary.Warnings, colorReset)
			}
			if summary.Infos > 0 {
				fmt.Fprintf(opts.Writer, "%s%d info%s\n", colorCyan+"● ", summary.Infos, colorReset)
			}
			fmt.Fprintf(opts.Writer, "%sTotal: %d issues%s\n", colorBold, summary.Total, colorReset)
		} else {
			if summary.Errors > 0 {
				fmt.Fprintf(opts.Writer, "● %d errors\n", summary.Errors)
			}
			if summary.Warnings > 0 {
				fmt.Fprintf(opts.Writer, "● %d warnings\n", summary.Warnings)
			}
			if summary.Infos > 0 {
				fmt.Fprintf(opts.Writer, "● %d info\n", summary.Infos)
			}
			fmt.Fprintf(opts.Writer, "Total: %d issues\n", summary.Total)
		}
	}

	return nil
}
