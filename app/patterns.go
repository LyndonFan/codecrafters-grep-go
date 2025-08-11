package main

type Pattern struct {
	Repr      string
	Children  []*Pattern
	CheckFunc func([]byte, int) []int // list of indexes j s.t. line[i:j] satisfies pattern
}

func charPatternToPattern(charPat *CharPattern) *Pattern {
	return &Pattern{
		Repr:     charPat.Repr,
		Children: nil,
		CheckFunc: func(line []byte, i int) []int {
			if i < len(line) && charPat.CheckFunc(line[i]) {
				return []int{i + 1}
			}
			return nil
		},
	}
}

var HEAD_ANCHOR_PATTERN Pattern = Pattern{
	Repr:     "^",
	Children: nil,
	CheckFunc: func(_ []byte, i int) []int {
		if i == 0 {
			return []int{0}
		}
		return nil
	},
}

var END_ANCHOR_PATTERN Pattern = Pattern{
	Repr:     "^",
	Children: nil,
	CheckFunc: func(line []byte, i int) []int {
		if i == len(line) {
			return []int{i}
		}
		return nil
	},
}
