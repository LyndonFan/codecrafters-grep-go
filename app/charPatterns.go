package main

import (
	"fmt"
	"strings"
	"unicode"
)

type CharPattern struct {
	Repr      string
	CheckFunc func(byte) bool
}

var validEscapes []byte = []byte(".*+?()[]{}\\^$")

func createLiteralCharPattern(inputByte byte, escaped bool) *CharPattern {
	repr := string([]byte{inputByte})
	if escaped {
		repr = "\\" + repr
	}
	return &CharPattern{
		repr,
		func(b byte) bool { return b == inputByte },
	}
}

var DIGIT_PATTERN CharPattern = CharPattern{
	"\\d",
	func(b byte) bool {
		return unicode.IsDigit(rune(b))
	},
}

var ALPHANUMERIC_PATTERN CharPattern = CharPattern{
	"\\w",
	func(b byte) bool {
		return b == '_' || unicode.IsDigit(rune(b)) || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
	},
}

func createWordClassPattern(pattern string) (*CharPattern, error) {
	if !(pattern[0] == '[' && pattern[len(pattern)-1] == ']') {
		return nil, fmt.Errorf("unsupported pattern: %q", pattern)
	}
	acceptedChars := make([][]byte, 0, len(pattern)-2)
	negated := pattern[1] == '^'
	start := 1
	if negated {
		start++
	}
	curr := []byte{}
	for i := start; i < len(pattern)-1; i++ {
		switch pattern[i] {
		case '\\':
			i++
			if i >= len(pattern)-1 {
				return nil, fmt.Errorf("nothing to escape at last backslash of %s", pattern)
			}
		case '-':
			if len(curr) > 0 {
				return nil, fmt.Errorf("\"-\" at index %d is followed by another \"-\"", i-1)
			}
			curr = acceptedChars[len(acceptedChars)-1]
			acceptedChars = acceptedChars[:len(acceptedChars)-1]
		default:
			curr = append(curr, byte(pattern[i]))
			acceptedChars = append(acceptedChars, curr)
			curr = []byte{} // new slice instead of just trimming
		}
	}
	if len(curr) > 0 {
		return nil, fmt.Errorf("\"-\" at index %d is not followed by a character", len(pattern)-2)
	}
	// fmt.Println(acceptedChars)
	checkFunc := func(b byte) bool {
		for _, cs := range acceptedChars {
			if len(cs) == 1 && cs[0] == b {
				return !negated
			} else if len(cs) == 2 {
				if cs[0] <= b && b <= cs[1] {
					return !negated
				}
			}
		}
		return negated
	}
	return &CharPattern{pattern, checkFunc}, nil
}

func whiteSpacePattern() CharPattern {
	_whitespace_pattern, _ := createWordClassPattern("[\f\n\r\t\v\u0020\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000\ufeff]")
	return CharPattern{
		"\\s",
		_whitespace_pattern.CheckFunc,
	}
}

var WHITESPACE_PATTERN CharPattern = whiteSpacePattern()

func createAnti(pat CharPattern) CharPattern {
	return CharPattern{
		strings.ToUpper(pat.Repr),
		func(b byte) bool { return !pat.CheckFunc(b) },
	}
}

var ANTI_DIGIT_PATTERN CharPattern = createAnti(DIGIT_PATTERN)
var ANTI_ALPHANUMERIC_PATTERN CharPattern = createAnti(ALPHANUMERIC_PATTERN)
var ANTI_WHITESPACE_PATTERN CharPattern = createAnti(WHITESPACE_PATTERN)

var DEFINED_CHARACTER_CLASS_PATTERNS map[byte]CharPattern = map[byte]CharPattern{
	'd': DIGIT_PATTERN,
	'D': ANTI_DIGIT_PATTERN,
	'w': ALPHANUMERIC_PATTERN,
	'W': ANTI_ALPHANUMERIC_PATTERN,
	's': WHITESPACE_PATTERN,
	'S': ANTI_WHITESPACE_PATTERN,
}
