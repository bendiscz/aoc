package main

import (
	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 1
	example = `

<paste here>

`
)

func main() {
	Run(year, day, example, solve)
}

// --- grid

type cell struct {
	ch byte
	m  bool
}

func (c cell) String() string { return string(c.ch) }

type grid struct {
	*Matrix[cell]
}

// --- solve

func solve(p *Problem) {
	s1, s2 := 0, 0

	// --- grid
	g := &grid{Matrix: NewMatrix[cell](Rectangle(len(p.PeekLine()), 0))}
	for p.NextLine() {
		ParseVectorFunc(g.AppendRow(), p.Line(), func(b byte) cell {
			return cell{ch: b}
		})
	}

	// --- line by line
	for p.NextLine() {
		l := p.Line()
		f := ParseInts(p.Line())

		_, _ = l, f
	}

	p.PartOne(s1)
	p.PartTwo(s2)
}
