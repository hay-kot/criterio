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
