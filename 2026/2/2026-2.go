package main

import (
	"cmp"
	"slices"
	"strings"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 2
	example = `

vrvbvg

`
)

func main() {
	Run(year, day, example, solve)
}

func solve(p *Problem) {
	l1 := p.ReadLine()
	p.PartOne(distance(l1))
	l2 := []byte(l1)
	slices.SortFunc(l2, func(a, b byte) int { return cmp.Compare(order(a), order(b)) })
	p.PartTwo(distance(string(l2)))
}

const P = "roygbv"

func distance(l string) int {
	d, k := 0, 0
	for i := range len(l) {
		ch := l[i]
		for {
			k = (k + 1) % len(P)
			d++
			if P[k] == ch {
				break
			}
		}
	}
	return d
}

func order(ch byte) int {
	if ch == 'r' {
		return 0
	}
	return 6 - strings.IndexByte(P, ch)
}
