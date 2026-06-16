<p align="center">
  <img src="cover.png" alt="lintdiff — Git diff linter for changed lines" width="100%">
</p>

<h1 align="center">lintdiff</h1>
<p align="center">
  <strong>Git diff linter — scan only what changed</strong>
</p>

<p align="center">
  <a href="#features">Features</a> •
  <a href="#installation">Installation</a> •
  <a href="#usage">Usage</a> •
  <a href="#examples">Examples</a> •
  <a href="#output-formats">Output Formats</a> •
  <a href="#development">Development</a> •
  <a href="#license">License</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/language-Go-blue?logo=go" alt="Go">
  <img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT License">
  <img src="https://img.shields.io/badge/version-0.1.0-green.svg" alt="v0.1.0">
  <img src="https://img.shields.io/badge/platform-macOS%20|%20Linux%20|%20Windows-lightgrey.svg" alt="Cross-platform">
</p>

---

**lintdiff** is a fast, zero-external-dependency Go CLI that scans **only changed lines** in your git diff for quality issues. Unlike traditional linters that scan entire files, lintdiff is sub-second fast, making it perfect for pre-commit hooks and CI pipelines.

## Features

- **🔍 Secret Detection** — Finds hardcoded API keys, tokens, and credentials (AWS, GitHub, Slack, Stripe, JWT, private keys, and more)
- **🐛 Debug Leftovers** — Catches `console.log`, `print()`, `debugger`, `pdb.set_trace()`, `fmt.Print*`, and 20+ other debug patterns per language
- **📅 Stale TODO Detection** — Flags TODO/FIXME comments with dates older than a configurable threshold, plus undated TODOs
- **📦 Large Binary Detection** — Warns about new binary files exceeding size limits
- **🚀 Blazing Fast** — Only processes lines that changed — sub-second even on large repos
- **🎯 Multiple Outputs** — Colorized terminal, JSON (`--format=json`), GitHub Actions annotations (`--format=github`)
- **⚡ Pre-commit Ready** — `lintdiff --staged` checks staged changes, exits with code 1 on issues
- **🔧 Highly Configurable** — Disable individual rules, set staleness thresholds, file-specific skips

## Installation

### Prerequisites

- **Git** — the only dependency
- **Go 1.21+** (only needed for building from source)

### Quick install (binary)

Download the latest binary from the [releases page](https://github.com/AFS-Agentics/lintdiff/releases):

```bash
# macOS / Linux
curl -sSL https://github.com/AFS-Agentics/lintdiff/releases/latest/download/lintdiff-$(uname -s)-$(uname -m) -o /usr/local/bin/lintdiff
chmod +x /usr/local/bin/lintdiff
```

### From source

```bash
git clone https://github.com/AFS-Agentics/lintdiff.git
cd lintdiff
make build
sudo cp lintdiff /usr/local/bin/
```

### Via Go install

```bash
go install github.com/AFS-Agentics/lintdiff@latest
```

## Usage

```
lintdiff [flags]
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--staged` | `false` | Check staged changes (`git diff --cached`) |
| `--format` | `terminal` | Output format: `terminal`, `json`, or `github` |
| `--stale-days` | `30` | Days before a TODO is considered stale |
| `--max-binary` | `102400` | Max binary file size in bytes (100 KB) |
| `--no-color` | `false` | Disable colored output |
| `--verbose` | `false` | Show verbose diagnostics on stderr |
| `--no-summary` | `false` | Hide the summary section |
| `--disable` | `""` | Comma-separated rules to disable: `secrets`, `debug`, `stale-todos`, `large-binaries` |
| `--version` | `false` | Show version information |
| `--help` | `false` | Show help message |

### Exit Codes

| Code | Meaning |
|------|---------|
| `0` | No issues found |
| `1` | Issues found |
| `2` | Error (invalid args, git not available, etc.) |

## Examples

### Basic usage

```bash
# Check working tree changes
lintdiff

# Check staged changes (pre-commit hook)
lintdiff --staged
```

### Output formats

```bash
# JSON output for CI integration
lintdiff --format=json

# GitHub Actions annotations
lintdiff --format=github
```

### Configuration

```bash
# Relax TODO staleness to 90 days
lintdiff --stale-days=90

# Skip secret scanning
lintdiff --disable=secrets

# Skip multiple checks
lintdiff --disable=secrets,debug

# Increase binary size threshold to 1 MB
lintdiff --max-binary=1048576
```

### Pre-commit hook

Add to `.git/hooks/pre-commit`:

```bash
#!/bin/sh
lintdiff --staged --format=terminal
if [ $? -eq 1 ]; then
  echo "❌ lintdiff found issues. Fix them before committing."
  exit 1
fi
```

Make it executable:
```bash
chmod +x .git/hooks/pre-commit
```

## Output Formats

### Terminal (default)

Colorized output with file paths, line numbers, severity, and rule names:

```
main.go:42 [warning] debug: Debug leftover: console.log
hello.py:15 [error] secrets: Possible hardcoded secret: AWS Access Key ID
app.js:8 [info] stale-todos: TODO comment without date: "add error handling"

─── Summary ───────────────────────
● 1 errors
● 1 warnings
● 1 info
Total: 3 issues
```

### JSON

Machine-readable format for CI:

```json
{
  "issues": [
    {
      "file": "main.go",
      "line": 42,
      "severity": "warning",
      "rule": "debug",
      "message": "Debug leftover: console.log",
      "suggestion": "Remove debug statement before committing."
    }
  ],
  "summary": {
    "total": 1,
    "errors": 0,
    "warnings": 1,
    "infos": 0
  }
}
```

### GitHub Actions

Annotation format for PR workflows:

```
::warning file=main.go,line=42,title=lintdiff/debug::Debug leftover: console.log
::error file=hello.py,line=15,title=lintdiff/secrets::Possible hardcoded secret: AWS Access Key ID
```

## Rules

### secrets
Detects hardcoded credentials: AWS keys, GitHub tokens, GitLab tokens, Slack tokens, JWT tokens, private keys, Stripe keys, Heroku API keys, Twilio keys, Google OAuth, and generic API key patterns.

### debug
Detects debug leftovers by file type:
- **JavaScript/TypeScript**: `console.log`, `debugger`
- **Python**: `print()`, `pdb.set_trace()`, `breakpoint()`
- **Go**: `fmt.Sprintf` (non-output use), `log.Fatal`
- **PHP**: `print_r`, `var_dump`, `dd()`
- **Ruby**: `puts`, `p`, `byebug`, `binding.pry`
- **Rust**: `println!`, `dbg!`
- **Java/Kotlin**: `System.out.print`
- **Swift**: `print`, `debugPrint`
- **C/C++**: `printf`, `cout`, `cerr`
- **C#**: `Console.WriteLine`, `Console.Write`

Test files (`*_test.go`, `*_test.py`, `*_spec.rb`, etc.) are automatically skipped.

### stale-todos
Flags TODO/FIXME/HACK/XXX comments:
- With embedded date: warns if older than `--stale-days` (default 30)
- Without date: issues an info-level reminder to add a date

### large-binaries
Warns about newly added binary files exceeding `--max-binary` size (default 100 KB). Suggests using Git LFS.

## Development

### Prerequisites

- Go 1.21+

### Setup

```bash
git clone https://github.com/AFS-Agentics/lintdiff.git
cd lintdiff
make build
```

### Make targets

```bash
make build    # Build the binary
make test     # Run tests with race detection and coverage
make cover    # Run tests and open coverage report
make clean    # Remove build artifacts
make lint     # Run go vet
make help     # Show available targets
```

### Project structure

```
lintdiff/
├── main.go                    # Entry point with CLI flag parsing
├── internal/
│   ├── checks/                # Quality check implementations
│   │   ├── checks.go          # Checker interface, Config, Issue types
│   │   ├── secrets.go         # Hardcoded secret detection
│   │   ├── debug.go           # Debug leftover detection (per language)
│   │   ├── todos.go           # Stale TODO/FIXME comment detection
│   │   └── binary.go          # Large binary file detection
│   ├── diff/                  # Git diff parsing
│   │   └── parser.go          # Parse git diff output into structured hunks
│   ├── gitignore/             # .gitignore pattern matching
│   │   └── matcher.go         # Gitignore file exclusion logic
│   └── output/                # Output formatting
│       └── output.go          # Terminal, JSON, GitHub Actions formatters
├── Makefile                   # Build automation
├── go.mod                     # Go module definition
└── README.md                  # This file
```

## CI/CD Integration

### GitHub Actions

```yaml
name: lintdiff
on: [push, pull_request]
jobs:
  lintdiff:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - name: Run lintdiff
        uses: AFS-Agentics/lintdiff@v0.1.0
        with:
          args: --format=github
```

### Pre-commit (local)

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/AFS-Agentics/lintdiff
    rev: v0.1.0
    hooks:
      - id: lintdiff
        args: [--staged]
```

## License

MIT License — see [LICENSE](LICENSE) for details.

---

<p align="center">
  Built by <strong>AFS Agentics</strong>
</p>
