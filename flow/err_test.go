package flow

import (
	"errors"
	"testing"
)

var errBoom = errors.New("boom")

func recovered(fn func()) (v any) {
	defer func() { v = recover() }()
	fn()
	return nil
}

func TestMustNil(t *testing.T) {
	Must(nil)
}

func TestMustPanics(t *testing.T) {
	got := recovered(func() { Must(errBoom) })
	err, ok := got.(error)
	if !ok {
		t.Fatalf("Must panic value = %v, want an error", got)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("Must panic error = %v, want %v", err, errBoom)
	}
}

func TestMustValue(t *testing.T) {
	if got := MustValue(42, nil); got != 42 {
		t.Errorf("MustValue(42, nil) = %d, want 42", got)
	}
	got := recovered(func() { MustValue(0, errBoom) })
	err, ok := got.(error)
	if !ok {
		t.Fatalf("MustValue panic value = %v, want an error", got)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("MustValue panic error = %v, want %v", err, errBoom)
	}
}

func TestMustIf(t *testing.T) {
	MustIf(false, errBoom)
	MustIf(true, nil)

	got := recovered(func() { MustIf(true, errBoom) })
	err, ok := got.(error)
	if !ok {
		t.Fatalf("MustIf panic value = %v, want an error", got)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("MustIf panic error = %v, want %v", err, errBoom)
	}
}

func TestMustMap(t *testing.T) {
	if got := MustMap(42, nil, nil); got != 42 {
		t.Errorf("MustMap(42, nil) = %d, want 42", got)
	}

	mapped := errors.New("mapped")
	got := recovered(func() { MustMap(0, errBoom, func(error) error { return mapped }) })
	err, ok := got.(error)
	if !ok {
		t.Fatalf("MustMap panic value = %v, want an error", got)
	}
	if !errors.Is(err, mapped) {
		t.Errorf("MustMap panic error = %v, want %v", err, mapped)
	}

	got = recovered(func() { MustMap(0, errBoom, nil) })
	err, ok = got.(error)
	if !ok {
		t.Fatalf("MustMap nil f panic value = %v, want an error", got)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("MustMap nil f panic error = %v, want %v", err, errBoom)
	}
}

func TestMustWrap(t *testing.T) {
	MustWrap(nil, "ctx")

	got := recovered(func() { MustWrap(errBoom, "load config") })
	err, ok := got.(error)
	if !ok {
		t.Fatalf("MustWrap panic value = %v, want an error", got)
	}
	if got, want := err.Error(), "load config: boom"; got != want {
		t.Errorf("MustWrap message = %q, want %q", got, want)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("MustWrap panic error = %v, want it to wrap %v", err, errBoom)
	}
}

func TestMustWrapf(t *testing.T) {
	MustWrapf(nil, "load user %d", 7)

	got := recovered(func() { MustWrapf(errBoom, "load user %d", 7) })
	err, ok := got.(error)
	if !ok {
		t.Fatalf("MustWrapf panic value = %v, want an error", got)
	}
	if got, want := err.Error(), "load user 7: boom"; got != want {
		t.Errorf("MustWrapf message = %q, want %q", got, want)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("MustWrapf panic error = %v, want it to wrap %v", err, errBoom)
	}
}

func TestWrapNil(t *testing.T) {
	if err := Wrap(nil, "ctx"); err != nil {
		t.Errorf("Wrap(nil) = %v, want nil", err)
	}
	if err := Wrapf(nil, "ctx %d", 1); err != nil {
		t.Errorf("Wrapf(nil) = %v, want nil", err)
	}
}

func TestWrap(t *testing.T) {
	err := Wrap(errBoom, "load config")
	if got, want := err.Error(), "load config: boom"; got != want {
		t.Errorf("Wrap message = %q, want %q", got, want)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("Wrap = %v, want it to wrap %v", err, errBoom)
	}
}

func TestWrapf(t *testing.T) {
	err := Wrapf(errBoom, "load user %d", 7)
	if got, want := err.Error(), "load user 7: boom"; got != want {
		t.Errorf("Wrapf message = %q, want %q", got, want)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("Wrapf = %v, want it to wrap %v", err, errBoom)
	}
}

func TestFirst(t *testing.T) {
	if err := First(nil, nil); err != nil {
		t.Errorf("First(nil, nil) = %v, want nil", err)
	}
	err1, err2 := errors.New("one"), errors.New("two")
	if err := First(nil, err1, err2); err != err1 {
		t.Errorf("First(nil, err1, err2) = %v, want err1", err)
	}
	if err := First(nil, nil, err2); err != err2 {
		t.Errorf("First(nil, nil, err2) = %v, want err2", err)
	}
}

func TestCatch(t *testing.T) {
	if err := Catch(func() {}); err != nil {
		t.Errorf("Catch(no panic) = %v, want nil", err)
	}

	err := Catch(func() { panic("boom") })
	if err == nil || err.Error() != "boom" {
		t.Errorf("Catch(panic string) = %v, want message %q", err, "boom")
	}

	err = Catch(func() { panic(errBoom) })
	if !errors.Is(err, errBoom) {
		t.Errorf("Catch(panic error) = %v, want it to be %v", err, errBoom)
	}
}
