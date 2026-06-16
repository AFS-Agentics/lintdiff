// lintdiff is a git diff linter that scans ONLY changed lines for quality issues.
//
// It checks for:
//   - Hardcoded secrets (API keys, tokens, passwords)
//   - Debug leftovers (console.log, print(), debugger, etc.)
//   - Stale TODO/FIXME comments
//   - Large binary file additions
//
// Usage:
//
//	lintdiff                    # Check working tree changes
//	lintdiff --staged           # Check staged changes (pre-commit hook)
//	lintdiff --format=json      # JSON output
//	lintdiff --format=github    # GitHub Actions annotations
//	lintdiff --help             # Show help
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/AFS-Agentics/lintdiff/internal/checks"
	"github.com/AFS-Agentics/lintdiff/internal/diff"
	"github.com/AFS-Agentics/lintdiff/internal/output"
)

var (
	// Build info, set via ldflags at build time
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	os.Exit(run())
}

func run() int {
	// CLI flags
	staged := flag.Bool("staged", false, "Check staged changes (git diff --cached)")
	format := flag.String("format", "terminal", "Output format: terminal, json, github")
	staleDays := flag.Int("stale-days", 30, "Number of days before a TODO is considered stale")
	maxBinary := flag.Int64("max-binary", 102400, "Maximum binary file size in bytes before warning")
	noColor := flag.Bool("no-color", false, "Disable colored output")
	verbose := flag.Bool("verbose", false, "Verbose output")
	noSummary := flag.Bool("no-summary", false, "Hide summary at the end")
	showVersion := flag.Bool("version", false, "Show version information")
	disableRules := flag.String("disable", "", "Comma-separated list of rules to disable: secrets,debug,stale-todos,large-binaries")
	flag.Usage = printUsage
	flag.Parse()

	if *showVersion {
		fmt.Printf("lintdiff %s (commit: %s, built: %s)\n", version, commit, date)
		return 0
	}

	// Validate format
	var outFormat output.Format
	switch strings.ToLower(*format) {
	case "terminal":
		outFormat = output.FormatTerminal
	case "json":
		outFormat = output.FormatJSON
	case "github":
		outFormat = output.FormatGitHub
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown format %q. Use: terminal, json, or github\n", *format)
		return 2
	}

	// Validate stale-days
	if *staleDays < 0 {
		fmt.Fprintf(os.Stderr, "Error: stale-days must be non-negative\n")
		return 2
	}

	// Build config
	config := checks.DefaultConfig()
	config.StaleDays = *staleDays
	config.MaxBinarySize = *maxBinary

	// Parse disabled rules
	if *disableRules != "" {
		config.DisabledRules = strings.Split(*disableRules, ",")
	}

	// Parse git diff
	diffResult, err := diff.ParseGitDiff(*staged, 3)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 2
	}

	if *verbose {
		fmt.Fprintf(os.Stderr, "Found %d file(s) in diff\n", len(diffResult.Files))
		for _, f := range diffResult.Files {
			fmt.Fprintf(os.Stderr, "  %s (%d added lines)\n", f.Path, len(f.AddedLines))
		}
	}

	// Run checks
	checker := checks.NewChecker(config)
	issues := checker.Run(diffResult)

	if *verbose {
		for _, issue := range issues {
			fmt.Fprintf(os.Stderr, "  [%s] %s:%d - %s\n", issue.Rule, issue.File, issue.Line, issue.Message)
		}
	}

	// Render output
	outOpts := output.DefaultOptions()
	outOpts.Format = outFormat
	outOpts.Color = !*noColor
	outOpts.Verbose = *verbose
	outOpts.ShowSummary = !*noSummary
	outOpts.Writer = os.Stdout

	if err := output.Render(issues, outOpts); err != nil {
		fmt.Fprintf(os.Stderr, "Error rendering output: %v\n", err)
		return 2
	}

	// Exit code: 0=clean, 1=issues found
	if len(issues) > 0 {
		return 1
	}

	return 0
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `lintdiff — Git diff linter for changed lines

Usage:
  lintdiff [flags]

Flags:
  --staged          Check staged changes (git diff --cached) (default: false)
  --format string   Output format: terminal, json, github (default: "terminal")
  --stale-days int  Days before a TODO is stale (default: 30)
  --max-binary int  Max binary file size in bytes (default: 102400, 100KB)
  --no-color        Disable colored output (default: false)
  --verbose         Show verbose diagnostics (default: false)
  --no-summary      Hide summary (default: false)
  --disable string  Comma-separated rules to disable: secrets,debug,stale-todos,large-binaries
  --version         Show version information
  --help            Show this help message

Exit codes:
  0   No issues found
  1   Issues found
  2   Error (invalid args, git not available, etc.)

Examples:
  lintdiff                          Check working tree changes
  lintdiff --staged                 Check staged changes (pre-commit hook)
  lintdiff --format=json            JSON output for CI
  lintdiff --format=github          GitHub Actions annotations
  lintdiff --stale-days=90          Relax TODO staleness check
  lintdiff --disable=secrets        Skip secret scanning
  lintdiff --disable=secrets,debug  Skip multiple checks
`)
}
