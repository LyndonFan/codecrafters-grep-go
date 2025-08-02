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
	var checkFunc func(rune) bool
	switch pattern {
	case "\\d":
		checkFunc = unicode.IsDigit
	case "\\w":
		checkFunc = func(r rune) bool {
			return r == '_' || unicode.IsDigit(r) || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		}
	default:
		if utf8.RuneCountInString(pattern) != 1 {
			return false, fmt.Errorf("unsupported pattern: %q", pattern)
		}
		return bytes.ContainsAny(line, pattern), nil
	}
	return bytes.ContainsFunc(line, checkFunc), nil

}
