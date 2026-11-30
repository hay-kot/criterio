package criterio

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// OneOf returns a validator that checks if a value is one of the allowed values.
// Works with any comparable type. Automatically uses slice iteration for small sets
// (≤10) and map lookup for larger sets for optimal performance.
// The error lists the allowed values ("must be one of: a, b") when there are
// at most 10 of them, and says "must be one of the allowed values" otherwise.
// Values are printed with fmt.Sprint, so wrap the validator with
// [WithMessage] when they are secret or pointers.
// Panics if no allowed values are provided.
func OneOf[T comparable](allowed ...T) Validator[T] {
	if len(allowed) == 0 {
		panic("OneOf: at least one allowed value is required")
	}
	errNotAllowed := errNotOneOf(allowed)
	// Use slice iteration for small sets (faster due to cache locality)
	if len(allowed) <= 10 {
		return func(val T) error {
			if slices.Contains(allowed, val) {
				return nil
			}
			return errNotAllowed
		}
	}

	// Use map lookup for larger sets (O(1) lookup)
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

// maxListedOneOf is the largest set that OneOf and StrOneOf name in full.
// Larger sets would put a very long list into every error.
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

// Equal returns a validator that checks if a value equals want.
// The error message includes want, so wrap it with [WithMessage] when want is
// secret (for example a password confirmation) or a pointer, whose address
// would be printed.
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
