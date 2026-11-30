package criterio

import (
	"cmp"
	"errors"
	"fmt"
)

// Errors returned by the ordered validators.
var (
	ErrPositive = errors.New("must be positive")
	ErrNegative = errors.New("must be negative")
	ErrNonZero  = errors.New("must not be zero")
)

// Integer is a constraint for all integer types.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// SignedNumber is a constraint for signed integer and float types.
type SignedNumber interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64
}

// Min returns a validator that checks if a value is at least min.
func Min[T cmp.Ordered](min T) Validator[T] {
	return func(val T) error {
		if val < min {
			return fmt.Errorf("must be at least %v", min)
		}
		return nil
	}
}

// Max returns a validator that checks if a value is at most max.
func Max[T cmp.Ordered](max T) Validator[T] {
	return func(val T) error {
		if val > max {
			return fmt.Errorf("must be at most %v", max)
		}
		return nil
	}
}

// Between returns a validator that checks if a value is between low and high (inclusive).
func Between[T cmp.Ordered](low, high T) Validator[T] {
	return func(val T) error {
		if val < low || val > high {
			return fmt.Errorf("must be between %v and %v", low, high)
		}
		return nil
	}
}

// GreaterThan returns a validator that checks if a value is strictly greater than n.
func GreaterThan[T cmp.Ordered](n T) Validator[T] {
	return func(val T) error {
		if !(val > n) { //nolint:staticcheck // QF1001: val <= n would let NaN pass.
			return fmt.Errorf("must be greater than %v", n)
		}
		return nil
	}
}

// LessThan returns a validator that checks if a value is strictly less than n.
func LessThan[T cmp.Ordered](n T) Validator[T] {
	return func(val T) error {
		if !(val < n) { //nolint:staticcheck // QF1001: val >= n would let NaN pass.
			return fmt.Errorf("must be less than %v", n)
		}
		return nil
	}
}

// Positive returns a validator that checks if a value is greater than zero.
func Positive[T SignedNumber]() Validator[T] {
	return func(val T) error {
		if val <= 0 {
			return ErrPositive
		}
		return nil
	}
}

// Negative returns a validator that checks if a value is less than zero.
func Negative[T SignedNumber]() Validator[T] {
	return func(val T) error {
		if val >= 0 {
			return ErrNegative
		}
		return nil
	}
}

// NonZero returns a validator that checks if a value is not zero.
func NonZero[T SignedNumber]() Validator[T] {
	return func(val T) error {
		if val == 0 {
			return ErrNonZero
		}
		return nil
	}
}

// MultipleOf returns a validator that checks if a value is divisible by n.
// Panics if n is zero.
func MultipleOf[T Integer](n T) Validator[T] {
	if n == 0 {
		panic("MultipleOf: divisor cannot be zero")
	}
	return func(val T) error {
		if val%n != 0 {
			return fmt.Errorf("must be a multiple of %v", n)
		}
		return nil
	}
}
