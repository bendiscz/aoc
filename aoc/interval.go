package aoc

import (
	"fmt"
	"sort"
)

// Interval `x1 <= x < x2`.
type Interval[T IntegerNumber] struct {
	X1, X2 T
}

// NewInterval creates an Interval from inclusive bounds.
func NewInterval[T IntegerNumber](b1, b2 T) Interval[T] {
	if b2 < b1 {
		b1, b2 = b2, b1
	}
	return Interval[T]{b1, b2 + 1}
}

func (i Interval[T]) Len() T { return i.X2 - i.X1 }
func (i Interval[T]) Min() T { return i.X1 }
func (i Interval[T]) Max() T { return i.X2 - 1 }

func (i Interval[T]) NonEmpty() bool {
	return i.X2 > i.X1
}

func (i Interval[T]) ToSet() IntervalSet[T] {
	s := [...]Interval[T]{i}
	return s[:]
}

func (i Interval[T]) Add(x T) Interval[T] {
	return Interval[T]{i.X1 + x, i.X2 + x}
}

func (i Interval[T]) Mul(x T) Interval[T] {
	if !i.NonEmpty() {
		return Interval[T]{}
	}
	return NewInterval(i.Min()*x, i.Max()*x)
}

func (i Interval[T]) GE(x T) Interval[T] {
	if x >= i.X2 {
		return Interval[T]{}
	}
	return Interval[T]{max(x, i.X1), i.X2}
}

func (i Interval[T]) LE(x T) Interval[T] {
	if x < i.X1 {
		return Interval[T]{}
	}
	return Interval[T]{i.X1, min(x+1, i.X2)}
}

func (i Interval[T]) String() string {
	return fmt.Sprintf("[%v; %v]", i.X1, i.X2)
}

type IntervalSet[T IntegerNumber] []Interval[T]

func NewIntervalSet[T IntegerNumber](b1, b2 T) IntervalSet[T] {
	return NewInterval(b1, b2).ToSet()
}

func MergeIntervals[T IntegerNumber](intervals ...Interval[T]) IntervalSet[T] {
	if len(intervals) == 0 {
		return nil
	}

	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i].X1 == intervals[j].X1 {
			return intervals[i].X2 < intervals[j].X2
		}
		return intervals[i].X1 < intervals[j].X1
	})

	r := IntervalSet[T](nil)
	c := intervals[0]
	for _, i := range intervals[1:] {
		if i.X1 > c.X2 {
			if c.NonEmpty() {
				r = append(r, c)
			}
			c = i
		} else {
			c.X2 = max(c.X2, i.X2)
		}
	}
	if c.NonEmpty() {
		r = append(r, c)
	}
	return r
}
