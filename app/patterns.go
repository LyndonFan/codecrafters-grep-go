package main

import (
	"fmt"
	"sort"
	"strings"
)

func mapToList(mp map[int]bool) []int {
	res := make([]int, 0, len(mp))
	for v, _ := range mp {
		res = append(res, v)
	}
	sort.Ints(res)
	return res
}

type Pattern struct {
	Repr      string
	Children  []*Pattern
	CheckFunc func([]byte, int) []int // list of indexes j s.t. line[i:j] satisfies pattern
}

func (p Pattern) FullRepr() string {
	innerReprs := make([]string, len(p.Children))
	for i, p := range p.Children {
		innerReprs[i] = p.FullRepr()
	}
	return fmt.Sprintf("{%s %v}", p.Repr, innerReprs)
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

var DOT_PATTERN Pattern = Pattern{
	Repr:     ".",
	Children: nil,
	CheckFunc: func(line []byte, i int) []int {
		if i == len(line) {
			return nil
		}
		return []int{i + 1}
	},
}

func concatPatterns(patterns []*Pattern, withParen bool) *Pattern {
	if len(patterns) == 1 {
		if withParen {
			patterns[0].Repr = "(" + patterns[0].Repr + ")"
		}
		return patterns[0]
	}
	newCheckFunc := func(line []byte, i int) []int {
		resVals := map[int]bool{i: true}
		for _, p := range patterns {
			newVals := make(map[int]bool)
			for u, _ := range resVals {
				for _, v := range p.CheckFunc(line, u) {
					newVals[v] = true
				}
			}
			resVals = newVals
		}
		return mapToList(resVals)
	}
	reprs := make([]string, len(patterns))
	for i, p := range patterns {
		reprs[i] = p.Repr
	}
	newRepr := strings.Join(reprs, "")
	if withParen {
		newRepr = "(" + newRepr + ")"
	}
	return &Pattern{
		Repr:      newRepr,
		Children:  patterns,
		CheckFunc: newCheckFunc,
	}
}

func plusPattern(pat *Pattern) *Pattern {
	newCheckFunc := func(line []byte, i int) []int {
		resVals := make(map[int]bool)
		currVals := make(map[int]bool)
		for _, v := range pat.CheckFunc(line, i) {
			currVals[v] = true
		}
		for i := 2; len(currVals) > 0; i++ {
			newVals := make(map[int]bool)
			for u, _ := range currVals {
				if resVals[u] {
					continue
				}
				resVals[u] = true
				for _, v := range pat.CheckFunc(line, u) {
					if !resVals[v] && !currVals[v] {
						newVals[v] = true
					}
				}
			}
			currVals = newVals
		}
		res := mapToList(resVals)
		return res
	}

	return &Pattern{
		Repr:      pat.Repr + "+",
		Children:  []*Pattern{pat},
		CheckFunc: newCheckFunc,
	}
}

func optionalPattern(pat *Pattern) *Pattern {
	newCheckFunc := func(line []byte, i int) []int {
		resVals := map[int]bool{i: true}
		for _, v := range pat.CheckFunc(line, i) {
			resVals[v] = true
		}
		return mapToList(resVals)
	}
	return &Pattern{
		Repr:      pat.Repr + "?",
		Children:  []*Pattern{pat},
		CheckFunc: newCheckFunc,
	}
}

func concatPatternsWithAlternation(patterns []*Pattern, withParen bool) *Pattern {
	if len(patterns) == 1 {
		if withParen {
			patterns[0].Repr = "(" + patterns[0].Repr + ")"
		}
		return patterns[0]
	}
	newCheckFunc := func(line []byte, i int) []int {
		resVals := map[int]bool{}
		for _, p := range patterns {
			for _, v := range p.CheckFunc(line, i) {
				resVals[v] = true
			}
		}
		return mapToList(resVals)
	}
	reprs := make([]string, len(patterns))
	for i, p := range patterns {
		reprs[i] = p.Repr
	}
	newRepr := strings.Join(reprs, "|")
	if withParen {
		newRepr = "(" + newRepr + ")"
	}
	return &Pattern{
		Repr:      newRepr,
		Children:  patterns,
		CheckFunc: newCheckFunc,
	}
}
