package main

import (
	"slices"
	"strconv"
	"strings"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 5
	example = `

[9] [*9] [/2] [1->9] [oct] [bksp]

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
	f := SplitFieldsDelim(p.ReadLine(), " []")

	res := map[int]bool{}
	press1(f, 0, 0, res)
	for x := range res {
		s1 += x
	}
	p.PartOne(s1)

	res = map[int]bool{}
	press2(f, 0, res)
	for x := range res {
		s2 += x
	}
	p.PartTwo(s2)
}

func press1(f []string, x, n int, res map[int]bool) {
	res[x] = true
	if n == 3 {
		return
	}
	for _, step := range f {
		y := apply(x, step)
		press1(f, y, n+1, res)
	}
}

func press2(f []string, x int, res map[int]bool) {
	if res[x] {
		return
	}
	res[x] = true
	for _, step := range f {
		y := apply(x, step)
		if y < 10000 {
			press2(f, y, res)
		}
	}
}

func apply(x int, step string) int {
	i := strings.Index(step, "->")
	switch {
	case step == "bksp":
		return x / 10
	case step == "oct":
		if x == 0 {
			return 0
		}
		s := []byte(nil)
		for x > 0 {
			s = append(s, '0'+byte(x%8))
			x /= 8
		}
		slices.Reverse(s)
		return ParseInt(string(s))
	case step[0] == '*':
		return x * ParseInt(step[1:])
	case step[0] == '/':
		return x / ParseInt(step[1:])
	case i > 0:
		s := strconv.Itoa(x)
		s = strings.ReplaceAll(s, step[:1], step[3:4])
		return ParseInt(s)
	default:
		return x*10 + ParseInt(step)
	}
}
