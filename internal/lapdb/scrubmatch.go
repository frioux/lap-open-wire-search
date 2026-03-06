package lapdb

import (
	"regexp"
	"strings"
)

var re = regexp.MustCompile("[^a-z0-9]+")

func ScrubMatch(s string) string {
	return strings.TrimSpace(
		re.ReplaceAllString(
			strings.ToLower(
				strings.ToValidUTF8(s, " "),
			),
		" "),
	)
}
