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

// func ScrubMatch(s string) string {
// 	return strings.TrimSpace(strings.Map(func (i rune) rune {
// 		switch i {
// 		case '+': return ' '
// 		case '*': return ' '
// 		case '(': return ' '
// 		case ')': return ' '
// 		case ':': return ' '
// 		case '^': return ' '
// 		case '-': return ' '
// 		case '{': return ' '
// 		case '}': return ' '
// 		case '"': return ' '
// 		case '.': return ' '
// 		case '#': return ' '
// 		case '\'': return ' '
// 		case '\\': return ' '
// 		case '`': return ' '
// 		case '\x7f': return ' '
// 		case '\x00': return ' '
// 		case '~': return ' '
// 		case '[': return ' '
// 		case ']': return ' '
// 		case '|': return ' '
// 		default: return i
// 		}
// 	}, strings.ToLower(strings.ToValidUTF8(s, " "))))
// }
