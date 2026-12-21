package testutil

import (
	"errors"
	"strings"
	"testing"

	types "github.com/evcorehq/ocpp16types"
)

// PEMLineBreaks are the characters that PEM text adds to printable ASCII.
const PEMLineBreaks = "\r\n"

// WantEnumErr fails the test unless err is nil exactly when valid is true,
// and wraps ErrEmptyValue for an empty value and ErrInvalidValue otherwise.
// The fuzz targets of the enumeration fields call it.
func WantEnumErr(t *testing.T, err error, value string, valid bool) {
	t.Helper()

	switch {
	case valid && err != nil:
		t.Fatalf("value %q: error = %v, want nil", value, err)
	case valid:
	case value == "" && !errors.Is(err, types.ErrEmptyValue):
		t.Fatalf("value %q: error = %v, want ErrEmptyValue", value, err)
	case value != "" && !errors.Is(err, types.ErrInvalidValue):
		t.Fatalf("value %q: error = %v, want ErrInvalidValue", value, err)
	default:
		// err wraps the expected sentinel.
	}
}

// IsText reports whether each character of value is printable ASCII (32
// to 126) or one of extra.
func IsText(value, extra string) bool {
	for _, char := range value {
		printable := char >= ' ' && char <= '~'
		if !printable && !strings.ContainsRune(extra, char) {
			return false
		}
	}

	return true
}
