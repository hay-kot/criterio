package criterio_test

import (
	"fmt"

	"github.com/hay-kot/criterio"
)

func ExampleRun() {
	err := criterio.Run("email", "",
		criterio.Required[string],
		criterio.StrEmail,
	)
	fmt.Println(err)
	// Output:
	// email: is required
}

func ExampleRunAll() {
	err := criterio.RunAll("code", "ab",
		criterio.StrMin(5),
		criterio.StrNumeric,
	)
	fmt.Println(err)
	// Output:
	// validation failed: code: must be at least 5 characters; code: must contain only digits
}

func ExampleNew() {
	validateEmail := criterio.New("email", criterio.Required[string], criterio.StrEmail)

	fmt.Println(validateEmail("hayden@example.com"))
	fmt.Println(validateEmail("nope"))
	// Output:
	// <nil>
	// email: must be a valid email address
}

func ExampleValidateSlice() {
	emails := []string{"a@example.com", "nope"}

	fmt.Println(criterio.ValidateSlice("emails", emails, criterio.StrEmail))
	// Output:
	// emails[1]: must be a valid email address
}

func ExampleOr() {
	contact := criterio.Or(criterio.StrEmail, criterio.StrNumeric)

	fmt.Println(contact("5551234567"))
	fmt.Println(contact("invalid"))
	// Output:
	// <nil>
	// must contain only digits
}

func ExampleNot() {
	username := criterio.Not(criterio.StrNumeric, "cannot be all numbers")

	fmt.Println(username("user123"))
	fmt.Println(username("123456"))
	// Output:
	// <nil>
	// cannot be all numbers
}

func ExampleBetween() {
	var capacity int64 = 20000

	// Untyped literals infer int, so name the field's type.
	fmt.Println(criterio.Run("capacity", capacity, criterio.Between[int64](1, 10000)))
	// Output:
	// capacity: must be between 1 and 10000
}

func ExampleOneOf() {
	type Status string
	var status Status = "archived"

	fmt.Println(criterio.Run("status", status, criterio.OneOf[Status]("draft", "published")))
	// Output:
	// status: must be one of: draft, published
}

func ExampleSliceEach() {
	type Labels []string
	labels := Labels{"go", "a-label-that-is-much-too-long-to-fit"}

	// Convert a named slice type to the type the validators expect.
	fmt.Println(criterio.Run("labels", []string(labels),
		criterio.SliceLenMax[string](5),
		criterio.SliceEach(criterio.StrMax(30)),
	))
	// Output:
	// labels[1]: must be no more than 30 characters
}

func ExampleOptional() {
	homepage := "ftp://example.com"

	fmt.Println(criterio.Run("homepage", (*string)(nil), criterio.Optional(criterio.StrHTTPURL)))
	fmt.Println(criterio.Run("homepage", &homepage, criterio.Optional(criterio.StrHTTPURL)))
	// Output:
	// <nil>
	// homepage: must be a valid http or https URL
}

func ExampleMapKeys() {
	headers := map[string]string{"X-Trace": "abc", "accept": ""}

	fmt.Println(criterio.RunAll("headers", headers,
		criterio.MapKeys[string, string](criterio.StrLowercase),
		criterio.MapValues[string](criterio.StrNotEmpty),
	))
	// Output:
	// validation failed: headers[X-Trace]: key must be lowercase; headers[accept]: cannot be empty
}
