package criterio

import (
	"errors"
	"fmt"
	"testing"
)

func TestElementPaths(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "SliceEach under Run reports every bad index",
			err:  Run("tags", []string{"a", "", "b", ""}, SliceEach(Required[string])),
			want: "validation failed: tags[1]: is required; tags[3]: is required",
		},
		{
			name: "SliceEach under RunAll",
			err:  RunAll("tags", []string{""}, SliceLenMin[string](2), SliceEach(Required[string])),
			want: "validation failed: tags: must have at least 2 elements; tags[0]: is required",
		},
		{
			name: "MapValues sorted by key",
			err:  Run("scales", map[string]float64{"b": -1, "a": -2, "c": 1}, MapValues[string](Positive[float64]())),
			want: "validation failed: scales[a]: must be positive; scales[b]: must be positive",
		},
		{
			name: "MapKeys",
			err:  Run("labels", map[string]int{"Bad": 1, "ok": 2}, MapKeys[string, int](StrLowercase)),
			want: "labels[Bad]: key must be lowercase",
		},
		{
			name: "nested under Nest",
			err:  Nest("recipe", Run("tags", []string{""}, SliceEach(Required[string]))),
			want: "recipe.tags[0]: is required",
		},
		{
			name: "SliceEach inside Optional",
			err:  Run("urls", &[]string{"https://x.io", "ftp://y"}, Optional(SliceEach(StrHTTPURL))),
			want: "urls[1]: must be a valid http or https URL",
		},
		{
			name: "WithMessage over SliceEach stays at the field",
			err:  Run("tags", []string{""}, WithMessage(SliceEach(Required[string]), "has an empty tag")),
			want: "tags: has an empty tag",
		},
		{
			name: "Run keeps context around a wrapped FieldErrors",
			err: Run("cfg", 0, func(int) error {
				return fmt.Errorf("invalid upstream config: %w", NewFieldErrors("port", ErrRequired))
			}),
			want: "cfg: invalid upstream config: port: is required",
		},
		{
			name: "empty FieldErrors is still a failure",
			err:  Run("x", 0, func(int) error { return FieldErrors{} }),
			want: "x: validation failed with zero error collected",
		},
		{
			name: "empty FieldErrors under ValidateSlice",
			err:  ValidateSlice("xs", []int{1}, func(int) error { return FieldErrors{} }),
			want: "xs[0]: validation failed with zero error collected",
		},
		{
			name: "plain errors keep the field",
			err:  Run("name", "", Required[string]),
			want: "name: is required",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err == nil || tt.err.Error() != tt.want {
				t.Errorf("got %v, want %q", tt.err, tt.want)
			}
		})
	}

	t.Run("map order is stable", func(t *testing.T) {
		m := map[int]int{}
		for i := range 50 {
			m[i] = -1
		}
		first := Run("m", m, MapValues[int](Min(0))).Error()
		for range 20 {
			if got := Run("m", m, MapValues[int](Min(0))).Error(); got != first {
				t.Fatalf("order changed between runs:\n%s\n%s", first, got)
			}
		}
	})

	t.Run("errors.Is reaches element errors", func(t *testing.T) {
		err := Run("tags", []string{""}, SliceEach(Required[string]))
		if !errors.Is(err, ErrRequired) {
			t.Errorf("got %v", err)
		}
	})
}

func TestJoinPath(t *testing.T) {
	for _, tt := range []struct{ parent, child, want string }{
		{"a", "", "a"},
		{"", "b", "b"},
		{"a", "b", "a.b"},
		{"a", "[0]", "a[0]"},
		{"a", "[0].b", "a[0].b"},
		{"", "", ""},
	} {
		if got := joinPath(tt.parent, tt.child); got != tt.want {
			t.Errorf("joinPath(%q, %q) = %q, want %q", tt.parent, tt.child, got, tt.want)
		}
	}
}

func TestSingularMessages(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{StrMin(1)(""), "must be at least 1 character"},
		{StrMax(1)("ab"), "must be no more than 1 character"},
		{StrBetween(0, 1)("ab"), "must be between 0 and 1 characters"},
		{StrBetween(2, 5)("a"), "must be between 2 and 5 characters"},
		{SliceLenMin[int](1)(nil), "must have at least 1 element"},
		{SliceLenMax[int](1)([]int{1, 2}), "must have at most 1 element"},
		{SliceLenBetween[int](2, 3)(nil), "must have between 2 and 3 elements"},
		{MapLenMin[string, int](1)(nil), "must have at least 1 entry"},
		{MapLenMax[string, int](1)(map[string]int{"a": 1, "b": 2}), "must have at most 1 entry"},
		{MapLenBetween[string, int](0, 1)(map[string]int{"a": 1, "b": 2}), "must have between 0 and 1 entries"},
	}
	for _, tt := range tests {
		if tt.err == nil || tt.err.Error() != tt.want {
			t.Errorf("got %v, want %q", tt.err, tt.want)
		}
	}
}

type role string

func TestOneOfListsValues(t *testing.T) {
	small := OneOf[role]("admin", "editor")
	if err := small("viewer"); err == nil || err.Error() != "must be one of: admin, editor" {
		t.Errorf("got %v", err)
	}
	ints := make([]int, 12)
	for i := range ints {
		ints[i] = i
	}
	large := OneOf(ints...)
	if err := large(99); err == nil || err.Error() != "must be one of the allowed values" {
		t.Errorf("got %v", err)
	}
	ten := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	if err := OneOf(ten...)(99); err == nil || err.Error() != "must be one of: 0, 1, 2, 3, 4, 5, 6, 7, 8, 9" {
		t.Errorf("ten values: got %v", err)
	}
	if !errors.Is(Run("labels", map[string]int{"Bad": 1}, MapKeys[string, int](StrLowercase)), ErrStrLowercase) {
		t.Error("errors.Is should reach a MapKeys error")
	}
	if err := StrOneOf("a", "b")("c"); err == nil || err.Error() != fmt.Sprintf("must be one of: %s", "a, b") {
		t.Errorf("got %v", err)
	}
}
