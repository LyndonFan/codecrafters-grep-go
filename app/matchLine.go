package main

import (
	"bytes"
	"fmt"
	"slices"
	"unicode"
	"unicode/utf8"
)

func matchLine(line []byte, pattern string) (bool, error) {
	// todo: make this better for later
	patterns, err := createCharPatternsFromString(pattern)
	if err != nil {
		return false, err
	}
	fmt.Println(patterns)
	ok, _, err := tryMatchPatterns(line, patterns)
	// return matchLineChar(line, pattern)
	return ok, err
}

func tryMatchPatterns(line []byte, patterns []*CharPattern) (bool, []int, error) {
	// currently only works in each pat in pattern matches 1 char
	if len(line) < len(patterns) {
		return false, nil, nil
	}
	for start := range len(line) {
		idx := start
		numMatched := 0
		for i := 0; idx < len(line) && i < len(patterns); i++ {
			if !patterns[i].CheckFunc(line[idx]) {
				break
			}
			idx++
			numMatched++
		}
		if numMatched == len(patterns) {
			return true, []int{start, idx}, nil
		}
	}
	return false, nil, nil
}

func matchLineChar(line []byte, pattern string) (bool, error) {
	switch pattern {
	case "\\d":
		return bytes.ContainsFunc(line, unicode.IsDigit), nil
	case "\\w":
		checkFunc := func(r rune) bool {
			return r == '_' || unicode.IsDigit(r) || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		}
		return bytes.ContainsFunc(line, checkFunc), nil
	case "":
		return false, fmt.Errorf("expected pattern, got empty string")
	default:
		fmt.Println(pattern)
		if utf8.RuneCountInString(pattern) == 1 {
			return bytes.ContainsAny(line, pattern), nil
		}
		if !(pattern[0] == '[' && pattern[len(pattern)-1] == ']') {
			return false, fmt.Errorf("unsupported pattern: %q", pattern)
		}
		acceptedChars := make([][]rune, 0, len(pattern)-2)
		negated := pattern[1] == '^'
		start := 1
		if negated {
			start++
		}
		curr := []rune{}
		for i := start; i < len(pattern)-1; i++ {
			switch pattern[i] {
			case '\\':
				i++
				if i >= len(pattern)-1 {
					return false, fmt.Errorf("nothing to escape at last backslash of %s", pattern)
				}
			case '-':
				if len(curr) > 0 {
					return false, fmt.Errorf("\"-\" at index %d is followed by another \"-\"", i-1)
				}
				curr = acceptedChars[len(acceptedChars)-1]
				acceptedChars = acceptedChars[:len(acceptedChars)-1]
			default:
				curr = append(curr, rune(pattern[i]))
				acceptedChars = append(acceptedChars, curr)
				curr = []rune{} // new slice instead of just trimming
			}
		}
		if len(curr) > 0 {
			return false, fmt.Errorf("\"-\" at index %d is not followed by a character", len(pattern)-2)
		}
		fmt.Println(acceptedChars)
		checkFunc := func(r rune) bool {
			for _, cs := range acceptedChars {
				if len(cs) == 1 && cs[0] == r {
					return !negated
				} else if len(cs) == 2 {
					if cs[0] <= r && r <= cs[1] {
						return !negated
					}
				}
			}
			return negated
		}
		return bytes.ContainsFunc(line, checkFunc), nil
	}

}

func createCharPatternsFromString(pattern string) ([]*CharPattern, error) {
	parts := make([]*CharPattern, 0, len(pattern))
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '\\':
			if i == len(pattern)-1 {
				return nil, fmt.Errorf("unmatched escape backslash at index %d", i)
			}
			if pat, exists := DEFINED_CHARACTER_CLASS_PATTERNS[pattern[i+1]]; exists {
				parts = append(parts, &pat)
			} else if slices.Contains(validEscapes, pattern[i]) {
				parts = append(parts, createLiteralCharPattern(pattern[i], true))
			} else {
				return nil, fmt.Errorf("unrecognised escape at index %d: \\%s", i+1, pattern[i+1:i+2])
			}
			i++
		case '[':
			nxt := i + 1
			for nxt < len(pattern) && pattern[nxt] != ']' {
				nxt++
			}
			if nxt == len(pattern) {
				return nil, fmt.Errorf("unmatched '[' at index %d", i)
			}
			pat, err := createWordClassPattern(pattern[i : nxt+1])
			if err != nil {
				return nil, err
			}
			parts = append(parts, pat)
			i = nxt
		default:
			parts = append(parts, createLiteralCharPattern(pattern[i], false))
		}
	}
	return parts, nil
}

func splitPattern(pattern string) ([]string, error) {
	parts := make([]string, 0, len(pattern))
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '\\':
			if i == len(pattern)-1 {
				return nil, fmt.Errorf("unmatched escape backslash at index %d", i)
			}
			parts = append(parts, pattern[i:i+2])
			i++
		case '[':
			nxt := i + 1
			for nxt < len(pattern) && pattern[nxt] != ']' {
				nxt++
			}
			if nxt == len(pattern) {
				return nil, fmt.Errorf("unmatched '[' at index %d", i)
			}
			parts = append(parts, pattern[i:nxt+1])
			i = nxt
		default:
			parts = append(parts, pattern[i:i+1])
		}
	}
	return parts, nil
}
