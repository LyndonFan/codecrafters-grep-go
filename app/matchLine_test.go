package main

import "testing"

type TestCase struct {
	Pattern    string
	Line       string
	ShouldPass bool
}

func passesFailsToTestCases(pattern string, passes, fails []string) []TestCase {
	res := make([]TestCase, len(passes)+len(fails))
	for i, p := range passes {
		res[i] = TestCase{pattern, p, true}
	}
	for i, f := range fails {
		res[i+len(passes)] = TestCase{pattern, f, false}
	}
	return res
}

func runTestCases(t *testing.T, testCases []TestCase) {
	for i, tc := range testCases {
		ok, err := matchLine([]byte(tc.Line), tc.Pattern)
		if err != nil {
			t.Errorf("test case %02d errored: ((pattern \"%s\") (line \"%s\") (error %v))", i, tc.Line, tc.Pattern, err)
		}
		if ok != tc.ShouldPass {
			t.Errorf(
				"test case %02d failed: ((pattern \"%s\") (line \"%s\") (expected %v) (actual %v))",
				i,
				tc.Pattern,
				tc.Line,
				tc.ShouldPass,
				ok,
			)
		}
	}
}

func TestDigit(t *testing.T) {
	tcs := make([]TestCase, 11)
	for i := range 10 {
		tcs[i] = TestCase{"\\d", string([]byte{byte('0' + i)}), true}
	}
	tcs[10] = TestCase{"\\d", "-", false}
	runTestCases(t, tcs)
}

func TestLiteral(t *testing.T) {
	tcs := []TestCase{
		{"a", "apple", true},
		{"b", "cobalt", true},
		{"0", "234567890", true},
		{",", "hello, again", true},
		{" ", "mashedtogether", false},
		{"d", "no chance", false},
		{" ", "", false},
	}
	runTestCases(t, tcs)
}

func TestWordClass(t *testing.T) {
	passes := []string{"1", "f", "A", "_", "%^&*(0)", "@#$r%^&", "   A   ", "@#$_#$%"}
	fails := []string{"", "-", "+!@#$%^^&*"}
	tcs := passesFailsToTestCases("\\w", passes, fails)
	runTestCases(t, tcs)
}

func TestPositiveWordGroupByCharacter(t *testing.T) {
	passes := []string{"a", "b", "f", "foobar", "meow said the cat"}
	fails := []string{"", "c", "d", "e", "234"}
	tcs := passesFailsToTestCases("[abf]", passes, fails)
	runTestCases(t, tcs)
}

func TestPositiveWordGroupByRange(t *testing.T) {
	passes := []string{"b", "c", "f", "foobar", "meow said the cat"}
	fails := []string{"", "a", "g", "gaga gogo"}
	tcs := passesFailsToTestCases("[b-f]", passes, fails)
	runTestCases(t, tcs)
}

func TestNegativeWordGroupByCharacter(t *testing.T) {
	passes := []string{"a", "g", " ", "beds"}
	fails := []string{"", "b", "d", "e", "bedbed"}
	tcs := passesFailsToTestCases("[^bde]", passes, fails)
	runTestCases(t, tcs)
}

func TestNegativeWordGroupByRange(t *testing.T) {
	passes := []string{"a", "g", " ", "beds"}
	fails := []string{"", "b", "d", "e", "bedbed"}
	tcs := passesFailsToTestCases("[^b-f]", passes, fails)
	runTestCases(t, tcs)
}

func TestCombinedPattern(t *testing.T) {
	passes := []string{"12 34", "19	s4", "foobar15 q4", "99foo14 54100"}
	fails := []string{"", "1234", "22 34", "1a 34", "12?34", "12 -4", "12 39"}
	tcs := passesFailsToTestCases(`1\d\s\w4`, passes, fails)
	runTestCases(t, tcs)
}

func TestHeadAnchor(t *testing.T) {
	tcs := []TestCase{
		{"^", "", true},
		{"^a", "a", true},
		{"^a", "ba", false},
		{"^abc", "ababc", false},
	}
	runTestCases(t, tcs)
}

func TestTailAnchor(t *testing.T) {
	tcs := []TestCase{
		{"$", "", true},
		{"a$", "a", true},
		{"a$", "ab", false},
		{"abc$", "abcab", false},
	}
	runTestCases(t, tcs)
}

func TestPlusPattern(t *testing.T) {
	tcs := []TestCase{
		{"ba+h", "baaah", true},
		{"^fo+$", "fo", true},
		{"^fo+$", "foo", true},
		{"^fo+$", "fool", false},
	}
	runTestCases(t, tcs)
}

func TestOptionalPattern(t *testing.T) {
	tcs := []TestCase{
		{"a?", "a", true},
		{"a?", "", true},
		{"dogs?", "dogs", true},
		{"dogs?", "dog", true},
		{"dogs?", "do", false},
	}
	runTestCases(t, tcs)
}

func TestDotPattern(t *testing.T) {
	passes := []string{"a", "A", "z", "Z", "1", "9", "_", " "}
	fails := []string{"", "ab"}
	tcs := passesFailsToTestCases("^.$", passes, fails)
	runTestCases(t, tcs)
}

func TestParethesis(t *testing.T) {
	tcs := []TestCase{
		{"(ab)c", "abc", true},
		{"a(b(c)d)e", "abcde", true},
		{"a(ei)+ou", "aeieiou", true},
		{"a(e+i)+ou", "aeeieeeiou", true},
		{"a(e+i)+ou", "aeeiiou", false},
	}
	runTestCases(t, tcs)
}

func TestAlternation(t *testing.T) {
	tcs := []TestCase{
		{"a|b", "a", true},
		{"a|b", "b", true},
		{"a|b", "c", false},
		{"^(red|gr(a|e)y)$", "red", true},
		{"^(red|gr(a|e)y)$", "gray", true},
		{"^(red|gr(a|e)y)$", "grey", true},
		{"^(red|gr(a|e)y)$", "groy", false},
		{"^(red|gr(a|e)y)$", "redray", false},
	}
	runTestCases(t, tcs)
}

func TestBackReference(t *testing.T) {
	tcs := []TestCase{
		{`(\d+)\1`, "1212", true},
		{`(\d+)\1`, "1234", false},
		{`(\d+) (\w+) \w+ and \1 \2 \w+`, "3 red squares and 3 red circles", true},
		{`(\d+) (\w+) \w+ and \1 \2 \w+`, "3 red squares and 4 red circles", false},
		{`(\d+) (\w+) \w+ and \1 \2 \w+`, "3 red squares and 3 blue circles", false},
		{`(\d(\d)\2)\1`, "122122", true},
		{`(\d(\d)\2)\1`, "123123", false},
		{`(\d(\d)\2)\1`, "122344", false},
	}
	runTestCases(t, tcs)
}
