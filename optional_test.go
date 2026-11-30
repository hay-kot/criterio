package criterio

import (
	"errors"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestOptional(t *testing.T) {
	v := Optional(StrMin(3), StrAlpha)
	tests := []struct {
		name    string
		val     *string
		wantErr error
		wantMsg string
	}{
		{name: "nil passes", val: nil},
		{name: "valid value passes", val: ptr("abcd")},
		{name: "first failure wins", val: ptr("1"), wantMsg: "must be at least 3 characters"},
		{name: "second validator runs", val: ptr("abc1"), wantErr: ErrStrAlpha},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v(tt.val)
			switch {
			case tt.wantErr != nil:
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("got %v, want %v", err, tt.wantErr)
				}
			case tt.wantMsg != "":
				if err == nil || err.Error() != tt.wantMsg {
					t.Errorf("got %v, want %q", err, tt.wantMsg)
				}
			case err != nil:
				t.Errorf("expected nil, got %v", err)
			}
		})
	}

	t.Run("pairs with Required for non-nil", func(t *testing.T) {
		err := Run("nick", (*string)(nil), Required[*string], Optional(StrMin(3)))
		if err == nil || err.Error() != "nick: is required" {
			t.Errorf("got %v", err)
		}
	})

	t.Run("panics without validators", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("expected panic")
			}
		}()
		Optional[string]()
	})
}

func TestOmitZero(t *testing.T) {
	v := OmitZero(StrEmail)
	if err := v(""); err != nil {
		t.Errorf("zero value: expected nil, got %v", err)
	}
	if err := v("a@example.com"); err != nil {
		t.Errorf("valid value: expected nil, got %v", err)
	}
	if err := v("nope"); !errors.Is(err, ErrStrEmail) {
		t.Errorf("invalid value: got %v, want %v", err, ErrStrEmail)
	}

	n := OmitZero(Min(5), Max(10))
	if err := n(0); err != nil {
		t.Errorf("zero int: expected nil, got %v", err)
	}
	if err := n(11); err == nil || err.Error() != "must be at most 10" {
		t.Errorf("got %v", err)
	}

	t.Run("panics without validators", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("expected panic")
			}
		}()
		OmitZero[string]()
	})
}

func TestWithMessage(t *testing.T) {
	v := WithMessage(StrMatches(HexColorRegex), "must be an age range such as 19-30")
	if err := v("#fff"); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
	err := v("nope")
	if err == nil || err.Error() != "must be an age range such as 19-30" {
		t.Fatalf("got %v", err)
	}
	if !errors.Is(err, ErrStrPattern) {
		t.Errorf("errors.Is should reach the wrapped error, got %v", err)
	}

	t.Run("hides the value Equal would print", func(t *testing.T) {
		err := Run("passwordConfirm", "a", WithMessage(Equal("s3cret"), "must match password"))
		if err == nil || err.Error() != "passwordConfirm: must match password" {
			t.Errorf("got %v", err)
		}
	})
}

type testEnum string

func (e testEnum) IsValid() bool { return e == "a" || e == "b" }

func TestValid(t *testing.T) {
	if err := Valid(testEnum("a")); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
	if err := Valid(testEnum("z")); !errors.Is(err, ErrInvalid) {
		t.Errorf("got %v, want %v", err, ErrInvalid)
	}
	if err := Run("group", ptr(testEnum("z")), Optional(Valid[testEnum])); err == nil || err.Error() != "group: is invalid" {
		t.Errorf("got %v", err)
	}
}

func TestWithMessageOverFieldErrors(t *testing.T) {
	type item struct{ Name string }
	validateItem := WithMessage(func(i item) error {
		return Run("name", i.Name, Required[string])
	}, "bad item")

	err := ValidateSlice("items", []item{{}}, validateItem)
	if err == nil || err.Error() != "items[0]: bad item" {
		t.Errorf("ValidateSlice: got %v", err)
	}
	err = Nest("item", validateItem(item{}))
	if err == nil || err.Error() != "item: bad item" {
		t.Errorf("Nest: got %v", err)
	}
	err = ValidateStruct(validateItem(item{}))
	if err == nil || err.Error() != "bad item" {
		t.Errorf("ValidateStruct: got %v", err)
	}
	if !errors.Is(err, ErrRequired) {
		t.Error("errors.Is should still reach the replaced error")
	}
}
