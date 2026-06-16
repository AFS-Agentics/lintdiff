package checks

import (
	"regexp"

	"github.com/AFS-Agentics/lintdiff/internal/diff"
)

// SecretCheck detects hardcoded secrets, API keys, and tokens.
type SecretCheck struct{}

// Name returns "secrets".
func (s *SecretCheck) Name() string { return "secrets" }

// Patterns for common secret formats.
var secretPatterns = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{
		name:    "AWS Access Key ID",
		pattern: regexp.MustCompile(`(?:^|[^A-Za-z0-9/+=])(AKIA[0-9A-Z]{16})(?:$|[^A-Za-z0-9/+=])`),
	},
	{
		name:    "AWS Secret Access Key",
		pattern: regexp.MustCompile(`(?:^|[^A-Za-z0-9/+=])((?i)aws(.{0,20})?(?-i)secret|secret(.{0,20})?access.key)[^A-Za-z0-9/+=].{0,40}`),
	},
	{
		name:    "GitHub Token",
		pattern: regexp.MustCompile(`(?:^|[^A-Za-z0-9/+=])(ghp_[0-9a-zA-Z]{36}|gho_[0-9a-zA-Z]{36}|ghu_[0-9a-zA-Z]{36}|ghs_[0-9a-zA-Z]{36}|ghr_[0-9a-zA-Z]{36})(?:$|[^A-Za-z0-9/+=])`),
	},
	{
		name:    "GitLab Token",
		pattern: regexp.MustCompile(`(?:^|[^A-Za-z0-9/+=])(glpat-[0-9a-zA-Z\-_]{20,})(?:$|[^A-Za-z0-9/+=])`),
	},
	{
		name:    "Slack Token",
		pattern: regexp.MustCompile(`(?:^|[^A-Za-z0-9/+=])(xox[baprs]-[0-9a-zA-Z\-]{10,60})(?:$|[^A-Za-z0-9/+=])`),
	},
	{
		name:    "Generic API Key",
		pattern: regexp.MustCompile(`(?:^|[^A-Za-z0-9/+=])(?:(?i)api[_-]?key|apikey|api[_-]?secret|api_secret)[^A-Za-z0-9/+=]['"]?[=:]['"]?[0-9a-zA-Z\-_]{16,}(?:$|[^A-Za-z0-9/+=])`),
	},
	{
		name:    "Private Key",
		pattern: regexp.MustCompile(`-----BEGIN (?:RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----`),
	},
	{
		name:    "JWT Token",
		pattern: regexp.MustCompile(`eyJ[a-zA-Z0-9\-_]{10,}\.[a-zA-Z0-9\-_]{10,}\.[a-zA-Z0-9\-_]{10,}`),
	},
	{
		name:    "Heroku API Key",
		pattern: regexp.MustCompile(`(?:^|[^A-Za-z0-9/+=])([hH][eE][rR][oO][kK][uU].{0,10}[aA][pP][iI].{0,10}[kK][eE][yY].{0,10})(?:$|[^A-Za-z0-9/+=])`),
	},
	{
		name:    "Stripe API Key",
		pattern: regexp.MustCompile(`(?:^|[^A-Za-z0-9/+=])(sk_live_[0-9a-zA-Z\-_]{20,}|pk_live_[0-9a-zA-Z\-_]{20,})(?:$|[^A-Za-z0-9/+=])`),
	},
	{
		name:    "Twilio API Key",
		pattern: regexp.MustCompile(`(?:^|[^A-Za-z0-9/+=])(SK[0-9a-fA-F]{32})(?:$|[^A-Za-z0-9/+=])`),
	},
	{
		name:    "Google OAuth / Service Account",
		pattern: regexp.MustCompile(`"[0-9]{12,}-[a-zA-Z0-9_]{12,}\.apps\.googleusercontent\.com"`),
	},
}

// Run checks for secrets in added lines.
func (s *SecretCheck) Run(result *diff.Result, config Config) Issues {
	var issues Issues

	for _, file := range result.Files {
		if file.IsBinary || file.IsDeleted {
			continue
		}
		if shouldSkipFile(file.Path, config.SkipSecretPatterns) {
			continue
		}

		for _, line := range file.AddedLines {
			for _, sp := range secretPatterns {
				if sp.pattern.MatchString(line.Content) {
					issues = append(issues, Issue{
						File:      file.Path,
						Line:      line.LineNum,
						Severity:  SeverityError,
						Rule:      "secrets",
						Message:   "Possible hardcoded secret: " + sp.name,
						Suggestion: "Remove the secret from code. Use environment variables or a secrets manager.",
					})
				}
			}
		}
	}

	return issues
}
