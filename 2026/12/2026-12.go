package main

import (
	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 12
	example = `

Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##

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

func newGrid(n int) *grid {
	return &grid{Matrix: NewMatrix[cell](Rectangle(n, 0))}
}

type room struct {
	mun *grid
	rec *grid
}

type schema struct {
	mid   int
	rooms map[byte]room
}

var dirs = []XY{PosX, PosY, NegX, NegY}

type cross struct {
	cost [4][4]int
}

func mundaneCross(g *grid, mid int) cross {
	c := cross{}
	for i, s := range [4]XY{P(0, mid), P(mid, 0), P(2*mid, mid), P(mid, 2*mid)} {
		r := mundaneSearch(g, s)
		copy(c.cost[i][:], r[:])
	}
	return c
}

func mundaneSearch(g *grid, s XY) (r [4]int) {
	type state struct {
		c XY
		l int
	}
	q := Queue[state]{}
	v := map[XY]bool{}
	q.Push(state{s, 0})
	for q.Len() > 0 {
		st := q.Pop()
		if v[st.c] {
			continue
		}
		v[st.c] = true

		if !g.Dim.HasInside(st.c) {
			if st.l > 1 {
				switch {
				case st.c.X < 0:
					r[0] = st.l
				case st.c.Y < 0:
					r[1] = st.l
				case st.c.X == g.Dim.X:
					r[2] = st.l
				case st.c.Y == g.Dim.Y:
					r[3] = st.l
				}
			}
			continue
		}

		for _, dir := range dirs {
			c := st.c.Add(dir)
			if !g.Dim.HasInside(c) || g.At(c).ch != '#' {
				q.Push(state{c, st.l + 1})
			}
		}
	}
	return
}

func recursiveCross(g *grid, mid int, d map[byte]cross) cross {
	c := cross{}
	for i, s := range [4]XY{P(0, mid), P(mid, 0), P(2*mid, mid), P(mid, 2*mid)} {
		r := recursiveSearch(g, s, i, d)
		copy(c.cost[i][:], r[:])
	}
	return c
}

func recursiveSearch(g *grid, s XY, si int, d map[byte]cross) (r [4]int) {
	type pos struct {
		c XY
		d int
	}
	type state struct {
		p pos
		l int
	}
	q := Queue[state]{}
	v := map[pos]bool{}
	q.Push(state{pos{s, si}, 0})
	for q.Len() > 0 {
		st := q.Pop()
		if v[st.p] {
			continue
		}
		v[st.p] = true

		if !g.Dim.HasInside(st.p.c) {
			switch {
			case st.p.c.X < 0:
				r[0] = st.l
			case st.p.c.Y < 0:
				r[1] = st.l
			case st.p.c.X == g.Dim.X:
				r[2] = st.l
			case st.p.c.Y == g.Dim.Y:
				r[3] = st.l
			}
			continue
		}

		cr := d[g.At(st.p.c).ch]
		for i, dir := range dirs {
			l := cr.cost[st.p.d][(i+2)%4]
			if l > 0 {
				q.Push(state{pos{st.p.c.Add(dir), i}, st.l + l})
			}
		}
	}
	return
}

func solve(p *Problem) {
	s := parseSchema(p)
	d1 := map[byte]cross{}
	for id, r := range s.rooms {
		d1[id] = mundaneCross(r.mun, s.mid)
	}
	for range 8 {
		d2 := map[byte]cross{}
		for id, r := range s.rooms {
			d2[id] = recursiveCross(r.rec, s.mid, d1)
		}
		d1 = d2
	}
	p.PartOne(recursiveCross(s.rooms['T'].rec, s.mid, d1).cost[0][2] - 1)
	p.PartTwo("Merry Christmas!")
}

func parseSchema(p *Problem) *schema {
	p.SkipLines(3)
	n := len(p.Line())
	p.Reset()

	s := &schema{mid: n / 2, rooms: map[byte]room{}}

	for p.NextLine() {
		id := p.Line()[6]
		p.SkipLines(1)

		r := room{newGrid(n), newGrid(n)}
		for range n {
			ParseVectorFunc(r.rec.AppendRow(), p.ReadLine(), func(b byte) cell { return cell{b} })
		}
		p.SkipLines(1)
		for range n {
			ParseVectorFunc(r.mun.AppendRow(), p.ReadLine(), func(b byte) cell { return cell{b} })
		}
		p.SkipLines(2)

		s.rooms[id] = r
	}

	return s
}
