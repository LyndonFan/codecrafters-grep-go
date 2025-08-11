package main

import (
	"fmt"
	"slices"
)

func matchLine(line []byte, pattern string) (bool, error) {
	// todo: make this better for later
	patterns, err := createCharPatternsFromString(pattern)
	if err != nil {
		return false, err
	}
	ok, _, err := tryMatchPatterns(line, patterns)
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
