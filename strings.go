package criterio

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Errors returned by the string validators. Match them with errors.Is.
var (
	ErrStrEmpty        = errors.New("cannot be empty")
	ErrStrPattern      = errors.New("does not match required pattern")
	ErrStrEmail        = errors.New("must be a valid email address")
	ErrStrURL          = errors.New("must be a valid URL")
	ErrStrHTTPURL      = errors.New("must be a valid http or https URL")
	ErrStrHexColor     = errors.New("must be a valid hex color")
	ErrStrTimezone     = errors.New("must be a valid time zone")
	ErrStrUUID         = errors.New("must be a valid UUID")
	ErrStrAlpha        = errors.New("must contain only letters")
	ErrStrAlphanumeric = errors.New("must contain only letters and numbers")
	ErrStrNumeric      = errors.New("must contain only digits")
	ErrStrWhitespace   = errors.New("must not contain whitespace")
	ErrStrLowercase    = errors.New("must be lowercase")
	ErrStrUppercase    = errors.New("must be uppercase")
)

// Default regex patterns used by string validators.
// These can be modified to change validation behavior globally.
//
// WARNING: Modifying these affects all validations application-wide.
// Concurrent modification is not thread-safe. If you need to customize
// patterns, do so at program initialization before any validation occurs.
var (
	EmailRegex        = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	UUIDRegex         = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	AlphaRegex        = regexp.MustCompile(`^[a-zA-Z]+$`)
	AlphanumericRegex = regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	NumericRegex      = regexp.MustCompile(`^[0-9]+$`)
	WhitespaceRegex   = regexp.MustCompile(`\s`)
	HexColorRegex     = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
)

// StrNotEmpty validates that a string is not empty or whitespace-only.
// Note: This trims whitespace before checking, so "   " is considered empty.
// Use Required[string]() if you only want to reject the zero value "".
func StrNotEmpty(val string) error {
	if strings.TrimSpace(val) == "" {
		return ErrStrEmpty
	}
	return nil
}

// StrMin returns a validator that checks if a string has at least min characters (runes).
func StrMin(min int) Validator[string] {
	return func(val string) error {
		if utf8.RuneCountInString(val) < min {
			return fmt.Errorf("must be at least %d %s", min, plural(min, "character", "characters"))
		}
		return nil
	}
}

// StrMax returns a validator that checks if a string has at most max characters (runes).
func StrMax(max int) Validator[string] {
	return func(val string) error {
		if utf8.RuneCountInString(val) > max {
			return fmt.Errorf("must be no more than %d %s", max, plural(max, "character", "characters"))
		}
		return nil
	}
}

// StrBetween returns a validator that checks if a string length is between low and high (inclusive).
// Counts characters (runes), not bytes.
func StrBetween(low, high int) Validator[string] {
	return func(val string) error {
		length := utf8.RuneCountInString(val)
		if length < low || length > high {
			return fmt.Errorf("must be between %d and %d characters", low, high)
		}
		return nil
	}
}

// StrMatches returns a validator that checks if a string matches the provided regex.
func StrMatches(re *regexp.Regexp) Validator[string] {
	return func(val string) error {
		if !re.MatchString(val) {
			return ErrStrPattern
		}
		return nil
	}
}

// StrEmail validates that a string is a valid email address.
// Uses EmailRegex which can be modified to change validation globally.
func StrEmail(val string) error {
	if !EmailRegex.MatchString(val) {
		return ErrStrEmail
	}
	return nil
}

// StrOneOf returns a validator that checks if a string is one of the allowed values.
// Automatically uses slice iteration for small sets (≤10) and map lookup for larger sets.
// The error lists the allowed values for sets of at most 10, like [OneOf].
// Panics if no allowed values are provided.
func StrOneOf(allowed ...string) Validator[string] {
	if len(allowed) == 0 {
		panic("StrOneOf: at least one allowed value is required")
	}
	errNotAllowed := errNotOneOf(allowed)
	// Use slice iteration for small sets (faster due to cache locality)
	if len(allowed) <= 10 {
		return func(val string) error {
			if slices.Contains(allowed, val) {
				return nil
			}
			return errNotAllowed
		}
	}

	// Use map lookup for larger sets (O(1) lookup)
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, a := range allowed {
		allowedSet[a] = struct{}{}
	}
	return func(val string) error {
		if _, ok := allowedSet[val]; !ok {
			return errNotAllowed
		}
		return nil
	}
}

// StrURL validates that a string is a valid URL.
// Validates that the string can be parsed as a URL with a scheme and host.
func StrURL(val string) error {
	u, err := url.Parse(val)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ErrStrURL
	}
	return nil
}

// StrHTTPURL validates that a string is an absolute URL with an http or https
// scheme and a host.
func StrHTTPURL(val string) error {
	u, err := url.Parse(val)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return ErrStrHTTPURL
	}
	return nil
}

// StrHexColor validates that a string is a CSS hex color: "#" followed by 3,
// 4, 6 or 8 hex digits. Uses HexColorRegex which can be modified to change
// validation globally.
func StrHexColor(val string) error {
	if !HexColorRegex.MatchString(val) {
		return ErrStrHexColor
	}
	return nil
}

// StrTimeFormat returns a validator that checks if a string parses with
// time.Parse and the given layout, for example time.DateOnly. The message
// shows the Go reference layout (such as 2006-01-02), so wrap it with
// [WithMessage] when end users read the error.
func StrTimeFormat(layout string) Validator[string] {
	errFormat := fmt.Errorf("must be a time in the format %s", layout)
	return func(val string) error {
		if _, err := time.Parse(layout, val); err != nil {
			return errFormat
		}
		return nil
	}
}

// StrTimezone validates that a string is an IANA time zone name such as
// "America/Chicago" or "UTC". The empty string and "Local" are rejected,
// because time.LoadLocation maps them to UTC and to the host's zone.
// Lookups use the host's zoneinfo; import time/tzdata to embed it. Case
// handling follows that source: a case-insensitive filesystem (default macOS)
// accepts "america/chicago", while Linux and time/tzdata reject it.
func StrTimezone(val string) error {
	if val == "" || strings.EqualFold(val, "local") {
		return ErrStrTimezone
	}
	if _, err := time.LoadLocation(val); err != nil {
		return ErrStrTimezone
	}
	return nil
}

// StrUUID validates that a string is a valid UUID format.
// Uses UUIDRegex which can be modified to change validation globally.
func StrUUID(val string) error {
	if !UUIDRegex.MatchString(val) {
		return ErrStrUUID
	}
	return nil
}

// StrAlpha validates that a string contains only letters.
// Uses AlphaRegex which can be modified to change validation globally.
func StrAlpha(val string) error {
	if !AlphaRegex.MatchString(val) {
		return ErrStrAlpha
	}
	return nil
}

// StrAlphanumeric validates that a string contains only letters and numbers.
// Uses AlphanumericRegex which can be modified to change validation globally.
func StrAlphanumeric(val string) error {
	if !AlphanumericRegex.MatchString(val) {
		return ErrStrAlphanumeric
	}
	return nil
}

// StrNumeric validates that a string contains only digits.
// Uses NumericRegex which can be modified to change validation globally.
func StrNumeric(val string) error {
	if !NumericRegex.MatchString(val) {
		return ErrStrNumeric
	}
	return nil
}

// StrContains returns a validator that checks if a string contains a substring.
func StrContains(substr string) Validator[string] {
	return func(val string) error {
		if !strings.Contains(val, substr) {
			return fmt.Errorf("must contain %q", substr)
		}
		return nil
	}
}

// StrHasPrefix returns a validator that checks if a string starts with a prefix.
func StrHasPrefix(prefix string) Validator[string] {
	return func(val string) error {
		if !strings.HasPrefix(val, prefix) {
			return fmt.Errorf("must start with %q", prefix)
		}
		return nil
	}
}

// StrHasSuffix returns a validator that checks if a string ends with a suffix.
func StrHasSuffix(suffix string) Validator[string] {
	return func(val string) error {
		if !strings.HasSuffix(val, suffix) {
			return fmt.Errorf("must end with %q", suffix)
		}
		return nil
	}
}

// StrNoWhitespace validates that a string contains no whitespace.
// Uses WhitespaceRegex which can be modified to change validation globally.
func StrNoWhitespace(val string) error {
	if WhitespaceRegex.MatchString(val) {
		return ErrStrWhitespace
	}
	return nil
}

// StrLowercase validates that a string is all lowercase.
func StrLowercase(val string) error {
	if val != strings.ToLower(val) {
		return ErrStrLowercase
	}
	return nil
}

// StrUppercase validates that a string is all uppercase.
func StrUppercase(val string) error {
	if val != strings.ToUpper(val) {
		return ErrStrUppercase
	}
	return nil
}
