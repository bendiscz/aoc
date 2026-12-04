package main

import (
	"strings"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 4
	example = `

rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r

`
)

func main() {
	Run(year, day, example, solve)
}

func solve(p *Problem) {
	s1 := 0
	l2 := strings.Builder{}
	for p.NextLine() {
		l := p.Line()
		s1 += count2(l)
		l2.WriteString(l)
	}

	p.PartOne(s1)
	p.PartTwo(count2(l2.String()))
}

func count2(s string) int {
loop:
	for x := 1; ; x++ {
		for i := range s[:x] {
			r := byte('?')
			for j := i; j < len(s); j += x {
				if s[j] == '?' {
					continue
				}
				if s[j] != r && r != '?' {
					continue loop
				}
				r = s[j]
			}
		}
		return x
	}
}
