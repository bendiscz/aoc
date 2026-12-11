package main

import (
	"math"
	"slices"

	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 11
	example = `

acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359

`
)

func main() {
	Run(year, day, example, solve)
}

func solve(p *Problem) {
	prog := [][]string(nil)
	for p.NextLine() {
		prog = append(prog, SplitFields(p.Line()))
	}

	p.PartOne(solve1(prog, 2026))
	p.PartTwo(solve2(prog, 2026))
}

func solve1(prog [][]string, acc int) int {
	for _, f := range prog {
		if len(f) > 5 {
			x := ParseInt(f[8])
			if f[7] == "<" {
				if acc >= x {
					continue
				}
			} else {
				if acc <= x {
					continue
				}
			}
		}

		if f[3] == "+" {
			acc += ParseInt(f[4])
		} else {
			acc = ParseInt(f[2]) - acc
		}
	}
	return acc
}

func solve2(prog [][]string, acc int) int {
	spans := []Range{NewRange(acc, acc)}
	for _, f := range slices.Backward(prog) {
		next := []Range(nil)
		for _, s := range spans {
			if len(f) > 5 {
				x, c := ParseInt(f[8]), Range{}
				if f[7] == "<" {
					c = NewRange(x, math.MaxInt)
				} else {
					c = NewRange(math.MinInt, x)
				}
				if i, ok := c.Intersect(s); ok {
					next = append(next, i)
				}
			}

			if f[3] == "+" {
				s = s.Add(-ParseInt(f[4]))
			} else {
				s = s.Mul(-1).Add(ParseInt(f[2]))
			}

			if len(f) > 5 {
				x, c := ParseInt(f[8]), Range{}
				if f[7] == "<" {
					c = NewRange(math.MinInt, x-1)
				} else {
					c = NewRange(x+1, math.MaxInt)
				}
				if i, ok := c.Intersect(s); ok {
					next = append(next, i)
				}
			} else {
				next = append(next, s)
			}
		}

		spans = next
		if len(f) > 5 {
			spans = MergeRanges(spans...)
		}
	}

	count := 0
	for _, s := range spans {
		count += s.Len()
	}
	return count
}
