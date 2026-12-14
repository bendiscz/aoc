package main

import (
	"math"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 8
	example = `

Seed: abcde
Password start: 60
Password length: 8

`
)

func main() {
	Run(year, day, example, solve)
}

func solve(p *Problem) {
	seed := p.ReadLine()[len("Seed: "):]
	start := ParseInts(p.ReadLine())[0] - 1
	length := ParseInts(p.ReadLine())[0]

	s1 := []byte(nil)
	for i := start; i < start+length; i++ {
		s1 = append(s1, find(seed, i))
	}
	p.PartOne(string(s1))

	start += 100_000_000_000_000
	s2 := []byte(nil)
	for i := start; i < start+length; i++ {
		s2 = append(s2, find(seed, i))
	}
	p.PartTwo(string(s2))
}

func find(seed string, pos int) byte {
	for pos >= len(seed) {
		pos = stepBack(len(seed), pos)
	}
	return seed[pos]
}

func stepBack(sl, pos int) int {
	// n - source index of copy
	// m - destination index of copy
	// o - offset (seed length)
	//
	// m = o + n * (n+1) / 2
	// n^2 + n - 2*(m-o) = 0
	// a=1 b=1 c=-2*(m-o)
	// d = 1 + 8*(m-o)
	// n = (sqrt(8*(m-o) + 1) - 1) / 2
	n := int(((math.Sqrt(8*float64(pos-sl) + 1)) - 1) / 2)
	n2 := sl + n*(n+1)/2
	return 2*n - (pos - n2)
}
