// Package criterio is a composable, reflection-free validation library.
//
// A [Validator] is a plain function that returns nil on success or an error
// describing the failure. Validators compose with [Run], [RunAll], [When],
// [Or] and [Not], and field results combine into [FieldErrors] with
// [ValidateStruct], [Nest] and [ValidateSlice]. Field paths use dot notation
// for nested structs ("address.street") and bracket notation for slice
// elements ("items[0].name").
package criterio
