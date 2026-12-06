package main

import (
	"slices"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 6
	example = `

7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3

`
)

func main() {
	Run(year, day, example, solve)
}

type node struct {
	g     graph
	id    int
	neigh []int
	coord XY
}

func (n *node) add(x int) {
	if slices.Contains(n.neigh, x) {
		return
	}
	n.neigh = append(n.neigh, x)
}

type graph map[int]*node

func (g graph) get(id int) *node {
	n := g[id]
	if n == nil {
		n = &node{g: g, id: id}
		g[id] = n
	}
	return n
}

func solve(p *Problem) {
	g := graph{}
	for p.NextLine() {
		f := ParseUints(p.Line())
		n := g.get(int(f[0]))

		for i := 1; i < len(f); i++ {
			x := int(f[i])
			n.add(x)
			g.get(x).add(n.id)
		}
	}

	computeCoordinates(g)

	dim := XY0
	for _, n := range g {
		dim = MaxXY(dim, n.coord)
	}
	for _, n := range g {
		if n.coord == P(dim.X/2+1, dim.Y/2+1) {
			p.PartOne(n.id)
			break
		}
	}

	if !p.Example() {
		c := []XY{
			g.get(2026).coord,
			g.get(1).coord,
			g.get(2).coord,
			g.get(3).coord,
		}

	loop:
		for range 2 {
			for range 4 {
				if c0, ok := test(c); ok {
					p.PartTwo(c0)
					break loop
				}
				rot(c)
			}
			flip(c)
		}
	}
}

func rot(c []XY) {
	for i := range c {
		c[i] = c[i].RotL()
	}
}

func flip(c []XY) {
	for i := range c {
		c[i] = c[i].Trans()
	}
}

func test(c []XY) (XY, bool) {
	b := P(47, 30).Sub(c[1])
	if c[2].Add(b) == P(29, 59) && c[3].Add(b) == P(56, 35) {
		return c[0].Add(b), true
	}
	return XY0, false
}

func computeCoordinates(g graph) {
	var n0 *node
	// find a corner
	for _, n := range g {
		if len(n.neigh) == 2 {
			n0 = n
			break
		}
	}

	if n0 == nil {
		panic("no corner found")
	}

	// first row
	n0.coord = P(1, 1)
	for x, n := 2, g.get(n0.neigh[0]); ; x++ {
		n.coord = P(x, 1)

		if len(n.neigh) == 2 {
			break
		}
		for _, i := range n.neigh {
			n2 := g.get(i)
			if len(n2.neigh) < 4 && n2.coord == XY0 {
				n = n2
				break
			}
		}
	}

	// remaining rows
	for y := 2; ; y++ {
		// find the start of the row
		ok := false
		for _, i := range n0.neigh {
			n := g.get(i)
			if n.coord == XY0 {
				n0 = n
				ok = true
				break
			}
		}

		if !ok {
			// end of grid
			break
		}

		// follow the row
		for x, n := 1, n0; ; x++ {
			n.coord = P(x, y)

			ok := false
			for _, i := range n.neigh {
				n2 := g.get(i)
				if n2.coord != XY0 {
					continue
				}

				c := 0
				for _, j := range n2.neigh {
					if g.get(j).coord != XY0 {
						c++
					}
				}
				if c == 2 {
					n = n2
					ok = true
					break
				}
			}

			if !ok {
				// end of row
				break
			}
		}
	}
}
