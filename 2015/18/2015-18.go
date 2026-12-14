package main

import (
	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2015
	day     = 18
	example = `

.#.#.#
...##.
#....#
..#...
#.#..#
####..

`
)

func main() {
	Run(year, day, example, solve)
}

func solve(p *Problem) {
	d := XY0
	d.X = len(p.PeekLine())
	g0 := map[XY]bool{}
	for p.NextLine() {
		l := p.Line()
		for x := 0; x < len(l); x++ {
			if l[x] == '#' {
				g0[P(x, d.Y)] = true
			}
		}
		d.Y++
	}

	g := g0
	for range 100 {
		g = live(g, d)
	}
	p.PartOne(len(g))

	g = g0
	fixCorners(g, d)
	for range 100 {
		g = live(g, d)
		fixCorners(g, d)
	}
	p.PartTwo(len(g))
}

func live(g0 map[XY]bool, d XY) map[XY]bool {
	g := map[XY]bool{}
	for xy := range d.All() {
		count := 0
		for _, d := range AllDirs {
			n := xy.Add(d)
			if g0[n] {
				count++
			}
		}
		if g0[xy] {
			if count == 2 || count == 3 {
				g[xy] = true
			}
		} else {
			if count == 3 {
				g[xy] = true
			}
		}
	}
	return g
}

func fixCorners(g map[XY]bool, d XY) {
	for x := range 2 {
		for y := range 2 {
			g[P(x*(d.X-1), y*(d.Y-1))] = true
		}
	}
}
