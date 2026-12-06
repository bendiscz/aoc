package main

import (
	"math"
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
	id int
	nb []int
	xy XY
}

func (n *node) add(x int) {
	if slices.Contains(n.nb, x) {
		return
	}
	n.nb = append(n.nb, x)
}

type graph map[int]*node

func (g graph) get(id int) *node {
	n := g[id]
	if n == nil {
		n = &node{id: id}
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

	dim := int(math.Sqrt(float64(len(g))))
	for _, n := range g {
		if n.xy == P(dim/2+1, dim/2+1) {
			p.PartOne(n.id)
			break
		}
	}

	var anchors []XY
	var id int
	if p.Example() {
		anchors = []XY{P(11, 20), P(10, 22), P(12, 20)}
		id = 7
	} else {
		anchors = []XY{P(47, 30), P(29, 59), P(56, 35)}
		id = 2026
	}

	c := []XY{g.get(id).xy, g.get(1).xy, g.get(2).xy, g.get(3).xy}
	for range 2 {
		for range 4 {
			b := anchors[0].Sub(c[1])
			if c[2].Add(b) == anchors[1] && c[3].Add(b) == anchors[2] {
				p.PartTwo(c[0].Add(b))
				return
			}
			for i := range c {
				c[i] = c[i].RotL()
			}
		}
		for i := range c {
			c[i] = c[i].Trans()
		}
	}
}

func computeCoordinates(g graph) {
	var n0 *node
	// find a corner
	for _, n := range g {
		if len(n.nb) == 2 {
			n0 = n
			break
		}
	}

	if n0 == nil {
		panic("no corner found")
	}

	// first row
	n0.xy = P(1, 1)
	for x, n := 2, g.get(n0.nb[0]); ; x++ {
		n.xy = P(x, 1)

		if len(n.nb) == 2 {
			break
		}
		for _, i := range n.nb {
			n2 := g.get(i)
			if len(n2.nb) < 4 && n2.xy == P0 {
				n = n2
				break
			}
		}
	}

	// remaining rows
	for y := 2; ; y++ {
		// find the start of the row
		ok := false
		for _, i := range n0.nb {
			n := g.get(i)
			if n.xy == P0 {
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
		for x, n, ok := 1, n0, true; ok; x++ {
			n.xy = P(x, y)
			ok = false
			for _, i := range n.nb {
				n2 := g.get(i)
				if n2.xy != P0 {
					continue
				}

				c := 0
				for _, j := range n2.nb {
					if g.get(j).xy != P0 {
						c++
					}
				}
				if c == 2 {
					n = n2
					ok = true
					break
				}
			}
		}
	}
}
