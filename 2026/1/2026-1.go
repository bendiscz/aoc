package main

import (
	"cmp"
	"slices"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 1
	example = `

57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76

`
)

func main() {
	Run(year, day, example, solve)
}

func solve(p *Problem) {
	s1, s2 := 1, 1

	f := map[int]int{}
	for p.NextLine() {
		f[ParseInt(p.Line())]++
	}

	type count struct{ k, v int }
	s := []count(nil)
	for k, v := range f {
		s = append(s, count{k, v})
	}
	slices.SortFunc(s, func(a, b count) int { return cmp.Compare(a.v, b.v) })

	for i := range 3 {
		s1 *= s[len(s)-i-1].k
		s2 *= s[i].k
	}

	p.PartOne(s1)
	p.PartTwo(s2)
}
