package criterio

import (
	"errors"
	"testing"
)

type macro struct{ Grams int }

func (m macro) Validate() error {
	return Run("grams", m.Grams, Min(0))
}

type preset struct{ Scale float64 }

func (p *preset) Validate() error {
	return Run("scale", p.Scale, GreaterThan(0.0))
}

type presets []macro

type named struct{ Name string }

func (n named) Validate() error { return Run("name", n.Name, Required[string]) }

func TestStruct(t *testing.T) {
	if err := Struct("protein", macro{Grams: 1}); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
	err := Struct("protein", macro{Grams: -1})
	if err == nil || err.Error() != "protein.grams: must be at least 0" {
		t.Errorf("got %v", err)
	}
	if err := Struct("preset", &preset{Scale: 1}); err != nil {
		t.Errorf("pointer receiver: expected nil, got %v", err)
	}
}

func TestStructPtr(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "nil pointer receiver passes", err: StructPtr("preset", (*preset)(nil))},
		{name: "nil value receiver passes", err: StructPtr("macro", (*macro)(nil))},
		{name: "valid", err: StructPtr("preset", &preset{Scale: 2})},
		{name: "pointer receiver", err: StructPtr("preset", &preset{}), want: "preset.scale: must be greater than 0"},
		{name: "value receiver", err: StructPtr("macro", &macro{Grams: -1}), want: "macro.grams: must be at least 0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			switch {
			case tt.want == "" && tt.err != nil:
				t.Errorf("expected nil, got %v", tt.err)
			case tt.want != "" && (tt.err == nil || tt.err.Error() != tt.want):
				t.Errorf("got %v, want %q", tt.err, tt.want)
			}
		})
	}

	t.Run("pairs with Required for non-nil", func(t *testing.T) {
		var p *preset
		err := ValidateStruct(Run("preset", p, Required[*preset]), StructPtr("preset", p))
		if err == nil || err.Error() != "preset: is required" {
			t.Errorf("got %v", err)
		}
	})
}

func TestStructs(t *testing.T) {
	if err := Structs("items", []macro(nil)); err != nil {
		t.Errorf("nil slice: expected nil, got %v", err)
	}
	err := Structs("items", presets{{Grams: 1}, {Grams: -1}, {Grams: -2}})
	want := "validation failed: items[1].grams: must be at least 0; items[2].grams: must be at least 0"
	if err == nil || err.Error() != want {
		t.Errorf("named slice: got %v, want %q", err, want)
	}
	err = Structs("presets", []*preset{{Scale: 1}, {}})
	if err == nil || err.Error() != "presets[1].scale: must be greater than 0" {
		t.Errorf("pointer elements: got %v", err)
	}
	if !errors.Is(Structs("xs", []named{{}}), ErrRequired) {
		t.Error("errors.Is should reach the element error")
	}
}

func TestStructMap(t *testing.T) {
	type meals map[string]macro
	if err := StructMap("meals", meals{"a": {Grams: 1}}); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
	err := StructMap("meals", meals{"lunch": {Grams: -1}, "dinner": {Grams: -1}, "snack": {Grams: 1}})
	want := "validation failed: meals[dinner].grams: must be at least 0; meals[lunch].grams: must be at least 0"
	if err == nil || err.Error() != want {
		t.Errorf("got %v, want %q", err, want)
	}
	err = StructMap("presets", map[int]*preset{1: {}})
	if err == nil || err.Error() != "presets[1].scale: must be greater than 0" {
		t.Errorf("pointer values: got %v", err)
	}
}

type emptyErrs struct{}

func (emptyErrs) Validate() error { return FieldErrors{} }

func TestEmptyFieldErrorsStayFailures(t *testing.T) {
	want := "x: validation failed with zero error collected"
	if err := ValidateStruct(Struct("x", emptyErrs{})); err == nil || err.Error() != want {
		t.Errorf("Struct: got %v, want %q", err, want)
	}
	if err := ValidateStruct(FieldErrors{}); err == nil {
		t.Error("ValidateStruct should keep an empty FieldErrors as a failure")
	}
}

func TestStructsNilElementsWithStructPtr(t *testing.T) {
	items := []*preset{nil, {}}
	err := ValidateSlice("presets", items, func(p *preset) error { return StructPtr("", p) })
	if err == nil || err.Error() != "presets[1].scale: must be greater than 0" {
		t.Errorf("got %v", err)
	}
	err = Run("presets", items, SliceEach(Required[*preset]))
	if err == nil || err.Error() != "presets[0]: is required" {
		t.Errorf("got %v", err)
	}
}
