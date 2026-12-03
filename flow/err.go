package flow

import "fmt"

// Wrap annotates err as "msg: err", keeping the wrapped error in the chain for
// errors.Is and errors.As. It returns nil when err is nil.
func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}

// Wrapf is Wrap with an fmt.Sprintf-formatted message. It returns nil when err
// is nil.
func Wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}

// Must panics with err when err is non-nil and does nothing otherwise.
func Must(err error) {
	if err != nil {
		panic(err)
	}
}

// MustValue panics with err when err is non-nil and returns v otherwise.
func MustValue[T any](v T, err error) T {
	Must(err)
	return v
}

// MustIf panics with err when cond is true and err is non-nil. It collapses the
// "reject when a condition holds" case, which If+Must spells awkwardly because
// it needs a nil error for the branch that must not fail.
func MustIf(cond bool, err error) {
	if cond && err != nil {
		panic(err)
	}
}

// MustMap returns v when err is nil and panics with f(err) otherwise. A nil f
// panics with err unchanged, so one mapping helper per error class turns a
// value+error call site into a straight-line expression.
func MustMap[T any](v T, err error, f func(error) error) T {
	if err != nil {
		if f == nil {
			panic(err)
		}
		panic(f(err))
	}
	return v
}

// MustWrap panics with Wrap(err, msg) when err is non-nil, so the recovered
// value stays wrapped and satisfies errors.Is.
func MustWrap(err error, msg string) {
	if err != nil {
		panic(Wrap(err, msg))
	}
}

// MustWrapf panics with Wrapf(err, format, args...) when err is non-nil.
func MustWrapf(err error, format string, args ...any) {
	if err != nil {
		panic(Wrapf(err, format, args...))
	}
}

// First returns the first non-nil error in errs, or nil when all are nil. The
// returned error keeps its identity; it is not wrapped.
func First(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// Catch runs fn and converts a panic into a non-nil error: an error panic value
// keeps its identity, anything else becomes fmt.Errorf("%v", value). It returns
// nil when fn completes normally.
func Catch(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("%v", r)
			}
		}
	}()
	fn()
	return nil
}
