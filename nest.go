package criterio

import "strconv"

// Validatable is implemented by types that validate themselves.
type Validatable interface {
	Validate() error
}

// Struct validates v and nests its errors under field.
func Struct[T Validatable](field string, v T) error {
	return Nest(field, v.Validate())
}

// StructPtr is [Struct] for pointers. A nil pointer passes.
func StructPtr[T any, PT interface {
	*T
	Validatable
}](field string, v PT) error {
	if v == nil {
		return nil
	}
	return Nest(field, v.Validate())
}

// Structs validates each element and nests its errors under field[i].
// Nil pointer elements panic unless Validate handles a nil receiver.
func Structs[S ~[]E, E Validatable](field string, items S) error {
	var errs FieldErrorsBuilder
	for i, item := range items {
		if err := item.Validate(); err != nil {
			errs = appendPrefixed(errs, field+"["+strconv.Itoa(i)+"]", err)
		}
	}
	return errs.ToError()
}

// StructMap validates each map value and nests its errors under field[key].
func StructMap[M ~map[K]V, K comparable, V Validatable](field string, m M) error {
	return ValidateMap(field, m, V.Validate)
}
