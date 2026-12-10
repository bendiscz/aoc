package main

import (
	"slices"
	"strconv"
	"strings"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 10
	example = `

###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################

#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################

#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################

`
)

func main() {
	Run(year, day, example, solve)
}

type cell struct {
	ch byte
	d  int
}

func (c cell) String() string { return string(c.ch) }

type grid struct {
	*Matrix[cell]
}

func solve(p *Problem) {
	s1, s2 := 1, 1

	for p.PeekLine() != "" {
		p1, p2 := solveMaze(p)
		s1 *= p1
		s2 *= p2
	}

	p.PartOne(s1)
	p.PartTwo(s2)
}

func solveMaze(p *Problem) (int, int) {
	g := &grid{Matrix: NewMatrix[cell](Rectangle(len(p.PeekLine()), 0))}
	for p.NextLine() {
		if p.Line() == "" {
			break
		}
		ParseVectorFunc(g.AppendRow(), p.Line(), func(b byte) cell {
			return cell{ch: b}
		})
	}

	robots := []XY(nil)
	shelters := []XY(nil)

	for xy, c := range g.All() {
		switch c.ch {
		case '@':
			robots = append(robots, xy)
		case 'S':
			shelters = append(shelters, xy)
		}
	}

	computeCosts(g)
	p1 := search1(g, robots)
	p2 := search2(g, robots, shelters)
	return p1, p2
}

func search1(g *grid, robots []XY) int {
	s := 0
	for _, r := range robots {
		s += g.At(r).d
	}
	return s
}

func shortedDist(g *grid, r XY) int {
	type state struct {
		c XY
		l int
	}

	q := Queue[state]{}
	q.Push(state{r, 0})
	visited := map[XY]bool{}
	for q.Len() > 0 {
		st := q.Pop()
		if g.At(st.c).ch == 'S' {
			return st.l
		}

		if visited[st.c] {
			continue
		}
		visited[st.c] = true

		for _, d := range HVDirs {
			c := st.c.Add(d)
			if g.At(c).ch != '#' {
				q.Push(state{c, st.l + 1})
			}
		}
	}
	panic("no path found")
}

func computeCosts(g *grid) {
	for xy, c := range g.All() {
		if c.ch == '#' {
			continue
		}
		c.d = shortedDist(g, xy)
	}
}

func search2(g *grid, robots, shelters []XY) int {
	type state struct {
		r []XY
		l int
	}

	key := func(st state) string {
		var sb strings.Builder
		for _, r := range st.r {
			sb.WriteString(strconv.Itoa(r.X))
			sb.WriteByte('|')
			sb.WriteString(strconv.Itoa(r.Y))
			sb.WriteByte('|')
		}
		return sb.String()
	}

	est := func(st state) int {
		d := 0
		for _, r := range st.r {
			d = max(d, g.At(r).d)
		}
		return d + st.l
	}

	q := NewHeap[state](func(s1 state, s2 state) bool { return est(s1) < est(s2) })
	visited := map[string]bool{}

	start := state{robots, 0}
	q.Push(start)
	for q.Len() > 0 {
		st := q.Pop()
		if slices.Equal(st.r, shelters) {
			return st.l
		}

		k := key(st)
		if visited[k] {
			continue
		}
		visited[k] = true

		for _, d := range HVDirs {
			r := make([]XY, len(robots))
			for i := range r {
				c := st.r[i].Add(d)
				if g.At(c).ch != '#' {
					r[i] = c
				} else {
					r[i] = st.r[i]
				}
			}

			next := state{r, st.l + 1}
			q.Push(next)
		}
	}
	panic("path not found")
}
