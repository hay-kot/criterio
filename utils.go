package criterio

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ErrRequired is returned by [Required].
var ErrRequired = errors.New("is required")

// Validator validates a value and returns an error if validation fails.
type Validator[T any] func(val T) error

// Run runs validators in order and returns the first failure as a FieldErrors
// under field. A FieldErrors failure, such as from [SliceEach], is flattened
// below field ("tags[1]: is required").
func Run[T any](field string, val T, validators ...Validator[T]) error {
	for _, v := range validators {
		if err := v(val); err != nil {
			return appendField(nil, field, err).ToError()
		}
	}
	return nil
}

// RunAll is like [Run] but collects every failure.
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

// appendField flattens only a bare FieldErrors. A wrapped one
// (fmt.Errorf("ctx: %w", fieldErrs)) stays a single entry to keep its context.
func appendField(errs FieldErrorsBuilder, field string, err error) FieldErrorsBuilder {
	if fieldErrs, ok := err.(FieldErrors); ok { //nolint:errorlint // only a bare FieldErrors is flattened, see above.
		return appendPrefixedFieldErrors(errs, field, fieldErrs, err)
	}
	return errs.Append(field, err)
}

// New returns a reusable [Run] for field.
func New[T any](field string, validators ...Validator[T]) func(val T) error {
	return func(val T) error {
		return Run(field, val, validators...)
	}
}

// NewAll returns a reusable [RunAll] for field.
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

// ValidateStruct merges field results, usually from [Run] and [RunAll], into
// one FieldErrors. Other errors get an empty field name; wrap them with [Nest]
// to name them. A wrapped FieldErrors is flattened and its wrapping text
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

// Nest prefixes the field errors in err with field ("address.street"). Any
// other error is reported at field. As with [ValidateStruct], the text around
// a wrapped FieldErrors is dropped.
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

// When returns a validator that runs validators only when condition is true.
// Panics if validators is empty.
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

// SkipIf is the inverse of [When].
func SkipIf[T any](condition bool, validators ...Validator[T]) Validator[T] {
	return When(!condition, validators...)
}

// Or returns a validator that passes if any validator passes, and otherwise
// returns the last error. Panics if validators is empty.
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

// Not returns a validator that fails with msg when v passes.
func Not[T any](v Validator[T], msg string) Validator[T] {
	return func(val T) error {
		if err := v(val); err == nil {
			return errors.New(msg)
		}
		return nil
	}
}

// ValidateSlice runs validate on each element and reports failures at their
// index ("items[0].name: is required").
func ValidateSlice[T any](field string, items []T, validate func(T) error) error {
	var errs FieldErrorsBuilder
	for i, item := range items {
		if err := validate(item); err != nil {
			errs = appendPrefixed(errs, field+"["+strconv.Itoa(i)+"]", err)
		}
	}
	return errs.ToError()
}

// ValidateMap runs validate on each value and reports failures at their key
// ("meals[dinner].name: is required"). Keys print with fmt.Sprint, and errors
// sort lexicographically by that text (10 before 2) so map order does not
// matter. Keys are not escaped, so ".", "[" or "]" in a key reads as nesting.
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

func appendPrefixed(errs FieldErrorsBuilder, prefix string, err error) FieldErrorsBuilder {
	fieldErrs, ok := asFieldErrors(err)
	if !ok {
		return errs.Append(prefix, err)
	}
	return appendPrefixedFieldErrors(errs, prefix, fieldErrs, err)
}

// An empty FieldErrors is still a non-nil error, so it is kept, not dropped.
func appendPrefixedFieldErrors(errs FieldErrorsBuilder, prefix string, fieldErrs FieldErrors, err error) FieldErrorsBuilder {
	if len(fieldErrs) == 0 {
		return errs.Append(prefix, err)
	}
	for _, fe := range fieldErrs {
		errs = errs.Append(joinPath(prefix, fe.Field), fe.Err)
	}
	return errs
}

// joinPath omits the dot before an index child such as "[1]".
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
