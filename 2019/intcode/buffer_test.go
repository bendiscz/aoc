package intcode

import "testing"

func TestBuffer(t *testing.T) {
	b := newBuffer()

	if want, got := 0, b.len(); got != want {
		t.Fatalf("b.len() = %#v; want %#v", got, want)
	}

	{
		_, ok := b.read()
		if ok {
			t.Fatalf("b.read() = _, %#v; want _, true", ok)
		}
	}

	v, w := 0, 0
	for range 700 {
		b.write(v)
		v++
	}

	if want, got := 700, b.len(); got != want {
		t.Fatalf("b.len() = %#v; want %#v", got, want)
	}

	for range 1000 {
		b.write(v)
		v++
	}

	if want, got := 1700, b.len(); got != want {
		t.Fatalf("b.len() = %#v; want %#v", got, want)
	}

	for range 1600 {
		got, ok := b.read()
		if !ok || got != w {
			t.Fatalf("b.read() = %#v, %#v; want %#v, true", got, ok, w)
		}
		w++
	}

	if want, got := 100, b.len(); got != want {
		t.Fatalf("b.len() = %#v; want %#v", got, want)
	}

	for range 2000 {
		b.write(v)
		v++
	}

	if want, got := 2100, b.len(); got != want {
		t.Fatalf("b.len() = %#v; want %#v", got, want)
	}

	for range 2100 {
		got, ok := b.read()
		if !ok || got != w {
			t.Fatalf("b.read() = %#v, %#v; want %#v, true", got, ok, w)
		}
		w++
	}

	if want, got := 0, b.len(); got != want {
		t.Fatalf("b.len() = %#v; want %#v", got, want)
	}

	{
		_, ok := b.read()
		if ok {
			t.Fatalf("b.read() = _, %#v; want _, true", ok)
		}
	}
}
