package main

import "unicode"

func isSingleCharToken(r rune) bool {
	switch r {
	case '=', '+', '-', '*', '/', '(', ')', ';':
		return true
	}
	return false
}

func Split(src string) []string {
	var out []string
	var cur []rune

	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
		}
	}

	for _, r := range src {
		switch {
		case unicode.IsSpace(r):
			flush()
		case isSingleCharToken(r):
			flush()
			out = append(out, string(r))
		default:
			cur = append(cur, r)
		}
	}
	flush()
	return out
}
