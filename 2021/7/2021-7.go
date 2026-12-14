package main

import (
	"math"
	"strings"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2021
	day     = 7
	example = `

16,1,2,0,4,2,7,1,2,14

`
)

func main() {
	Run(year, day, example, solve)
}

func solve(p *Problem) {
	var positions []int
	hi := 0
	for str := range strings.SplitSeq(strings.TrimSpace(p.ReadAll()), ",") {
		p := ParseInt(str)
		positions = append(positions, ParseInt(str))
		if p > hi {
			hi = p
		}
	}

	p.PartOne(solvePart(positions, hi, func(d int) int { return d }))
	p.PartTwo(solvePart(positions, hi, func(d int) int { return (d + 1) * d / 2 }))
}

func solvePart(positions []int, hi int, dist func(int) int) int {
	lo := math.MaxInt
	for x := 0; x <= hi; x++ {
		fuel := 0
		for _, p := range positions {
			d := Abs(x - p)
			fuel += dist(d)
		}
		if fuel < lo {
			lo = fuel
		}
	}

	return lo
}
