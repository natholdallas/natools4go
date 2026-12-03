package flow

import "testing"

func TestIf(t *testing.T) {
	if got := If(true, "a", "b"); got != "a" {
		t.Errorf("If(true) = %q, want %q", got, "a")
	}
	if got := If(false, "a", "b"); got != "b" {
		t.Errorf("If(false) = %q, want %q", got, "b")
	}
}

func TestIfFnLazy(t *testing.T) {
	var a, b int
	incA := func() int { a++; return 1 }
	incB := func() int { b++; return 2 }

	if got := IfFn(true, incA, incB); got != 1 {
		t.Errorf("IfFn(true) = %d, want 1", got)
	}
	if a != 1 || b != 0 {
		t.Errorf("IfFn(true) calls a=%d b=%d, want a=1 b=0", a, b)
	}

	a, b = 0, 0
	if got := IfFn(false, incA, incB); got != 2 {
		t.Errorf("IfFn(false) = %d, want 2", got)
	}
	if a != 0 || b != 1 {
		t.Errorf("IfFn(false) calls a=%d b=%d, want a=0 b=1", a, b)
	}
}

func TestCoalesce(t *testing.T) {
	if got := Coalesce("", "", "x"); got != "x" {
		t.Errorf("Coalesce strings = %q, want %q", got, "x")
	}
	if got := Coalesce(0, 3, 4); got != 3 {
		t.Errorf("Coalesce ints = %d, want 3", got)
	}
	if got := Coalesce[int](); got != 0 {
		t.Errorf("Coalesce empty = %d, want 0", got)
	}
	v := 9
	if got := Coalesce[*int](nil, &v); got != &v {
		t.Errorf("Coalesce pointer = %v, want %v", got, &v)
	}
}
