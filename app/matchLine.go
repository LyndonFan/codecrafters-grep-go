package main

import (
	"fmt"
	"slices"
)

func matchLine(line []byte, pattern string) (bool, error) {
	patterns, err := createPatternFromString(pattern)
	if err != nil {
		return false, err
	}
	ok, _, err := tryMatchPattern(line, patterns)
	return ok, err
}

func tryMatchPattern(line []byte, pattern *Pattern) (bool, []int, error) {
	for start := range len(line) + 1 {
		possibleEnds := pattern.CheckFunc(line, start)
		if len(possibleEnds) > 0 {
			return true, []int{start, possibleEnds[0]}, nil
		}
	}
	return false, nil, nil
}

func createPatternFromString(input string) (*Pattern, error) {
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
		case '.':
			parts = append(parts, &DOT_PATTERN)
		case '+':
			if len(parts) == 0 {
				return nil, fmt.Errorf("no pattern found before '+'")
			}
			parts[len(parts)-1] = plusPattern(parts[len(parts)-1])
		case '?':
			if len(parts) == 0 {
				return nil, fmt.Errorf("no pattern found before '?'")
			}
			parts[len(parts)-1] = optionalPattern(parts[len(parts)-1])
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
	return concatPatterns(parts), nil
}
