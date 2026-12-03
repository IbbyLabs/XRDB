package provider

import (
	"errors"
	"regexp"
	"strings"

	"xrdb_rewrite/internal/logging"
)

// ErrNotConfigured is a source asked to answer without the credential it needs.
var ErrNotConfigured = errors.New("provider: source has no credential")

// IsNotFound reports whether err is a source saying it has no such title.
func IsNotFound(err error) bool {
	return errors.Is(err, errNotFound) || errors.Is(err, ErrEpisodeNotFound) || isNotFound(err)
}

// errorSummaryMax caps ErrorSummary in runes.
const errorSummaryMax = 160

var (
	summaryURL        = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s"']+`)
	summaryCredential = regexp.MustCompile(`(?i)\b(bearer\s+|(?:api[_-]?key|apikey|token|secret|password)\s*[=:]\s*)[^\s&"',;)]+`)
)

// ErrorSummary is err as one short log-safe line: URLs reduced to their host,
// credential-looking values replaced, newlines folded, capped in length.
func ErrorSummary(err error) string {
	if err == nil {
		return ""
	}
	s := redactHTTPErr(err).Error()
	s = summaryURL.ReplaceAllStringFunc(s, logging.RedactURL)
	s = summaryCredential.ReplaceAllString(s, "${1}REDACTED")
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > errorSummaryMax {
		s = string(r[:errorSummaryMax-1]) + "…"
	}
	return s
}
