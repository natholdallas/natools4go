// Package flow provides control-flow and error-handling helpers: ternary
// selection, zero-value coalescing, nil-safe error wrapping, and fail-fast
// (panic) checks.
package flow

// If returns a when cond is true and b otherwise. Both branches are evaluated
// by the caller before the call, so prefer IfFn when a branch is expensive.
func If[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}

// IfFn returns a() when cond is true and b() otherwise. Only the selected
// branch is called. A nil selected branch panics, as calling nil does.
func IfFn[T any](cond bool, a, b func() T) T {
	if cond {
		return a()
	}
	return b()
}

// Coalesce returns the first non-zero value in vs, or the zero value of T when
// every element is zero or vs is empty. T must be comparable, so slices and
// maps are not supported.
func Coalesce[T comparable](vs ...T) T {
	var zero T
	for _, v := range vs {
		if v != zero {
			return v
		}
	}
	return zero
}
