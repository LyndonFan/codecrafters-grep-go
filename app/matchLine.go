package main

import (
	"bytes"
	"fmt"
	"unicode"
	"unicode/utf8"
)

func matchLine(line []byte, pattern string) (bool, error) {
	// todo: make this better for later
	return matchLineChar(line, pattern)
}

func matchLineChar(line []byte, pattern string) (bool, error) {
	switch pattern {
	case "\\d":
		for _, b := range line {
			if unicode.IsDigit(rune(b)) {
				return true, nil
			}
		}
		return false, nil
	case "\\w":
		for _, b := range line {
			if unicode.IsDigit(rune(b)) || unicode.IsLetter(rune(b)) || b == '_' {
				return true, nil
			}
		}
		return false, nil
	default:
		if utf8.RuneCountInString(pattern) != 1 {
			return false, fmt.Errorf("unsupported pattern: %q", pattern)
		}
		return bytes.ContainsAny(line, pattern), nil
	}
}
