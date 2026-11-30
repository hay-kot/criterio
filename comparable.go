package criterio

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// OneOf returns a validator that checks if a value is one of allowed. The
// error lists the allowed values when there are at most 10, printed with
// fmt.Sprint, so use [WithMessage] for secrets or pointers.
// Panics if allowed is empty.
func OneOf[T comparable](allowed ...T) Validator[T] {
	if len(allowed) == 0 {
		panic("OneOf: at least one allowed value is required")
	}
	errNotAllowed := errNotOneOf(allowed)
	if len(allowed) <= 10 {
		return func(val T) error {
			if slices.Contains(allowed, val) {
				return nil
			}
			return errNotAllowed
		}
	}

	allowedSet := make(map[T]struct{}, len(allowed))
	for _, a := range allowed {
		allowedSet[a] = struct{}{}
	}
	return func(val T) error {
		if _, ok := allowedSet[val]; !ok {
			return errNotAllowed
		}
		return nil
	}
}

// maxListedOneOf caps the list in OneOf errors; a longer list would bloat
// every error.
const maxListedOneOf = 10

func errNotOneOf[T any](allowed []T) error {
	if len(allowed) > maxListedOneOf {
		return errors.New("must be one of the allowed values")
	}
	names := make([]string, len(allowed))
	for i, a := range allowed {
		names[i] = fmt.Sprint(a)
	}
	return errors.New("must be one of: " + strings.Join(names, ", "))
}

// Equal returns a validator that checks if a value equals want. The error
// includes want, so use [WithMessage] when want is secret or a pointer.
func Equal[T comparable](want T) Validator[T] {
	format := "must be %v"
	if _, ok := any(want).(string); ok {
		format = "must be %q"
	}
	errNotEqual := fmt.Errorf(format, want)
	return func(val T) error {
		if val != want {
			return errNotEqual
		}
		return nil
	}
}
