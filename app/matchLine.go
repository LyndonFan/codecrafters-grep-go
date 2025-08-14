package main

import (
	"fmt"
	"slices"
)

func matchLine(line []byte, pattern string) (bool, error) {
	// todo: make this better for later
	patterns, err := createPatternsFromString(pattern)
	if err != nil {
		return false, err
	}
	ok, _, err := tryMatchPatterns(line, patterns)
	return ok, err
}

func tryMatchPatterns(line []byte, patterns []*Pattern) (bool, []int, error) {
	for start := range len(line) + 1 {
		idx := start
		numMatched := 0
		for i := 0; idx <= len(line) && i < len(patterns); i++ {
			js := patterns[i].CheckFunc(line, idx)
			if len(js) == 0 {
				break
			}
			idx = js[0]
			numMatched++
		}
		if numMatched == len(patterns) {
			return true, []int{start, idx}, nil
		}
	}
	return false, nil, nil
}

func createPatternsFromString(input string) ([]*Pattern, error) {
	parts := make([]*Pattern, 0, len(input))
	for i := 0; i < len(input); i++ {
		switch input[i] {
		case '\\':
			if i == len(input)-1 {
				return nil, fmt.Errorf("unmatched escape backslash at index %d", i)
			}
			if pat, exists := DEFINED_CHARACTER_CLASS_PATTERNS[input[i+1]]; exists {
				parts = append(parts, charPatternToPattern(&pat))
			} else if slices.Contains(validEscapes, input[i]) {
				parts = append(parts, charPatternToPattern(createLiteralCharPattern(input[i], true)))
			} else {
				return nil, fmt.Errorf("unrecognised escape at index %d: \\%s", i+1, input[i+1:i+2])
			}
			i++
		case '^':
			parts = append(parts, &HEAD_ANCHOR_PATTERN)
		case '$':
			parts = append(parts, &END_ANCHOR_PATTERN)
		case '[':
			nxt := i + 1
			for nxt < len(input) && input[nxt] != ']' {
				nxt++
			}
			if nxt == len(input) {
				return nil, fmt.Errorf("unmatched '[' at index %d", i)
			}
			pat, err := createWordClassPattern(input[i : nxt+1])
			if err != nil {
				return nil, err
			}
			parts = append(parts, charPatternToPattern(pat))
			i = nxt
		default:
			parts = append(parts, charPatternToPattern(createLiteralCharPattern(input[i], false)))
		}
	}
	return parts, nil
}
