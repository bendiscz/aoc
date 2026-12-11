package main

import (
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

	p.PartOne(solve1(prog))
	p.PartTwo(solve2(prog))
}

func solve1(prog [][]string) int {
	acc := 2026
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

type span = Interval[int]

func solve2(prog [][]string) int {
	spans := NewIntervalSet(2026, 2026)
	for _, f := range slices.Backward(prog) {
		next := []span(nil)
		for _, s := range spans {
			if len(f) > 5 {
				x, s2 := ParseInt(f[8]), span{}
				if f[7] == "<" {
					s2 = s.GE(x)
				} else {
					s2 = s.LE(x)
				}
				if s2.NonEmpty() {
					next = append(next, s2)
				}
			}

			if f[3] == "+" {
				s = s.Add(-ParseInt(f[4]))
			} else {
				s = s.Mul(-1).Add(ParseInt(f[2]))
			}

			if len(f) > 5 {
				x, s2 := ParseInt(f[8]), span{}
				if f[7] == ">" {
					s2 = s.GE(x + 1)
				} else {
					s2 = s.LE(x - 1)
				}
				if s2.NonEmpty() {
					next = append(next, s2)
				}
			} else {
				next = append(next, s)
			}
		}

		spans = MergeIntervals(next...)
	}

	count := 0
	for _, s := range spans {
		count += s.Len()
	}
	return count
}
