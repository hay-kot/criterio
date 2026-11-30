package criterio

import (
	"errors"
	"strings"
)

// FieldError represents a validation error for a specific field.
type FieldError struct {
	Field string
	Err   error
}

// Error returns the error message for this field error.
func (e FieldError) Error() string {
	if e.Field == "" {
		return e.Err.Error()
	}
	return e.Field + ": " + e.Err.Error()
}

// Unwrap returns the underlying error for use with errors.Is and errors.As.
func (e FieldError) Unwrap() error {
	return e.Err
}

// FieldErrorsBuilder collects field errors. It does not implement error, so it
// cannot be returned by accident without calling ToError.
type FieldErrorsBuilder []FieldError

// Append returns b with err added under field.
func (b FieldErrorsBuilder) Append(field string, err error) FieldErrorsBuilder {
	return append(b, FieldError{Field: field, Err: err})
}

// ToError returns b as a FieldErrors, or nil when b is empty.
func (b FieldErrorsBuilder) ToError() error {
	if len(b) == 0 {
		return nil
	}
	return FieldErrors(b)
}

// FieldErrors is a list of field errors that implements error.
type FieldErrors []FieldError

// Error joins all field errors into one message.
func (e FieldErrors) Error() string {
	if len(e) == 0 {
		return "validation failed with zero error collected"
	}
	if len(e) == 1 {
		return e[0].Error()
	}

	bldr := &strings.Builder{}
	bldr.WriteString("validation failed: ")
	for i, err := range e {
		if i > 0 {
			bldr.WriteString("; ")
		}
		bldr.WriteString(err.Error())
	}

	return bldr.String()
}

// Unwrap lets errors.Is and errors.As match any field's error.
func (e FieldErrors) Unwrap() []error {
	errs := make([]error, len(e))
	for i, fe := range e {
		errs[i] = fe
	}
	return errs
}

// asFieldErrors stops at a WithMessage error, so a custom message stays one
// error at the parent path and hides the field errors it replaced.
func asFieldErrors(err error) (FieldErrors, bool) {
	for err != nil {
		// A type switch, not errors.As: errors.As would look past a
		// *messageError and find the FieldErrors it is meant to hide.
		switch e := err.(type) { //nolint:errorlint // walks the chain by hand, see above.
		case FieldErrors:
			return e, true
		case *messageError:
			return nil, false
		}
		err = errors.Unwrap(err)
	}
	return nil, false
}

// NewFieldError creates a single FieldError.
func NewFieldError(field string, err error) FieldError {
	return FieldError{Field: field, Err: err}
}

// NewFieldErrors creates a FieldErrors with a single entry.
func NewFieldErrors(field string, err error) FieldErrors {
	return FieldErrors{{Field: field, Err: err}}
}
