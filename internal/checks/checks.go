// Package checks analyzes changed lines for quality issues.
package checks

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/AFS-Agentics/lintdiff/internal/diff"
)

// Severity represents the level of an issue.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// Issue represents a single quality issue found in a changed line.
type Issue struct {
	File      string   `json:"file"`
	Line      int      `json:"line"`
	Column    int      `json:"column,omitempty"`
	Severity  Severity `json:"severity"`
	Rule      string   `json:"rule"`
	Message   string   `json:"message"`
	Suggestion string  `json:"suggestion,omitempty"`
}

// Issues is a slice of Issue with sorting.
type Issues []Issue

func (s Issues) Len() int      { return len(s) }
func (s Issues) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s Issues) Less(i, j int) bool {
	if s[i].File != s[j].File {
		return s[i].File < s[j].File
	}
	return s[i].Line < s[j].Line
}

// Sort orders issues by file and line number.
func (s Issues) Sort() {
	sort.Sort(s)
}

// Config configures which checks are performed and their parameters.
type Config struct {
	// StaleDays is the number of days after which a TODO is considered stale.
	StaleDays int

	// MaxBinarySize is the max size in bytes for binary files before warning (default 102400).
	MaxBinarySize int64

	// SkipDebugFiles is a list of file patterns where debug checks are skipped.
	// E.g., "_test.go", "_spec.rb", "_test.py"
	SkipDebugPatterns []string

	// SkipSecretFiles is a list of file patterns where secret checks are skipped.
	SkipSecretPatterns []string

	// SkipTODOFiles is a list of file patterns where TODO checks are skipped.
	SkipTODOPatterns []string

	// SkipBinaryFiles is a list of file patterns where binary checks are skipped.
	SkipBinaryPatterns []string

	// DisabledRules is a set of rules to skip.
	DisabledRules []string

	// EnableAll enables all checks including optional ones.
	EnableAll bool
}

// DefaultConfig returns the default configuration.
func DefaultConfig() Config {
	return Config{
		StaleDays:       30,
		MaxBinarySize:   102400, // 100KB
		SkipDebugPatterns: []string{
			"_test.go",
			"_test.py",
			"_spec.rb",
			"_test.rs",
			"test_*.go",
			"*.test.js",
			"*.spec.js",
			"*_test.py",
		},
		SkipSecretPatterns: []string{
			"*.lock",
			"package-lock.json",
			"yarn.lock",
			"go.sum",
			"*.sum",
		},
	}
}

// Checker performs all enabled checks on a diff result.
type Checker struct {
	config Config
	checks []Check
}

// Check defines the interface for a single quality check.
type Check interface {
	// Name returns the rule name for this check.
	Name() string
	// Run performs the check on the diff result and returns issues found.
	Run(result *diff.Result, config Config) Issues
}

// NewChecker creates a new checker with the given configuration.
func NewChecker(config Config) *Checker {
	c := &Checker{
		config: config,
	}

	// Register built-in checks
	disabled := make(map[string]bool)
	for _, r := range config.DisabledRules {
		disabled[r] = true
	}

	if !disabled["secrets"] {
		c.checks = append(c.checks, &SecretCheck{})
	}
	if !disabled["debug"] {
		c.checks = append(c.checks, &DebugCheck{})
	}
	if !disabled["stale-todos"] {
		c.checks = append(c.checks, &StaleTODO{})
	}
	if !disabled["large-binaries"] {
		c.checks = append(c.checks, &LargeBinaryCheck{})
	}

	return c
}

// Run executes all registered checks and returns sorted results.
func (c *Checker) Run(result *diff.Result) Issues {
	var allIssues Issues

	for _, check := range c.checks {
		issues := check.Run(result, c.config)
		allIssues = append(allIssues, issues...)
	}

	allIssues.Sort()
	return allIssues
}

// Summary groups issues by severity and rule.
type Summary struct {
	Total     int                    `json:"total"`
	ByFile    map[string]int         `json:"by_file"`
	ByRule    map[string]int         `json:"by_rule"`
	BySeverity map[Severity]int      `json:"by_severity"`
	Errors    int                    `json:"errors"`
	Warnings  int                    `json:"warnings"`
	Infos     int                    `json:"infos"`
}

// Summarize creates a summary from a list of issues.
func Summarize(issues Issues) Summary {
	s := Summary{
		ByFile:     make(map[string]int),
		ByRule:     make(map[string]int),
		BySeverity: make(map[Severity]int),
	}
	for _, issue := range issues {
		s.Total++
		s.ByFile[issue.File]++
		s.ByRule[issue.Rule]++
		s.BySeverity[issue.Severity]++
		switch issue.Severity {
		case SeverityError:
			s.Errors++
		case SeverityWarning:
			s.Warnings++
		case SeverityInfo:
			s.Infos++
		}
	}
	return s
}

// String returns a human-readable summary.
func (s Summary) String() string {
	var parts []string
	parts = append(parts, fmt.Sprintf("%d issues total", s.Total))
	if s.Errors > 0 {
		parts = append(parts, fmt.Sprintf("%d errors", s.Errors))
	}
	if s.Warnings > 0 {
		parts = append(parts, fmt.Sprintf("%d warnings", s.Warnings))
	}
	if s.Infos > 0 {
		parts = append(parts, fmt.Sprintf("%d info", s.Infos))
	}
	return strings.Join(parts, ", ")
}

// shouldSkipFile checks if a file path matches any of the skip patterns.
// Supports glob patterns with *, and suffix/prefix matching for bare patterns.
func shouldSkipFile(path string, patterns []string) bool {
	for _, p := range patterns {
		// Pattern with * at start = suffix match (e.g., *_test.go)
		if strings.HasPrefix(p, "*") {
			suffix := strings.TrimPrefix(p, "*")
			if strings.HasSuffix(path, suffix) {
				return true
			}
			continue
		}
		// Pattern with * at end = prefix match (e.g., test_*)
		if strings.HasSuffix(p, "*") {
			prefix := strings.TrimSuffix(p, "*")
			if strings.HasPrefix(path, prefix) {
				return true
			}
			continue
		}
		// Pattern without wildcards: match as suffix (e.g., "_test.go" matches "app_test.go")
		if strings.HasSuffix(path, p) {
			return true
		}
		// Also try exact match
		if path == p {
			return true
		}
	}
	return false
}

// Now returns the current time, useful for testing.
var Now = time.Now
