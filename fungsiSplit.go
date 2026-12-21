package main

import "strings"

func isWhiteSpace(ch rune)bool{
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

func isDelimiterOrOp (ch rune)bool {
	switch ch {
	case '=', '+', '-', '*', '/', '(', ')', ';':
		return true
	default:
		return false
	}
}

func Splitter(input string) []string {
	var tokens []string
	var current strings.Builder

	for _, ch := range input {
		if isWhiteSpace(ch) {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		} else if isDelimiterOrOp(ch) {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			tokens = append(tokens, string(ch))
		} else {
			current.WriteRune(ch)
		}
	}

	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}
