package main

import (
	. "github.com/bendiscz/aoc/aoc"
)

const (
	year    = 2026
	day     = 7
	example = `

A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B

`
)

func main() {
	Run(year, day, example, solve)
}

func solve(p *Problem) {
	rules := [][]string(nil)
	for p.NextLine() {
		f := SplitFields(p.Line())
		rules = append(rules, f)
	}

	values := solveMatrixSystem(rules)
	//values := solveSparseSystem(rules)
	p.PartOne(values["SHOVEL"])
	p.PartTwo(values["X"])
}

type row struct {
	coef []float32
	x, y float32
}

type indexMap struct {
	indices map[string]int
	keys    []string
}

func newIndexMap() *indexMap {
	return &indexMap{
		indices: map[string]int{},
	}
}

func (m *indexMap) add(key string) {
	if _, ok := m.indices[key]; ok {
		return
	}
	i := len(m.keys)
	m.indices[key] = i
	m.keys = append(m.keys, key)
}

func solveMatrixSystem(rules [][]string) map[string]XY {
	// assign indices
	imap := newIndexMap()
	for _, r := range rules {
		for _, f := range r {
			if f[0] >= 'A' && f[0] <= 'Z' {
				imap.add(f)
			}
		}
	}

	// allocate matrix
	w, n := len(imap.keys), len(rules)
	m := make([]*row, n)
	for i := range n {
		m[i] = &row{}
		m[i].coef = make([]float32, w)
	}

	// fill in the equations
	for i, f := range rules {
		r := m[i]
		r.coef[imap.indices[f[0]]] = 1

		switch f[2] {
		case "at": // A is at 10606,13707
			r.x = float32(ParseInt(f[3]))
			r.y = float32(ParseInt(f[4]))
		case "between": // D is between E and B
			r.coef[imap.indices[f[3]]] = -0.5
			r.coef[imap.indices[f[5]]] = -0.5
		default: // C is -91,+60 from D
			r.coef[imap.indices[f[5]]] = -1
			r.x = float32(ParseInt(f[2]))
			r.y = float32(ParseInt(f[3]))
		}
	}

	for i, p := 0, 0; i < n; p++ {
		// find pivot
		j := i
		for j < n {
			ok := m[j].coef[p] != 0.0
			for k := 0; k < p && ok; k++ {
				ok = m[j].coef[k] == 0.0
			}
			if ok {
				break
			}
			j++
		}
		if j == n {
			continue
		}

		// swap
		m[i], m[j] = m[j], m[i]
		pr := m[i]

		// normalize
		d := pr.coef[p]
		if d != 1 {
			for j := i; j < w; j++ {
				pr.coef[j] /= d
			}
			pr.x /= d
			pr.y /= d
		}

		// eliminate from other rows
		for j := range n {
			if i == j {
				continue
			}
			r := m[j]
			d := r.coef[p]
			if d != 0 {
				for k := range w {
					r.coef[k] -= pr.coef[k] * d
				}
				r.x -= pr.x * d
				r.y -= pr.y * d
			}
		}

		i++
	}

	values := map[string]XY{}
	for _, r := range m {
		//fmt.Printf("%v\n", r)

		i, found := 0, false
		for j := range w {
			if r.coef[j] != 0 {
				if found {
					found = false
					break
				}
				i = j
				found = true
			}
		}

		if found {
			values[imap.keys[i]] = P(int(r.x), int(r.y))
		}
	}
	return values
}

type equation struct {
	coef  map[string]Rational
	x, y  Rational
	pivot string
}

func newEquation() *equation {
	return &equation{
		coef: map[string]Rational{},
	}
}

func (eq *equation) update(key string, value Rational) {
	if value.IsZero() {
		delete(eq.coef, key)
	} else {
		eq.coef[key] = value
	}
}

func findPivot(eqs []*equation, pivots map[string]*equation) (*equation, bool) {
	for _, eq := range eqs {
		if eq.pivot != "" {
			continue
		}
		for key := range eq.coef {
			if _, ok := pivots[key]; !ok {
				eq.pivot = key
				pivots[key] = eq
				return eq, true
			}
		}
	}
	return nil, false
}

func solveSparseSystem(rules [][]string) map[string]XY {
	// build the system
	eqs := []*equation(nil)
	for _, f := range rules {
		eq := newEquation()
		eq.coef[f[0]] = Integer(1)
		switch f[2] {
		case "at": // A is at 10606,13707
			eq.x = Integer(ParseInt(f[3]))
			eq.y = Integer(ParseInt(f[4]))
		case "between": // D is between E and B
			eq.coef[f[3]] = Ratio(-1, 2)
			eq.coef[f[5]] = Ratio(-1, 2)
		default: // C is -91,+60 from D
			eq.coef[f[5]] = Integer(-1)
			eq.x = Integer(ParseInt(f[2]))
			eq.y = Integer(ParseInt(f[3]))
		}
		eqs = append(eqs, eq)
	}

	// solve until there is no pivot
	pivots := map[string]*equation{}
	for {
		peq, ok := findPivot(eqs, pivots)
		if !ok {
			break
		}

		// normalize the pivot
		d := peq.coef[peq.pivot]
		if d != Integer(1) {
			for k, v := range peq.coef {
				peq.update(k, v.Div(d))
			}
			peq.x = peq.x.Div(d)
			peq.y = peq.y.Div(d)
		}

		// eliminate it from other equations
		for _, eq := range eqs {
			if eq == peq {
				continue
			}
			d := eq.coef[peq.pivot]
			if !d.IsZero() {
				keys := Set[string]{}
				for k := range eq.coef {
					keys[k] = SET
				}
				for k := range peq.coef {
					keys[k] = SET
				}
				for k := range keys {
					eq.update(k, eq.coef[k].Sub(peq.coef[k].Mul(d)))
				}
				eq.x = eq.x.Sub(peq.x.Mul(d))
				eq.y = eq.y.Sub(peq.y.Mul(d))
			}
		}
	}

	// extract values
	values := map[string]XY{}
	for key, eq := range pivots {
		if len(eq.coef) == 1 && eq.x.IsInt() && eq.y.IsInt() {
			values[key] = P(eq.x.N(), eq.y.N())
		}
	}

	return values
}
