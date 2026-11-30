package criterio

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Errors returned by the utility validators. Match them with errors.Is.
var ErrRequired = errors.New("is required")

// Validator validates a value and returns an error if validation fails.
type Validator[T any] func(val T) error

// Run executes validators against the value, stopping on the first failure.
// Returns nil if all validators pass, or a FieldErrors with the first failing
// validator's error. When that error is itself a FieldErrors, such as the
// indexed errors from [SliceEach], each of its entries is reported under field
// ("tags[1]: is required"), so the result can hold more than one entry.
func Run[T any](field string, val T, validators ...Validator[T]) error {
	for _, v := range validators {
		if err := v(val); err != nil {
			return appendField(nil, field, err).ToError()
		}
	}
	return nil
}

// RunAll executes all validators against the value, collecting all failures.
// Returns nil if all validators pass, or a FieldErrors containing all failures.
func RunAll[T any](field string, val T, validators ...Validator[T]) error {
	var errs FieldErrorsBuilder
	for _, v := range validators {
		if err := v(val); err != nil {
			if errs == nil {
				errs = make(FieldErrorsBuilder, 0, min(len(validators), 8))
			}
			errs = appendField(errs, field, err)
		}
	}
	return errs.ToError()
}

// appendField adds a validator's error under field. Only a bare FieldErrors
// is flattened. A wrapped one (fmt.Errorf("ctx: %w", fieldErrs)) stays a
// single entry, so its context text is kept.
func appendField(errs FieldErrorsBuilder, field string, err error) FieldErrorsBuilder {
	if fieldErrs, ok := err.(FieldErrors); ok { //nolint:errorlint // only a bare FieldErrors is flattened, see above.
		return appendPrefixedFieldErrors(errs, field, fieldErrs, err)
	}
	return errs.Append(field, err)
}

// New creates a reusable validator function for a specific field.
// Stops on the first validation failure.
func New[T any](field string, validators ...Validator[T]) func(val T) error {
	return func(val T) error {
		return Run(field, val, validators...)
	}
}

// NewAll creates a reusable validator function for a specific field.
// Collects all validation failures.
func NewAll[T any](field string, validators ...Validator[T]) func(val T) error {
	return func(val T) error {
		return RunAll(field, val, validators...)
	}
}

// Required validates that a value is non-zero.
func Required[T comparable](val T) error {
	var zero T
	if val == zero {
		return ErrRequired
	}
	return nil
}

// ValidateStruct combines multiple field validation results into a single error.
// Pass the results of Run/RunAll calls for each field.
//
// Non-FieldErrors errors (e.g., from external libraries) are included with an
// empty field name. For proper field context, wrap external errors with Nest
// or use Run/RunAll.
//
// A FieldErrors inside a wrapped error (fmt.Errorf("ctx: %w", fieldErrs)) is
// unwrapped and its entries are kept, but the wrapping text ("ctx: ") is
// dropped.
func ValidateStruct(validations ...error) error {
	var errs FieldErrorsBuilder
	for _, err := range validations {
		if err == nil {
			continue
		}
		if errs == nil {
			errs = make(FieldErrorsBuilder, 0, min(len(validations), 8))
		}
		if fieldErrs, ok := asFieldErrors(err); ok && len(fieldErrs) > 0 {
			errs = append(errs, fieldErrs...)
		} else {
			errs = errs.Append("", err)
		}
	}
	return errs.ToError()
}

// Nest prefixes all field errors with a parent field name using dot notation.
// Useful for nested struct validation to create paths like "address.street".
//
// Non-FieldErrors errors are wrapped with the field name as context. As with
// [ValidateStruct], the text around a wrapped FieldErrors is dropped.
func Nest(field string, err error) error {
	if err == nil {
		return nil
	}
	fieldErrs, ok := asFieldErrors(err)
	if !ok || len(fieldErrs) == 0 {
		return NewFieldErrors(field, err)
	}
	nested := make(FieldErrors, len(fieldErrs))
	for i, fe := range fieldErrs {
		nested[i] = FieldError{Field: joinPath(field, fe.Field), Err: fe.Err}
	}
	return nested
}

// When returns a validator that only runs if the condition is true.
// If the condition is false, validation passes without running validators.
// Panics if no validators are provided.
func When[T any](condition bool, validators ...Validator[T]) Validator[T] {
	if len(validators) == 0 {
		panic("When: at least one validator is required")
	}
	return func(val T) error {
		if !condition {
			return nil
		}
		return firstError(val, validators)
	}
}

// SkipIf returns a validator that skips validation if the condition is true.
// If the condition is true, validation passes without running validators.
// Panics if no validators are provided.
func SkipIf[T any](condition bool, validators ...Validator[T]) Validator[T] {
	return When(!condition, validators...)
}

// Or returns a validator that passes if any of the validators pass.
// Returns the last error if all validators fail.
// Panics if no validators are provided.
func Or[T any](validators ...Validator[T]) Validator[T] {
	if len(validators) == 0 {
		panic("Or: at least one validator is required")
	}
	return func(val T) error {
		var lastErr error
		for _, v := range validators {
			if err := v(val); err == nil {
				return nil
			} else {
				lastErr = err
			}
		}
		return lastErr
	}
}

// Not returns a validator that inverts the result of another validator.
// Passes if the wrapped validator fails, fails if the wrapped validator passes.
func Not[T any](v Validator[T], msg string) Validator[T] {
	return func(val T) error {
		if err := v(val); err == nil {
			return errors.New(msg)
		}
		return nil
	}
}

// ValidateSlice validates each element in a slice using the provided function.
// Errors are prefixed with bracket notation (e.g., "items[0].name: is required").
func ValidateSlice[T any](field string, items []T, validate func(T) error) error {
	var errs FieldErrorsBuilder
	for i, item := range items {
		if err := validate(item); err != nil {
			errs = appendPrefixed(errs, field+"["+strconv.Itoa(i)+"]", err)
		}
	}
	return errs.ToError()
}

// ValidateMap validates each value in a map using the provided function.
// Errors are prefixed with the key in bracket notation (e.g.,
// "meals[dinner].name: is required"). Keys are formatted with fmt.Sprint, and
// errors are ordered by that formatted key, so the result does not depend on
// map iteration order. The sort is lexicographic, so key 10 sorts before key 2,
// and keys that format to the same text have no fixed order between them.
// Keys are not escaped, so a key that contains ".", "[" or "]" gives a path
// that reads as deeper nesting.
func ValidateMap[M ~map[K]V, K comparable, V any](field string, m M, validate func(V) error) error {
	var errs FieldErrorsBuilder
	for _, f := range mapFailures(m, func(_ K, v V) error { return validate(v) }) {
		errs = appendPrefixed(errs, field+"["+f.key+"]", f.err)
	}
	return errs.ToError()
}

type keyFailure struct {
	key string
	err error
}

// mapFailures runs check on every entry and returns the failures sorted by
// formatted key. It allocates only when an entry fails.
func mapFailures[M ~map[K]V, K comparable, V any](m M, check func(K, V) error) []keyFailure {
	var failures []keyFailure
	for k, v := range m {
		if err := check(k, v); err != nil {
			failures = append(failures, keyFailure{key: fmt.Sprint(k), err: err})
		}
	}
	slices.SortFunc(failures, func(a, b keyFailure) int { return strings.Compare(a.key, b.key) })
	return failures
}

// appendPrefixed adds err to errs under prefix. A FieldErrors is flattened so
// each entry keeps its own path below prefix.
func appendPrefixed(errs FieldErrorsBuilder, prefix string, err error) FieldErrorsBuilder {
	fieldErrs, ok := asFieldErrors(err)
	if !ok {
		return errs.Append(prefix, err)
	}
	return appendPrefixedFieldErrors(errs, prefix, fieldErrs, err)
}

// appendPrefixedFieldErrors adds each entry of fieldErrs below prefix. An
// empty FieldErrors is still a failure (a non-nil error), so it is kept as
// err rather than dropped.
func appendPrefixedFieldErrors(errs FieldErrorsBuilder, prefix string, fieldErrs FieldErrors, err error) FieldErrorsBuilder {
	if len(fieldErrs) == 0 {
		return errs.Append(prefix, err)
	}
	for _, fe := range fieldErrs {
		errs = errs.Append(joinPath(prefix, fe.Field), fe.Err)
	}
	return errs
}

// joinPath joins a parent path and a child path with a dot, or directly when
// the child is an index such as "[1]".
func joinPath(parent, child string) string {
	switch {
	case child == "":
		return parent
	case parent == "":
		return child
	case child[0] == '[':
		return parent + child
	default:
		return parent + "." + child
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
