package lapdb

import (
	"strings"
)

func ScrubMatch(s string) string {
	return strings.Map(func (i rune) rune {
		switch i {
		case '+': return ' '
		case '*': return ' '
		case '(': return ' '
		case ')': return ' '
		case ':': return ' '
		case '^': return ' '
		case '-': return ' '
		case '{': return ' '
		case '}': return ' '
		case '"': return ' '
		case '.': return ' '
		case '\'': return ' '
		default: return i
		}
	}, strings.ToLower(s))
}
