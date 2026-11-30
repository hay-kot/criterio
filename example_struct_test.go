package criterio_test

import (
	"errors"
	"fmt"

	"github.com/hay-kot/criterio"
)

type Address struct {
	Street string
	Zip    string
}

func (a Address) Validate() error {
	return criterio.ValidateStruct(
		criterio.Run("street", a.Street, criterio.Required[string]),
		criterio.Run("zip", a.Zip, criterio.Required[string], criterio.StrNumeric),
	)
}

type User struct {
	Name      string
	Email     string
	Phone     string
	IsPremium bool
	Address   Address
}

func (u User) Validate() error {
	return criterio.ValidateStruct(
		criterio.Run("name", u.Name, criterio.Required[string], criterio.StrBetween(2, 100)),
		criterio.Run("email", u.Email, criterio.Required[string], criterio.StrEmail),
		criterio.Run("phone", u.Phone, criterio.When(u.IsPremium, criterio.Required[string])),
		criterio.Nest("address", u.Address.Validate()),
	)
}

func ExampleValidateStruct() {
	u := User{
		Name:      "H",
		Email:     "not-an-email",
		IsPremium: true,
		Address:   Address{Zip: "abc"},
	}

	var fieldErrs criterio.FieldErrors
	if errors.As(u.Validate(), &fieldErrs) {
		for _, fe := range fieldErrs {
			fmt.Printf("%s: %v\n", fe.Field, fe.Err)
		}
	}
	// Output:
	// name: must be between 2 and 100 characters
	// email: must be a valid email address
	// phone: is required
	// address.street: is required
	// address.zip: must contain only digits
}
