package aoc

import (
	"slices"
	"testing"
)

func TestNewRange(t *testing.T) {
	tests := []struct {
		a, b int
		want Range
	}{
		{0, 0, Range{}},
		{10, 20, Range{10, 20}},
		{-10, -20, Range{-20, -10}},
	}
	for _, tc := range tests {
		if got := NewRange(tc.a, tc.b); got != tc.want {
			t.Errorf("NewRange(%d, %d) got = %v; want = %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestRange_String(t *testing.T) {
	tests := []struct {
		r    Range
		want string
	}{
		{Range{}, "<0;0>"},
		{NewRange(0, 1), "<0;1>"},
		{NewRange(10, 20), "<10;20>"},
		{NewRange(-1, -2), "<-2;-1>"},
	}
	for _, tc := range tests {
		if got := tc.r.String(); got != tc.want {
			t.Errorf("Range{%d, %d}.String() got = %v; want = %v", tc.r.lo, tc.r.hi, got, tc.want)
		}
	}
}

func TestRange_Len(t *testing.T) {
	tests := []struct {
		r    Range
		want int
	}{
		{Range{}, 1},
		{NewRange(0, 1), 2},
		{NewRange(10, 20), 11},
		{NewRange(-1, -2), 2},
	}
	for _, tc := range tests {
		if got := tc.r.Len(); got != tc.want {
			t.Errorf("%v.Len() got = %v; want = %v", tc.r, got, tc.want)
		}
	}
}

func TestRange_Add(t *testing.T) {
	tests := []struct {
		r    Range
		d    int
		want Range
	}{
		{Range{}, 0, Range{}},
		{NewRange(0, 1), 2, NewRange(2, 3)},
		{NewRange(10, 20), -11, NewRange(-1, 9)},
	}
	for _, tc := range tests {
		if got := tc.r.Add(tc.d); got != tc.want {
			t.Errorf("%v.Add(%d) got = %v; want = %v", tc.r, tc.d, got, tc.want)
		}
	}
}

func TestRange_Mul(t *testing.T) {
	tests := []struct {
		r    Range
		x    int
		want Range
	}{
		{Range{}, 3, Range{}},
		{NewRange(0, 1), 0, Range{}},
		{NewRange(10, 20), 3, NewRange(30, 60)},
		{NewRange(10, 20), -2, NewRange(-20, -40)},
	}
	for _, tc := range tests {
		if got := tc.r.Mul(tc.x); got != tc.want {
			t.Errorf("%v.Mul(%d) got = %v; want = %v", tc.r, tc.x, got, tc.want)
		}
	}
}

func TestRange_Intersect(t *testing.T) {
	tests := []struct {
		a, b Range
		want Range
		ok   bool
	}{
		{NewRange(1, 10), NewRange(1, 10), NewRange(1, 10), true},
		{NewRange(1, 10), NewRange(3, 8), NewRange(3, 8), true},
		{NewRange(1, 10), NewRange(5, 15), NewRange(5, 10), true},
		{NewRange(1, 10), NewRange(10, 20), NewRange(10, 10), true},
		{NewRange(3, 7), NewRange(1, 5), NewRange(3, 5), true},
		{NewRange(1, 2), NewRange(3, 4), Range{}, false},
		{NewRange(-1, -1), NewRange(0, 0), Range{}, false},
	}
	for _, tc := range tests {
		if got, ok := tc.a.Intersect(tc.b); ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("%v.Intersect(%v) got = %v (%v); want = %v (%v)", tc.a, tc.b, got, ok, tc.want, tc.ok)
		}
	}
}

func TestMergeRanges(t *testing.T) {
	tests := []struct {
		r    []Range
		want []Range
	}{
		{nil, nil},
		{
			[]Range{NewRange(1, 1), NewRange(0, 0), NewRange(2, 2)},
			[]Range{NewRange(0, 2)},
		},
		{
			[]Range{NewRange(1, 10), NewRange(3, 8), NewRange(5, 5)},
			[]Range{NewRange(1, 10)},
		},
		{
			[]Range{NewRange(4, 5), NewRange(1, 2), NewRange(6, 6)},
			[]Range{NewRange(1, 2), NewRange(4, 6)},
		},
	}
	for _, tc := range tests {
		got := MergeRanges(tc.r...)
		if !slices.Equal(got, tc.want) {
			t.Errorf("MergeRanges(%v) got = %v; want = %v", tc.r, got, tc.want)
		}
	}
}
