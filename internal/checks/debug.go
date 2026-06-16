package checks

import (
	"regexp"

	"github.com/AFS-Agentics/lintdiff/internal/diff"
)

// DebugCheck detects debug leftovers like print statements and debugger calls.
type DebugCheck struct{}

// Name returns "debug".
func (d *DebugCheck) Name() string { return "debug" }

// Debug patterns by file type.
var debugPatterns = []struct {
	name    string
	exts    []string // empty means all files
	pattern *regexp.Regexp
}{
	// JavaScript/TypeScript
	{
		name:    "console.log",
		exts:    []string{".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".vue", ".svelte"},
		pattern: regexp.MustCompile(`console\.\s*(log|debug|info|warn|error|trace|dir|table)\s*\(`),
	},
	{
		name:    "debugger statement",
		exts:    []string{".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs"},
		pattern: regexp.MustCompile(`debugger\s*;?`),
	},
	// Python
	{
		name:    "print statement",
		exts:    []string{".py", ".pyw"},
		pattern: regexp.MustCompile(`^\s*print\s*\(`),
	},
	{
		name:    "pdb / debugger",
		exts:    []string{".py", ".pyw"},
		pattern: regexp.MustCompile(`import pdb|pdb\.set_trace|breakpoint\(\)|ipdb\.set_trace`),
	},
	{
		name:    "print_r / var_dump",
		exts:    []string{".php"},
		pattern: regexp.MustCompile(`(print_r|var_dump|var_export)\s*\(`),
	},
	{
		name:    "dd() dump",
		exts:    []string{".php"},
		pattern: regexp.MustCompile(`\bdd\s*\(`),
	},
	// Go
	{
		name:    "fmt.Print debug",
		exts:    []string{".go"},
		pattern: regexp.MustCompile(`fmt\.\s*(Sprintf|Sprint)\s*\(`),
	},
	{
		name:    "log.Fatal debug",
		exts:    []string{".go"},
		pattern: regexp.MustCompile(`log\.\s*(Fatal|Fatalf|Fatalln)\s*\(`),
	},
	// Ruby
	{
		name:    "puts / p / pp",
		exts:    []string{".rb", ".rake"},
		pattern: regexp.MustCompile(`^\s*(puts|p|pp|byebug|binding\.pry)\s`),
	},
	// Java/Kotlin
	{
		name:    "System.out.print",
		exts:    []string{".java", ".kt", ".kts"},
		pattern: regexp.MustCompile(`System\.(out|err)\.(print|println|printf)\s*\(`),
	},
	// Rust
	{
		name:    "println! / dbg!",
		exts:    []string{".rs"},
		pattern: regexp.MustCompile(`(println!|eprintln!|dbg!|print!|eprint!)`),
	},
	// Swift
	{
		name:    "print / debugPrint",
		exts:    []string{".swift"},
		pattern: regexp.MustCompile(`\b(print|debugPrint|dump)\s*\(`),
	},
	// C/C++
	{
		name:    "printf / cerr debug",
		exts:    []string{".c", ".h", ".cpp", ".hpp", ".cc", ".cxx"},
		pattern: regexp.MustCompile(`(printf|fprintf|cout|cerr|clog)\s*\(`),
	},
	// C#
	{
		name:    "Console.WriteLine",
		exts:    []string{".cs"},
		pattern: regexp.MustCompile(`Console\.\s*(WriteLine|Write|Debug|Trace)\(`),
	},
}

// Run checks for debug leftovers in added lines.
func (d *DebugCheck) Run(result *diff.Result, config Config) Issues {
	var issues Issues

	for _, file := range result.Files {
		if file.IsBinary || file.IsDeleted {
			continue
		}
		if shouldSkipFile(file.Path, config.SkipDebugPatterns) {
			continue
		}

		ext := filepathExt(file.Path)

		for _, line := range file.AddedLines {
			for _, dp := range debugPatterns {
				// Check if the pattern applies to this file type
				if len(dp.exts) > 0 && !stringInSlice(ext, dp.exts) {
					continue
				}
				if dp.pattern.MatchString(line.Content) {
					issues = append(issues, Issue{
						File:      file.Path,
						Line:      line.LineNum,
						Severity:  SeverityWarning,
						Rule:      "debug",
						Message:   "Debug leftover: " + dp.name,
						Suggestion: "Remove debug statement before committing.",
					})
				}
			}
		}
	}

	return issues
}

// filepathExt returns the file extension including the dot.
func filepathExt(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return path[i:]
		}
		if path[i] == '/' || path[i] == '\\' {
			break
		}
	}
	return ""
}

// stringInSlice checks if a string is in a slice.
func stringInSlice(s string, slice []string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}
