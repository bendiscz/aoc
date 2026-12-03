package main

import (
	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 3
	example = `

#######
#######
#######
#######
#######
#######
#######

`
)

func main() {
	Run(year, day, example, solve)
}

type cell struct {
	ch byte
}

func (c cell) String() string { return string(c.ch) }

type grid struct {
	*Matrix[cell]
}

func solve(p *Problem) {
	s1, s2 := 0, 0

	g := &grid{Matrix: NewMatrix[cell](Rectangle(len(p.PeekLine()), 0))}
	for p.NextLine() {
		ParseVectorFunc(g.AppendRow(), p.Line(), func(b byte) cell {
			return cell{ch: b}
		})
	}

	for p1 := range g.Dim.All() {
		if g.At(p1).ch != '#' {
			continue
		}
		for dx := 1; dx < g.Dim.X-p1.X; dx++ {
			for dy := 0; dy < g.Dim.Y-p1.Y; dy++ {
				d1, d2 := XY{dx, dy}, XY{-dy, dx}
				p2, p3, p4 := p1.Add(d1), p1.Add(d2), p1.Add(d1).Add(d2)
				if g.Dim.HasInside(p3) && g.Dim.HasInside(p4) &&
					g.At(p2).ch == '#' && g.At(p3).ch == '#' && g.At(p4).ch == '#' {
					s2++
					if d1.Y == 0 {
						s1++
					}
				}
			}
		}
	}

	p.PartOne(s1)
	p.PartTwo(s2)
}
