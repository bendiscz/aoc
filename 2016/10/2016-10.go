package main

import (
	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2016
	day     = 10
	example = `

value 5 goes to bot 2
bot 2 gives low to bot 1 and high to bot 0
value 3 goes to bot 1
bot 1 gives low to output 1 and high to bot 0
bot 0 gives low to output 2 and high to output 0
value 2 goes to bot 2

`
)

func main() {
	Run(year, day, example, solve)
}

type bot struct {
	input  []int
	lo, hi target
}

type target struct {
	id   int
	term bool
}

func (b *bot) recv(x int) {
	b.input = append(b.input, x)
}

func (b *bot) send(bots map[int]*bot, out map[int]int) (bool, bool) {
	if len(b.input) < 2 {
		return false, false
	}
	x, y := b.input[0], b.input[1]
	b.input = b.input[2:]
	if x > y {
		x, y = y, x
	}
	if b.lo.term {
		out[b.lo.id] = x
	} else {
		bots[b.lo.id].recv(x)
	}
	if b.hi.term {
		out[b.hi.id] = y
	} else {
		bots[b.hi.id].recv(y)
	}
	return true, x == 17 && y == 61
}

func solve(p *Problem) {
	bots := map[int]*bot{}
	out := map[int]int{}

	get := func(id int) *bot {
		b, ok := bots[id]
		if !ok {
			b = &bot{}
			bots[id] = b
		}
		return b
	}

	for p.NextLine() {
		f := SplitFields(p.Line())
		switch f[0] {
		case "bot":
			b := get(ParseInt(f[1]))
			b.lo = target{ParseInt(f[6]), f[5] == "output"}
			b.hi = target{ParseInt(f[11]), f[10] == "output"}
		case "value":
			get(ParseInt(f[5])).recv(ParseInt(f[1]))
		}
	}

	for {
		done := true
		for id, b := range bots {
			sent, hit := b.send(bots, out)
			if sent {
				done = false
			}
			if hit {
				p.PartOne(id)
			}
		}
		if done {
			break
		}
	}
	p.PartTwo(out[0] * out[1] * out[2])
}
