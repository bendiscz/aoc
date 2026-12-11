package main

import (
	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2016
	day     = 20
	example = `

5-8
0-2
4-7

`
)

func main() {
	Run(year, day, example, solve)
}

func solve(p *Problem) {
	blacklist := []Range(nil)
	for p.NextLine() {
		var x1, x2 int
		p.Scanf("%d-%d", &x1, &x2)
		blacklist = append(blacklist, NewRange(x1, x2))
	}

	blacklist = MergeRanges(blacklist...)
	r1 := 0
	if blacklist[0].Min() == 0 {
		r1 = blacklist[0].Max() + 1
	}
	p.PartOne(r1)

	count := 1 << 32
	for _, i := range blacklist {
		count -= i.Len()
	}
	p.PartTwo(count)
}
