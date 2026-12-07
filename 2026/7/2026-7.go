package main

import (
	"fmt"
	"maps"
	"strings"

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

type rule2 struct {
	key    string
	params []string
}

func solve(p *Problem) {
	rules := map[string][]string{}
	rules2 := []rule2(nil)
	for p.NextLine() {
		f := SplitFields(p.Line())
		rules[f[0]] = f[2:]
		rules2 = append(rules2, rule2{f[0], f[2:]})
	}

	p.PartOne(eval(rules, "SHOVEL"))
	//eval3(rules)
	eval4(rules2)
	//p.PartTwo(s2)
	//os.Exit(1)
}

func eval(rules map[string][]string, rule string) XY {
	r := rules[rule]

	if len(r) == 0 {
		panic(rule)
	}

	switch r[0] {
	case "at":
		return P(ParseInt(r[1]), ParseInt(r[2]))
	case "between":
		a := eval(rules, r[1]).Add(eval(rules, r[3]))
		return P(a.X/2, a.Y/2)
	default:
		d := P(ParseInt(r[0]), ParseInt(r[1]))
		return d.Add(eval(rules, r[3]))
	}
}

func eval2(rules map[string][]string) map[string]XY {
	values, done := map[string]XY{}, false
	for !done {
		done = true
		for key := range maps.Keys(rules) {
			r := rules[key]

			switch r[0] {
			case "at":
				values[key] = P(ParseInt(r[1]), ParseInt(r[2]))
				delete(rules, key)
				done = false
				break

			case "between":
				a, okA := values[r[1]]
				b, okB := values[r[3]]
				c, okC := values[key]
				if okA && okB {
					a = a.Add(b)
					values[key] = P(a.X/2, a.Y/2)
					delete(rules, key)
					done = false
					break
				}
				if okA && okC {
					values[r[3]] = c.Add(c.Sub(a))
					delete(rules, key)
					done = false
					break
				}
				if okB && okC {
					values[r[1]] = c.Add(c.Sub(b))
					delete(rules, key)
					done = false
					break
				}
				break

			default:
				if a, ok := values[r[3]]; ok {
					values[key] = a.Add(P(ParseInt(r[0]), ParseInt(r[1])))
					delete(rules, key)
					done = false
					break
				}
				if c, ok := values[key]; ok {
					values[r[3]] = c.Sub(P(ParseInt(r[0]), ParseInt(r[1])))
					delete(rules, key)
					done = false
					break
				}
				break
			}
		}
	}

	for k, v := range rules {
		//fmt.Printf("%s is %v\n", k, v)
		known := []string(nil)
		if _, ok := values[k]; ok {
			known = append(known, k)
		}
		switch v[0] {
		case "between":
			if _, ok := values[v[1]]; ok {
				known = append(known, v[1])
			}
			if _, ok := values[v[3]]; ok {
				known = append(known, v[3])
			}
		default:
			if _, ok := values[v[3]]; ok {
				known = append(known, v[3])
			}
		}
		if len(known) > 0 {
			fmt.Printf("%s is %v\n", k, v)
			fmt.Printf("---------------------------------------------------------------------------- SOMETHING!!! %v\n", known)
		}
	}

	return values
}

type row struct {
	coef []Rational
	x    Rational
	y    Rational
}

type rowf struct {
	coef []float64
	x    float64
	y    float64
}

func (r *row) String() string {
	sb := strings.Builder{}
	for _, c := range r.coef {
		sb.WriteString(fmt.Sprintf("%v", c.ToFloat32()))
		//sb.WriteString(",")
	}
	sb.WriteString(";")
	sb.WriteString(r.x.String())
	sb.WriteString(",")
	sb.WriteString(r.y.String())
	return sb.String()
}

func (r *rowf) String() string {
	sb := strings.Builder{}
	sb.WriteString(">")
	for _, c := range r.coef {
		sb.WriteString(fmt.Sprintf("%v", c))
		sb.WriteString(",")
	}
	sb.WriteString(";")
	sb.WriteString(fmt.Sprintf("%v", r.x))
	sb.WriteString(",")
	sb.WriteString(fmt.Sprintf("%v", r.y))
	return sb.String()
}

func eval3(rules map[string][]string) {
	indices := map[string]int{}
	for k := range rules {
		indices[k] = len(indices)
	}

	n := len(indices)
	m := make([]*row, n)
	for i := range n {
		m[i] = &row{}
		m[i].coef = make([]Rational, n)
	}

	for key, rule := range rules {
		i := indices[key]
		r := m[i]
		r.coef[i] = Integer(1)

		switch rule[0] {
		case "at":
			r.x = Integer(ParseInt(rule[1]))
			r.y = Integer(ParseInt(rule[2]))
			break
		case "between":
			r.coef[indices[rule[1]]] = Ratio(-1, 2)
			r.coef[indices[rule[3]]] = Ratio(-1, 2)
			break
		default:
			r.coef[indices[rule[3]]] = Integer(-1)
			r.x = Integer(ParseInt(rule[0]))
			r.y = Integer(ParseInt(rule[1]))
			break
		}

	}

	for i := range n {
		// find pivot
		j := i
		for j < n {
			ok := !m[j].coef[i].IsZero()
			for k := 0; k < i && ok; k++ {
				ok = m[j].coef[k].IsZero()
			}
			if ok {
				break
			}
			j++
		}
		if j == n {
			//continue
			panic("no pivot found")
		}

		// swap
		m[i], m[j] = m[j], m[i]
		r := m[i]

		//fmt.Printf("pivot: %v\n", r)

		// normalize
		d := r.coef[i]
		for j := i; j < n; j++ {
			r.coef[j] = r.coef[j].Div(d)
		}
		r.x = r.x.Div(d)
		r.y = r.y.Div(d)

		//fmt.Printf("norm: %v\n", r)

		// subtract from other rows
		for j := range n {
			if i == j {
				continue
			}
			r2 := m[j]
			d := r2.coef[i]

			for k := range n {
				r2.coef[k] = r2.coef[k].Sub(r.coef[k].Mul(d))
			}
			r2.x = r2.x.Sub(r.x.Mul(d))
			r2.y = r2.y.Sub(r.y.Mul(d))
		}
	}

	//for _, r := range m {
	//	fmt.Printf("row: %v\n", r)
	//}

	values := map[string]XY{}
	for r, i := range indices {
		x := m[i].x.N()
		y := m[i].y.N()
		values[r] = P(x, y)
	}
	//fmt.Printf("values: %v\n", values)
	fmt.Printf("SHOVEL: %v\n", values["SHOVEL"])
	fmt.Printf("X: %v\n", values["X"])
}

func addIndex(indices map[string]int, key string) {
	if _, ok := indices[key]; !ok {
		indices[key] = len(indices)
	}
}

type indexMap struct {
	indices map[string]int
	keys    []string
}

func newIndexMap() *indexMap {
	return &indexMap{
		indices: map[string]int{},
		keys:    nil,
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

func eval4(rules []rule2) {
	imap := newIndexMap()
	for _, r := range rules {
		imap.add(r.key)
		switch r.params[0] {
		case "at":
			break
		case "between":
			imap.add(r.params[1])
			imap.add(r.params[3])
			break
		default:
			imap.add(r.params[3])
			break
		}
	}
	fmt.Printf("indices: %v\n", imap.indices)

	n, nr := len(imap.keys), len(rules)
	m := make([]*rowf, nr)
	for i := range nr {
		m[i] = &rowf{}
		m[i].coef = make([]float64, n)
	}

	i := 0
	for _, rule := range rules {
		r := m[i]
		i++

		r.coef[imap.indices[rule.key]] = 1

		switch rule.params[0] {
		case "at":
			r.x = float64(ParseInt(rule.params[1]))
			r.y = float64(ParseInt(rule.params[2]))
			break
		case "between":
			r.coef[imap.indices[rule.params[1]]] = -0.5
			r.coef[imap.indices[rule.params[3]]] = -0.5
			break
		default:
			r.coef[imap.indices[rule.params[3]]] = -1
			r.x = float64(ParseInt(rule.params[0]))
			r.y = float64(ParseInt(rule.params[1]))
			break
		}
	}

	//for _, r := range m {
	//	fmt.Printf("%v\n", r)
	//}
	//
	fmt.Printf("---\n")

	i, ii := 0, 0
	for i < nr {
		// find pivot
		j := i
		for j < nr {
			ok := m[j].coef[ii] != 0.0
			for k := 0; k < ii && ok; k++ {
				ok = m[j].coef[k] == 0.0
			}
			if ok {
				break
			}
			j++
		}
		if j == nr {
			fmt.Printf("pivot not found\n")
			ii++
			continue
			//panic("no pivot found")
		}

		// swap
		m[i], m[j] = m[j], m[i]
		r := m[i]

		fmt.Printf("pivot: %v\n", r)

		// normalize
		d := r.coef[ii]
		for j := i; j < n; j++ {
			r.coef[j] /= d
		}
		r.x /= d
		r.y /= d

		//fmt.Printf(" norm: %v\n", r)

		// subtract from other rows
		for j := range nr {
			if i == j {
				continue
			}
			r2 := m[j]
			d := r2.coef[ii]

			for k := range n {
				r2.coef[k] -= r.coef[k] * d
			}
			r2.x -= r.x * d
			r2.y -= r.y * d
		}

		i++
		ii++
	}

	values := map[string]XY{}
	for _, r := range m {
		fmt.Printf("%v\n", r)

		i, found := 0, false
		for j := range n {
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

	fmt.Printf("values: %v\n", values)
	fmt.Printf("SHOVEL: %v\n", values["SHOVEL"])
	fmt.Printf("X: %v\n", values["X"])

}

// PNFWRK	:-1000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000;323,206

// RSCSQH	:-0.5000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000;0,0
