package criterio

import (
	"errors"
	"fmt"
)

// Errors returned by the map validators. Match them with errors.Is.
var ErrMapEmpty = errors.New("must not be empty")

// MapLenMin returns a validator that checks if a map has at least min entries.
func MapLenMin[K comparable, V any](min int) Validator[map[K]V] {
	return func(val map[K]V) error {
		if len(val) < min {
			return fmt.Errorf("must have at least %d %s", min, plural(min, "entry", "entries"))
		}
		return nil
	}
}

// MapLenMax returns a validator that checks if a map has at most max entries.
func MapLenMax[K comparable, V any](max int) Validator[map[K]V] {
	return func(val map[K]V) error {
		if len(val) > max {
			return fmt.Errorf("must have at most %d %s", max, plural(max, "entry", "entries"))
		}
		return nil
	}
}

// MapLenBetween returns a validator that checks if a map length is between low and high (inclusive).
func MapLenBetween[K comparable, V any](low, high int) Validator[map[K]V] {
	return func(val map[K]V) error {
		length := len(val)
		if length < low || length > high {
			return fmt.Errorf("must have between %d and %d entries", low, high)
		}
		return nil
	}
}

// MapNotEmpty returns a validator that checks if a map has at least one entry.
func MapNotEmpty[K comparable, V any]() Validator[map[K]V] {
	return func(val map[K]V) error {
		if len(val) == 0 {
			return ErrMapEmpty
		}
		return nil
	}
}

// MapKeys returns a validator that applies a validator to each key in a map.
// It checks every key and returns a FieldErrors with one entry per failure,
// keyed and ordered like [ValidateMap]. The message starts with "key" so it
// reads apart from a value failure at the same path
// ("labels[Bad]: key must be lowercase").
func MapKeys[K comparable, V any](validator Validator[K]) Validator[map[K]V] {
	return func(val map[K]V) error {
		return keyedErrors(mapFailures(val, func(k K, _ V) error {
			if err := validator(k); err != nil {
				return &keyError{err: err}
			}
			return nil
		}))
	}
}

// keyError marks a MapKeys failure. It is its own type, not fmt.Errorf, so
// errors.Is still reaches err and the "key " prefix survives path flattening.
type keyError struct{ err error }

func (e *keyError) Error() string { return "key " + e.err.Error() }
func (e *keyError) Unwrap() error { return e.err }

// MapValues returns a validator that applies a validator to each value in a
// map. It checks every value and returns a FieldErrors with one entry per
// failure, keyed and ordered like [ValidateMap] ("scales[2]: must be positive").
func MapValues[K comparable, V any](validator Validator[V]) Validator[map[K]V] {
	return func(val map[K]V) error {
		return keyedErrors(mapFailures(val, func(_ K, v V) error { return validator(v) }))
	}
}

func keyedErrors(failures []keyFailure) error {
	var errs FieldErrorsBuilder
	for _, f := range failures {
		errs = appendPrefixed(errs, "["+f.key+"]", f.err)
	}
	return errs.ToError()
}
