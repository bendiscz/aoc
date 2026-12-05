package main

import (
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

func solve(p *Problem) {
	s1, s2 := 0, 0
	buttons := []button(nil)
	for _, b := range SplitFieldsDelim(p.ReadLine(), " []") {
		buttons = append(buttons, newButton(b))
	}

	res := map[int]bool{}
	search1b(buttons, 0, 0, res)
	for x := range res {
		s1 += x
	}
	p.PartOne(s1)

	res = map[int]bool{}
	search2b(buttons, 0, res)
	for x := range res {
		s2 += x
	}
	p.PartTwo(s2)
}

type button interface {
	press(int) int
}

func newButton(s string) button {
	switch {
	case s == "bksp":
		return bksp{}
	case s == "oct":
		return oct{}
	case s[0] == '*':
		return multiply(parseDigit(s[1]))
	case s[0] == '/':
		return divide(parseDigit(s[1]))
	case strings.Contains(s, "->"):
		return replace{parseDigit(s[0]), parseDigit(s[3])}
	default:
		return digit(parseDigit(s[0]))
	}
}

type digit int

func (b digit) press(x int) int { return x*10 + int(b) }

type multiply int

func (b multiply) press(x int) int { return x * int(b) }

type divide int

func (b divide) press(x int) int { return x / int(b) }

type replace struct{ from, to int }

func (b replace) press(x int) int {
	if x == 0 {
		if b.from == 0 {
			return b.to
		}
		return 0
	}
	y := 0
	for base := 1; x > 0; base *= 10 {
		d := x % 10
		if b.from == d {
			y += base * b.to
		} else {
			y += base * d
		}
		x /= 10
	}
	return y
}

type oct struct{}

func (_ oct) press(x int) int {
	y := 0
	for base := 1; x > 0; base *= 10 {
		y += base * (x % 8)
		x /= 8
	}
	return y
}

type bksp struct{}

func (_ bksp) press(x int) int { return x / 10 }

func search1b(buttons []button, x, n int, res map[int]bool) {
	res[x] = true
	if n == 3 {
		return
	}
	for _, b := range buttons {
		search1b(buttons, b.press(x), n+1, res)
	}
}

func search2b(buttons []button, x int, res map[int]bool) {
	res[x] = true
	for _, b := range buttons {
		y := b.press(x)
		if y < 10000 && !res[y] {
			search2b(buttons, y, res)
		}
	}
}

func parseDigit(b byte) int {
	return int(b - '0')
}
