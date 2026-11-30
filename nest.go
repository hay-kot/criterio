package criterio

import "strconv"

// Validatable is implemented by types that validate themselves, usually by
// returning [ValidateStruct] over their fields.
type Validatable interface {
	Validate() error
}

// Struct validates a nested value and reports its errors below field
// ("macros.protein: is required"). An error that is not a FieldErrors is
// reported at field itself. Struct calls v.Validate() unconditionally, so a
// nil pointer panics unless its Validate handles a nil receiver; use
// [StructPtr] for pointer fields.
func Struct[T Validatable](field string, v T) error {
	return Nest(field, v.Validate())
}

// StructPtr validates a nested pointer value and reports its errors below
// field. A nil pointer passes; to reject nil, also run
// Run(field, v, Required[*T]).
//
// The PT type parameter lets the method set of *T satisfy [Validatable], so
// StructPtr works for both value and pointer receivers, and T is inferred
// from the argument: StructPtr("presets", s.Presets).
func StructPtr[T any, PT interface {
	*T
	Validatable
}](field string, v PT) error {
	if v == nil {
		return nil
	}
	return Nest(field, v.Validate())
}

// Structs validates every element of a slice and reports each failure at its
// index ("items[1].name: is required"). It accepts named slice types.
//
// Every element's Validate is called, including nil elements of a pointer
// slice, which panic unless Validate handles a nil receiver. Telling a nil
// element apart generically needs reflection, which criterio avoids. When
// nil elements can occur (for example JSON "[null]" into []*T), use
// ValidateSlice(field, items, func(p *T) error { return StructPtr("", p) })
// to skip them, or reject them first with SliceEach(Required[*T]).
func Structs[S ~[]E, E Validatable](field string, items S) error {
	var errs FieldErrorsBuilder
	for i, item := range items {
		if err := item.Validate(); err != nil {
			errs = appendPrefixed(errs, field+"["+strconv.Itoa(i)+"]", err)
		}
	}
	return errs.ToError()
}

// StructMap validates every value of a map and reports each failure at its
// key ("mealTypes[dinner].name: is required"), ordered like [ValidateMap].
// As with [Structs], a nil pointer value has its Validate called; use
// ValidateMap with a [StructPtr] closure when nil values can occur.
func StructMap[M ~map[K]V, K comparable, V Validatable](field string, m M) error {
	return ValidateMap(field, m, V.Validate)
}
