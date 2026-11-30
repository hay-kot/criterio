package criterio

import (
	"errors"
	"testing"
	"time"
)

func TestStrFormats(t *testing.T) {
	tests := []struct {
		name    string
		v       Validator[string]
		val     string
		wantErr bool
	}{
		{"http url", StrHTTPURL, "http://example.com/a?b=c", false},
		{"https url", StrHTTPURL, "https://example.com", false},
		{"uppercase scheme", StrHTTPURL, "HTTPS://example.com", false},
		{"ftp scheme", StrHTTPURL, "ftp://example.com", true},
		{"no host", StrHTTPURL, "https://", true},
		{"port without host", StrHTTPURL, "http://:8080/path", true},
		{"relative", StrHTTPURL, "/path", true},
		{"empty url", StrHTTPURL, "", true},

		{"hex 3", StrHexColor, "#fff", false},
		{"hex 4", StrHexColor, "#ffff", false},
		{"hex 6", StrHexColor, "#FF8800", false},
		{"hex 8", StrHexColor, "#ff880080", false},
		{"hex 5", StrHexColor, "#fffff", true},
		{"hex no hash", StrHexColor, "ff8800", true},
		{"hex bad digit", StrHexColor, "#gggggg", true},

		{"date only", StrTimeFormat(time.DateOnly), "2026-11-29", false},
		{"date bad day", StrTimeFormat(time.DateOnly), "2026-02-30", true},
		{"date wrong layout", StrTimeFormat(time.DateOnly), "11/29/2026", true},

		{"tz iana", StrTimezone, "America/Chicago", false},
		{"tz utc", StrTimezone, "UTC", false},
		{"tz empty", StrTimezone, "", true},
		{"tz local", StrTimezone, "Local", true},
		{"tz unknown", StrTimezone, "Mars/Olympus", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.v(tt.val); (err != nil) != tt.wantErr {
				t.Errorf("got %v, wantErr %v", err, tt.wantErr)
			}
		})
	}

	if err := StrTimeFormat(time.DateOnly)("x"); err.Error() != "must be a time in the format 2006-01-02" {
		t.Errorf("got %q", err.Error())
	}
	if !errors.Is(StrHTTPURL("ftp://x"), ErrStrHTTPURL) || !errors.Is(StrHexColor("x"), ErrStrHexColor) || !errors.Is(StrTimezone(""), ErrStrTimezone) {
		t.Error("sentinel errors should match with errors.Is")
	}
}
