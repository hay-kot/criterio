// Package criterio is a composable, reflection-free validation library.
//
// A [Validator] is a plain function. Field results combine into [FieldErrors]
// with paths such as "items[0].name".
//
// A type validates itself with a Validate method built from [ValidateStruct],
// [Run] per field, and [Struct], [Structs], [StructPtr] or [StructMap] for
// nested types that have their own Validate method:
//
//	func (e Event) Validate() error {
//		return criterio.ValidateStruct(
//			criterio.Run("title", e.Title, criterio.Required[string], criterio.StrMax(120)),
//			criterio.Run("capacity", e.Capacity, criterio.Between[int64](1, 10000)),
//			criterio.Run("labels", []string(e.Labels), criterio.SliceEach(criterio.StrMax(30))),
//			criterio.Run("homepage", e.Homepage, criterio.Optional(criterio.StrHTTPURL)),
//			criterio.Structs("sessions", e.Sessions),
//		)
//	}
//
// [ValidateStruct] reports every failing field. [Run] stops at the first
// failing validator for its field; [RunAll] reports them all. Read failures
// with errors.As into [FieldErrors], or match them with errors.Is against
// the exported Err values such as [ErrRequired].
//
// Every validator passed to [Run] must be a Validator[T] for the exact type
// of the value, and Go infers T from the validator's own arguments:
//   - Untyped number literals infer int. Write Min[int64](1) or
//     GreaterThan[float64](0) for other numeric types.
//   - Constructors without arguments need T, as in SliceNotEmpty[Session]().
//   - Named types such as "type Labels []string" do not match validators for
//     the underlying type. Convert the value ([]string(e.Labels)) or
//     instantiate with the named type (OneOf[Status]("draft")).
package criterio
