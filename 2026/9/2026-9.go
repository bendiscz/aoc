package main

import (
	"fmt"
	"slices"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 9
	example = `

..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........

`
)

/*
...#..
......
F...F.
L..7..
......
...#..
*/

/*
..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........
*/

func main() {
	Run(year, day, example, solve)
}

// --- grid

type cell struct {
	ch byte
	tr bool
}

func (c cell) String() string { return string(c.ch) }

type grid struct {
	*Matrix[cell]
}

// --- solve

var chars = []byte{'F', '7', 'L', 'J', '|', '-'}

var dirs = [255][]XY{
	'|': {PosY, NegY},
	'-': {PosX, NegX},
	'F': {PosX, PosY},
	'7': {NegX, PosY},
	'L': {PosX, NegY},
	'J': {NegX, NegY},
}

var costs = [255]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func solve(p *Problem) {
	s1, s2 := 0, 0

	// --- grid
	g := &grid{Matrix: NewMatrix[cell](Rectangle(len(p.PeekLine()), 0))}
	for p.NextLine() {
		ParseVectorFunc(g.AppendRow(), p.Line(), func(b byte) cell {
			return cell{ch: b}
		})
	}

	for {
		done := true
		for c := range g.Dim.All() {
			if g.At(c).ch != '.' {
				continue
			}

			conn := []XY(nil)
			free := []XY(nil)
			for _, d := range HVDirs {
				c2 := c.Add(d)
				if !g.Dim.HasInside(c2) {
					continue
				}

				ch := g.At(c2).ch
				if ch == '.' {
					free = append(free, d)
					continue
				}

				a := dirs[ch]

				if slices.Contains(a, d.Neg()) {
					conn = append(conn, d)
				}
			}

			if len(conn) == 0 && len(free) == 2 {
				conn = free
			}

			if len(conn) == 1 && len(free) == 1 {
				conn = append(conn, free[0])
			}

			if len(conn) == 2 {
				for _, ch := range chars {
					d := dirs[ch]
					if conn[0] == d[0] && conn[1] == d[1] || conn[1] == d[0] && conn[0] == d[1] {
						g.At(c).ch = ch
						done = false
						break
					}
				}
			}
		}
		if done {
			break
		}
	}

	s1 = cost(g)
	p.PartOne(s1)

	dots, hashes := 0, 0
	for c := range g.Dim.All() {
		if g.At(c).ch == '.' {
			dots++
		}
		if g.At(c).ch == '#' {
			hashes++
		}
	}

	//PrintGrid(g)
	traces := findTraces(g)
	//fmt.Printf("%+v\n", traces)

	//if fill2(g, dots, P0, PosX) {
	//	s2 = cost(g)
	//	p.PartTwo(s2)
	//}

	fmt.Printf("dim: %v, hashes: %v\n", g.Dim, hashes)
	foo(g, P0, hashes, traces)
	//bar(g, P0, NegY, 0, hashes, traces)

	fmt.Printf("=================\n")

	p.PartTwo(s2)
	//os.Exit(1)
}

type state struct {
	c, d XY
	dots int
}

type cdir struct {
	c, d XY
}

type trace struct {
	out cdir
	n   int
}

func (cd cdir) neg() cdir {
	return cdir{cd.c, cd.d.Neg()}
}

type step struct {
	ch byte
	d  XY
}

var next = map[XY][]step{
	PosX: {
		{'-', PosX},
		{'7', PosY},
		{'J', NegY},
	},
	NegX: {
		{'-', NegX},
		{'F', PosY},
		{'L', NegY},
	},
	PosY: {
		{'|', PosY},
		{'L', PosX},
		{'J', NegX},
	},
	NegY: {
		{'|', NegY},
		{'F', PosX},
		{'7', NegX},
	},
}

func fill2(g *grid, dots int, c, d XY) bool {
	//traces := findTraces(g)
	//fmt.Printf("--- %d\n", dots)
	//PrintGrid(g)
	for {
		c2 := c.Add(d)
		if !g.Dim.HasInside(c2) {
			return false
		}
		if c2 == P0 {
			// back at start
			return dots == 0
		}

		ch := g.At(c2).ch
		if ch == '#' {
			return false
		}
		if ch != '.' {
			ds := dirs[ch]
			var d2 XY
			switch {
			case d.Neg() == ds[0]:
				d2 = ds[1]
			case d.Neg() == ds[1]:
				d2 = ds[0]
			default:
				return false
			}
			c, d = c2, d2
		} else {
			for _, n := range next[d] {
				ok := true
				for _, d3 := range HVDirs {
					if d3 == n.d || d3 == d.Neg() {
						continue
					}

					c3 := c2.Add(d3)
					ch3 := byte('#')
					if g.Dim.HasInside(c3) {
						ch3 = g.At(c3).ch
					}

					ds2 := dirs[ch3]
					if len(ds2) != 2 {
						continue
					}
					if ds2[0] == d3.Neg() || ds2[1] == d3.Neg() {
						ok = false
						break
					}
				}

				if !ok {
					continue
				}

				g.At(c2).ch = n.ch
				if fill2(g, dots-1, c2, n.d) {
					return true
				}
				g.At(c2).ch = '.'
			}
			return false
		}
	}
}

func fill(g *grid, dots int) bool {
	//traces := findTraces(g)
	//fmt.Printf("%+v\n", traces)

	states := Stack[state]{}
	states.Push(state{P0, NegY, dots})
	for states.Len() > 0 {
		s := states.Pop()
		c := s.c.Add(s.d)
		if c == P0 && s.dots == 0 {
			// solution found
			return true
		}

		//ch := g.At()
	}

	return false
}

func findTraces(g *grid) map[cdir]trace {
	traces := map[cdir]trace{}
	g.At(P0).tr = true
	for c := range g.Dim.All() {
		cell := g.At(c)
		if cell.tr || cell.ch == '.' || cell.ch == '#' {
			continue
		}

		tr1 := follow(g, cdir{c, dirs[cell.ch][0]})
		tr2 := follow(g, cdir{c, dirs[cell.ch][1]})

		n := tr1.n + tr2.n
		if n > 0 {
			traces[tr1.out.neg()] = trace{tr2.out, n}
			traces[tr2.out.neg()] = trace{tr1.out, n}
		}
	}
	return traces
}

func follow(g *grid, start cdir) trace {
	n, cd := 0, start
	for {
		g.At(cd.c).tr = true
		c := cd.c.Add(cd.d)
		ds := dirs[g.At(c).ch]
		if len(ds) != 2 || g.At(c).tr {
			return trace{cd, n}
		}
		var d XY
		switch {
		case ds[0].Neg() == cd.d:
			d = ds[1]
		case ds[1].Neg() == cd.d:
			d = ds[0]
		default:
			panic("where?")
		}
		cd = cdir{c, d}
		n++
	}
}

func cost(g *grid) int {
	s := 0
	for c := range g.Dim.All() {
		f := 1 + c.Y + 1000*c.X
		s += costs[g.At(c).ch] * f
	}
	return s
}

func foo(g *grid, pos XY, hashes int, traces map[cdir]trace) {
	// najdeme prvni free od pos, po radcich
	// najdeme kandidaty
	// pro kazdeho kandidata
	//   doplnime
	//   pustime fill do sirky - zapamatujeme si souradnice doplnenych
	//   pokracujeme rekurzivne
	//   vymazeme doplnene

	//if pos.Y < 80 {
	//fmt.Printf("--- diving in at %v\n", pos)
	//PrintGrid(g)
	//}

	for {
		if g.At(pos).ch == '.' {
			// fill and recursion
			for _, ch := range candidates(g, pos) {
				filled := tryFill(g, pos, ch)

				if n, ok := checkCycle2(g, pos, traces); ok {
					if n == g.Dim.X*g.Dim.Y-hashes {
						fmt.Printf("FOUND!!!!!!!!!!!!!!!!!!!!!\n")
						//PrintGrid(g)
						fmt.Printf("cost: %d\n", cost(g))
					}
				} else {
					ok := true
					for _, c := range filled {
						if _, found := checkCycle2(g, c, traces); found {
							ok = false
							break
						}
					}
					if ok {
						foo(g, pos, hashes, traces)
					}
				}

				for _, c := range filled {
					g.At(c).ch = '.'
				}
			}
			break
		}
		pos.X += 1
		if pos.X == g.Dim.X {
			pos.X = 0
			pos.Y++
		}
		if pos.Y == g.Dim.Y {
			// vse je doplneno (kontrola cyklu)?
			fmt.Printf("!!!!! DONE\n")
			PrintGrid(g)
			return
		}
	}
}

func bar(g *grid, pos, dir XY, n, hashes int, traces map[cdir]trace) {
	// najdeme prvni free od pos, po radcich
	// najdeme kandidaty
	// pro kazdeho kandidata
	//   doplnime
	//   pustime fill do sirky - zapamatujeme si souradnice doplnenych
	//   pokracujeme rekurzivne
	//   vymazeme doplnene

	//if pos.Y < 80 {
	//fmt.Printf("--- diving in at %v\n", pos)
	//PrintGrid(g)
	//}

	if n > 6000 {
		fmt.Printf("recursing, n=%d\n", n)
	}

	for {
		if g.At(pos).ch == '.' {
			// fill and recursion
			for _, ch := range candidates(g, pos) {
				filled := tryFill(g, pos, ch)

				bar(g, pos, dir, n, hashes, traces)

				for _, c := range filled {
					g.At(c).ch = '.'
				}
			}
			break
		}

		if tr, ok := traces[cdir{pos, dir}]; ok {
			pos = tr.out.c.Add(tr.out.d)
			dir = tr.out.d
			n += tr.n + 1
			continue
		}

		ds := dirs[g.At(pos).ch]
		if ds[0] == dir.Neg() {
			dir = ds[1]
		} else {
			dir = ds[0]
		}

		pos = pos.Add(dir)
		n++

		if pos == P0 {
			if n == g.Dim.X*g.Dim.Y-hashes {
				fmt.Printf("!!!!! FOUND\n")
				PrintGrid(g)
			}
			return
		}
	}
}

func tryFill(g *grid, pos XY, ch0 byte) []XY {
	q := Queue[XY]{}
	fillAround(g, pos, &q)

	g.At(pos).ch = ch0
	filled := []XY{pos}

	for q.Len() > 0 {
		c := q.Pop()

		if g.At(c).ch != '.' {
			continue
		}

		conn := []XY(nil)
		free := []XY(nil)
		for _, d := range HVDirs {
			c2 := c.Add(d)
			if !g.Dim.HasInside(c2) {
				continue
			}

			ch := g.At(c2).ch
			if ch == '.' {
				free = append(free, d)
				continue
			}

			a := dirs[ch]

			if slices.Contains(a, d.Neg()) {
				conn = append(conn, d)
			}
		}

		if len(conn) == 0 && len(free) == 2 {
			conn = free
		}

		if len(conn) == 1 && len(free) == 1 {
			conn = append(conn, free[0])
		}

		if len(conn) == 2 {
			for _, ch := range chars {
				d := dirs[ch]
				if conn[0] == d[0] && conn[1] == d[1] || conn[1] == d[0] && conn[0] == d[1] {
					g.At(c).ch = ch
					filled = append(filled, c)
					fillAround(g, c, &q)
					break
				}
			}
		}
	}

	return filled
}

func checkCycle2(g *grid, pos XY, traces map[cdir]trace) (int, bool) {
	d := dirs[g.At(pos).ch][0]
	c := pos.Add(d)
	n := 1
	for c != pos {
		if tr, ok := traces[cdir{c, d}]; ok {
			c, d = tr.out.c, tr.out.d
			n += tr.n
		} else {
			ch := g.At(c).ch
			if ch == '.' {
				return 0, false
			}
			ds := dirs[ch]
			if ds[0] == d.Neg() {
				d = ds[1]
			} else {
				d = ds[0]
			}
		}
		c = c.Add(d)
		n++
	}
	return n, true
}

func fillAround(g *grid, pos XY, q *Queue[XY]) {
	for _, d := range HVDirs {
		c := pos.Add(d)
		if g.Dim.HasInside(c) && g.At(c).ch == '.' {
			q.Push(c)
		}
	}
}

func candidates(g *grid, pos XY) []byte {
	cs := []byte(nil)
loop:
	for _, ch := range chars {
		ds := dirs[ch]
		for _, d := range HVDirs {
			c := pos.Add(d)

			if ds[0] == d || ds[1] == d {
				if !g.Dim.HasInside(c) {
					continue loop
				}
				ch2 := g.At(c).ch
				if ch2 == '#' {
					continue loop
				}
				if ch2 != '.' {
					ok := false
					for _, d2 := range dirs[ch2] {
						if d2.Add(d) == P0 {
							ok = true
						}
					}
					if !ok {
						continue loop
					}
				}
			} else {
				if g.Dim.HasInside(c) {
					ch2 := g.At(c).ch
					if ch2 != '.' && ch2 != '#' {
						ok := true
						for _, d2 := range dirs[ch2] {
							if d2.Add(d) == P0 {
								ok = false
							}
						}
						if !ok {
							continue loop
						}
					}
				}
			}
		}
		cs = append(cs, ch)
	}
	return cs
}
