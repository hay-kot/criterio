package criterio

import (
	"errors"
	"fmt"
	"strconv"
)

// Errors returned by the slice validators. Match them with errors.Is.
var (
	ErrSliceEmpty  = errors.New("must not be empty")
	ErrSliceUnique = errors.New("must contain unique elements")
)

// SliceLenMin returns a validator that checks if a slice has at least min elements.
func SliceLenMin[T any](min int) Validator[[]T] {
	return func(val []T) error {
		if len(val) < min {
			return fmt.Errorf("must have at least %d %s", min, plural(min, "element", "elements"))
		}
		return nil
	}
}

// SliceLenMax returns a validator that checks if a slice has at most max elements.
func SliceLenMax[T any](max int) Validator[[]T] {
	return func(val []T) error {
		if len(val) > max {
			return fmt.Errorf("must have at most %d %s", max, plural(max, "element", "elements"))
		}
		return nil
	}
}

// SliceLenBetween returns a validator that checks if a slice length is between low and high (inclusive).
func SliceLenBetween[T any](low, high int) Validator[[]T] {
	return func(val []T) error {
		length := len(val)
		if length < low || length > high {
			return fmt.Errorf("must have between %d and %d elements", low, high)
		}
		return nil
	}
}

// SliceNotEmpty returns a validator that checks if a slice has at least one element.
func SliceNotEmpty[T any]() Validator[[]T] {
	return func(val []T) error {
		if len(val) == 0 {
			return ErrSliceEmpty
		}
		return nil
	}
}

// SliceUnique returns a validator that checks if all elements in a slice are unique.
func SliceUnique[T comparable]() Validator[[]T] {
	return func(val []T) error {
		seen := make(map[T]struct{}, len(val))
		for _, v := range val {
			if _, exists := seen[v]; exists {
				return ErrSliceUnique
			}
			seen[v] = struct{}{}
		}
		return nil
	}
}

// SliceEach returns a validator that applies a validator to each element in a
// slice. It checks every element and returns a FieldErrors with one indexed
// entry per failure, so Run("tags", tags, SliceEach(v)) reports
// "tags[1]: is required".
func SliceEach[T any](validator Validator[T]) Validator[[]T] {
	return func(val []T) error {
		var errs FieldErrorsBuilder
		for i, v := range val {
			if err := validator(v); err != nil {
				errs = appendPrefixed(errs, "["+strconv.Itoa(i)+"]", err)
			}
		}
		return errs.ToError()
	}
}
