package main

import (
	"strings"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year = 2021
	day  = 24
)

func main() {
	Run(year, day, "", solve)
}

type block struct {
	index    int
	sub, add int
}

type link struct {
	i1, i2 int
	diff   int
}

func (l link) max() (int, int) {
	if l.diff > 0 {
		return 9 - l.diff, 9
	}
	return 9, 9 + l.diff
}

func (l link) min() (int, int) {
	if l.diff > 0 {
		return 1, 1 + l.diff
	}
	return 1 - l.diff, 1
}

func digit(x int) byte {
	return byte('0' + x)
}

func readBlock(p *Problem, index int) block {
	b := block{index: index}
	for i := range 18 {
		p.NextLine()
		switch i {
		case 5:
			b.sub = ParseInt(strings.Fields(p.Line())[2])
		case 15:
			b.add = ParseInt(strings.Fields(p.Line())[2])
		}
	}
	return b
}

func solve(p *Problem) {
	var stack []block
	var links []link
	for i := range 14 {
		b := readBlock(p, i)
		if b.sub < 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			links = append(links, link{p.index, b.index, p.add + b.sub})
		} else {
			stack = append(stack, b)
		}
	}

	var hi, lo [14]byte
	for _, l := range links {
		hi1, hi2 := l.max()
		hi[l.i1], hi[l.i2] = digit(hi1), digit(hi2)
		lo1, lo2 := l.min()
		lo[l.i1], lo[l.i2] = digit(lo1), digit(lo2)
	}

	p.PartOne(string(hi[:]))
	p.PartTwo(string(lo[:]))
}
