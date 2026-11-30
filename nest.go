package criterio

import "strconv"

// Validatable is implemented by types that validate themselves, usually by
// returning [ValidateStruct] over their fields.
type Validatable interface {
	Validate() error
}

// Struct validates v and reports its errors below field
// ("macros.protein: is required"). A nil pointer panics unless its Validate
// handles a nil receiver; use [StructPtr] for pointer fields.
func Struct[T Validatable](field string, v T) error {
	return Nest(field, v.Validate())
}

// StructPtr is [Struct] for pointers. A nil pointer passes; add Required[*T]
// to reject it. PT lets *T satisfy [Validatable] through value or pointer
// receivers while T is still inferred from the argument.
func StructPtr[T any, PT interface {
	*T
	Validatable
}](field string, v PT) error {
	if v == nil {
		return nil
	}
	return Nest(field, v.Validate())
}

// Structs validates every element and reports failures at their index
// ("items[1].name: is required"). Nil elements of a pointer slice panic unless
// Validate handles a nil receiver, because detecting them generically needs
// reflection. To skip them, use [ValidateSlice] with a [StructPtr] closure.
func Structs[S ~[]E, E Validatable](field string, items S) error {
	var errs FieldErrorsBuilder
	for i, item := range items {
		if err := item.Validate(); err != nil {
			errs = appendPrefixed(errs, field+"["+strconv.Itoa(i)+"]", err)
		}
	}
	return errs.ToError()
}

// StructMap validates every map value and reports failures like
// [ValidateMap]. Nil pointer values behave as in [Structs].
func StructMap[M ~map[K]V, K comparable, V Validatable](field string, m M) error {
	return ValidateMap(field, m, V.Validate)
}
