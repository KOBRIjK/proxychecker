package node

import (
	"strings"
	"unicode"
)

type Node struct {
	Index    int
	Name     string
	Protocol string
	Params   map[string]string
}

// Display keeps untrusted server labels on one bounded terminal line.
func Display(s string) string {
	var out strings.Builder
	n := 0
	for _, r := range s {
		if !unicode.IsPrint(r) {
			continue
		}
		if n == 64 {
			out.WriteRune('…')
			break
		}
		out.WriteRune(r)
		n++
	}
	return strings.TrimSpace(out.String())
}
