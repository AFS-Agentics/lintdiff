package checks

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/AFS-Agentics/lintdiff/internal/diff"
)

// StaleTODO detects TODO/FIXME comments that might be stale.
// It checks for TODO comments and if a date is embedded, flags them
// if they're older than config.StaleDays.
type StaleTODO struct{}

// Name returns "stale-todos".
func (s *StaleTODO) Name() string { return "stale-todos" }

var (
	// Pattern to match TODO/FIXME/HACK/XXX comments
	todoPattern = regexp.MustCompile(`(?i)(TODO|FIXME|HACK|XXX)\s*[:\-]?\s*(.*)$`)

	// Pattern to find embedded dates in TODO comments
	datePattern = regexp.MustCompile(`(\d{4}[-/]\d{1,2}[-/]\d{1,2})`)
)

// Run checks for stale TODO comments in added lines.
func (s *StaleTODO) Run(result *diff.Result, config Config) Issues {
	var issues Issues
	cutoff := Now().AddDate(0, 0, -config.StaleDays)

	for _, file := range result.Files {
		if file.IsBinary || file.IsDeleted {
			continue
		}
		if shouldSkipFile(file.Path, config.SkipTODOPatterns) {
			continue
		}

		for _, line := range file.AddedLines {
			matches := todoPattern.FindStringSubmatch(line.Content)
			if matches == nil {
				continue
			}

			todoText := matches[2]
			todoKeyword := strings.ToUpper(matches[1])

			// Check for embedded date
			dateMatch := datePattern.FindStringSubmatch(todoText)
			if len(dateMatch) > 1 {
				dateStr := dateMatch[1]
				var parsed time.Time
				var err error

				if strings.Contains(dateStr, "/") {
					parsed, err = time.Parse("2006/01/02", dateStr)
				} else {
					parsed, err = time.Parse("2006-01-02", dateStr)
				}

				if err == nil {
					if parsed.Before(cutoff) {
						daysOld := int(Now().Sub(parsed).Hours() / 24)
						issues = append(issues, Issue{
							File:      file.Path,
							Line:      line.LineNum,
							Severity:  SeverityInfo,
							Rule:      "stale-todos",
							Message:   fmt.Sprintf("Stale %s from %s (%s ago)", todoKeyword, dateStr, pluralDays(daysOld)),
							Suggestion: "Review and resolve this TODO, or update the date if still relevant.",
						})
					}
					continue
				}
			}

			// No date found - flag as a general TODO (mild warning)
			issues = append(issues, Issue{
				File:      file.Path,
				Line:      line.LineNum,
				Severity:  SeverityInfo,
				Rule:      "stale-todos",
				Message:   fmt.Sprintf("%s comment without date: %q", todoKeyword, truncate(todoText, 60)),
				Suggestion: "Add a date (YYYY-MM-DD) to track when this TODO was written.",
			})
		}
	}

	return issues
}

func pluralDays(n int) string {
	if n == 1 {
		return "1 day"
	}
	if n < 30 {
		return fmt.Sprintf("%d days", n)
	}
	months := n / 30
	if months < 12 {
		if months == 1 {
			return "1 month"
		}
		return fmt.Sprintf("%d months", months)
	}
	years := months / 12
	if years == 1 {
		return "1 year"
	}
	return fmt.Sprintf("%d years", years)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
