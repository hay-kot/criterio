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

// Errors returned by the string validators.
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

// Patterns used by the string validators. Replacing one changes validation
// globally and is not synchronized, so do it only during program init.
var (
	EmailRegex        = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	UUIDRegex         = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	AlphaRegex        = regexp.MustCompile(`^[a-zA-Z]+$`)
	AlphanumericRegex = regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	NumericRegex      = regexp.MustCompile(`^[0-9]+$`)
	WhitespaceRegex   = regexp.MustCompile(`\s`)
	HexColorRegex     = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
)

// StrNotEmpty rejects empty and whitespace-only strings. Use Required[string]
// to reject only "".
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

// StrBetween returns a validator that checks if a string has between low and high characters (runes), inclusive.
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
func StrEmail(val string) error {
	if !EmailRegex.MatchString(val) {
		return ErrStrEmail
	}
	return nil
}

// StrOneOf is [OneOf] for strings. Panics if allowed is empty.
func StrOneOf(allowed ...string) Validator[string] {
	if len(allowed) == 0 {
		panic("StrOneOf: at least one allowed value is required")
	}
	errNotAllowed := errNotOneOf(allowed)
	if len(allowed) <= 10 {
		return func(val string) error {
			if slices.Contains(allowed, val) {
				return nil
			}
			return errNotAllowed
		}
	}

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

// StrURL validates that a string parses as a URL with a scheme and host.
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
// 4, 6 or 8 hex digits.
func StrHexColor(val string) error {
	if !HexColorRegex.MatchString(val) {
		return ErrStrHexColor
	}
	return nil
}

// StrTimeFormat returns a validator that checks if a string parses with
// time.Parse and layout. The error shows the Go layout (such as 2006-01-02),
// so use [WithMessage] when end users read it.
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
// "America/Chicago". "" and "Local" are rejected even though
// time.LoadLocation accepts them. Lookups use the host's zoneinfo unless
// time/tzdata is imported, so case sensitivity follows the host filesystem.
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
func StrUUID(val string) error {
	if !UUIDRegex.MatchString(val) {
		return ErrStrUUID
	}
	return nil
}

// StrAlpha validates that a string contains only letters.
func StrAlpha(val string) error {
	if !AlphaRegex.MatchString(val) {
		return ErrStrAlpha
	}
	return nil
}

// StrAlphanumeric validates that a string contains only letters and numbers.
func StrAlphanumeric(val string) error {
	if !AlphanumericRegex.MatchString(val) {
		return ErrStrAlphanumeric
	}
	return nil
}

// StrNumeric validates that a string contains only digits.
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
