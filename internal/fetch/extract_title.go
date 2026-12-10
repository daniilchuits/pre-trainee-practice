package fetch

import (
	"regexp"
	"strings"
)

var titleRegexp = regexp.MustCompile(`(?is)<title\b[^>]*>(.*?)</title\s*>`)

func extractTitle(body []byte) string {
	matches := titleRegexp.FindSubmatch(body)

	if len(matches) < 2 {
		return ""
	}

	return strings.TrimSpace(string(matches[1]))
}
