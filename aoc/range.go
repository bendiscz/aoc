package aoc

import (
	"cmp"
	"fmt"
	"slices"
)

type Range struct {
	lo, hi int
}

func NewRange(a, b int) Range {
	if a > b {
		a, b = b, a
	}
	return Range{a, b}
}

func (r Range) String() string {
	return fmt.Sprintf("<%d;%d>", r.lo, r.hi)
}

func (r Range) Min() int { return r.lo }
func (r Range) Max() int { return r.hi }
func (r Range) Len() int { return r.hi - r.lo + 1 }

func (r Range) Add(d int) Range { return Range{r.lo + d, r.hi + d} }
func (r Range) Mul(x int) Range { return NewRange(x*r.lo, x*r.hi) }

func (r Range) Intersect(r2 Range) (Range, bool) {
	if r.lo > r2.lo {
		r, r2 = r2, r
	}
	lo, hi := max(r.lo, r2.lo), min(r.hi, r2.hi)
	if lo > hi {
		return Range{}, false
	}
	return Range{lo, hi}, true
}

func MergeRanges(rs ...Range) []Range {
	if len(rs) == 0 {
		return nil
	}
	slices.SortFunc(rs, func(a, b Range) int { return cmp.Compare(a.lo, b.lo) })
	m := []Range(nil)
	c := rs[0]
	for _, r := range rs[1:] {
		if r.lo > c.hi+1 {
			m = append(m, c)
			c = r
		} else {
			c.hi = max(c.hi, r.hi)
		}
	}
	m = append(m, c)
	return m
}
