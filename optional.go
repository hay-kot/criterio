package criterio

import "errors"

// ErrInvalid is returned by [Valid].
var ErrInvalid = errors.New("is invalid")

// Optional returns a validator for a pointer that passes nil and runs
// validators on the pointed-to value until the first failure.
// Panics if validators is empty.
func Optional[T any](validators ...Validator[T]) Validator[*T] {
	if len(validators) == 0 {
		panic("Optional: at least one validator is required")
	}
	return func(val *T) error {
		if val == nil {
			return nil
		}
		return firstError(*val, validators)
	}
}

// OmitZero returns a validator that passes the zero value and runs validators
// on any other value until the first failure, like go-playground/validator's
// omitempty. As with [Required], an interface T panics on an uncomparable
// dynamic value. Panics if validators is empty.
func OmitZero[T comparable](validators ...Validator[T]) Validator[T] {
	if len(validators) == 0 {
		panic("OmitZero: at least one validator is required")
	}
	return func(val T) error {
		var zero T
		if val == zero {
			return nil
		}
		return firstError(val, validators)
	}
}

// WithMessage returns a validator that replaces the error message of v with
// msg. The original error stays reachable through errors.Is and errors.As.
func WithMessage[T any](v Validator[T], msg string) Validator[T] {
	return func(val T) error {
		if err := v(val); err != nil {
			return &messageError{msg: msg, err: err}
		}
		return nil
	}
}

type messageError struct {
	msg string
	err error
}

func (e *messageError) Error() string { return e.msg }
func (e *messageError) Unwrap() error { return e.err }

// Valid returns [ErrInvalid] when val.IsValid() reports false, as with
// go-enum types.
func Valid[T interface{ IsValid() bool }](val T) error {
	if !val.IsValid() {
		return ErrInvalid
	}
	return nil
}

func firstError[T any](val T, validators []Validator[T]) error {
	for _, v := range validators {
		if err := v(val); err != nil {
			return err
		}
	}
	return nil
}
