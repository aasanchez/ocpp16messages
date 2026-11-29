package testutil

import (
	"errors"
	"slices"
	"testing"

	types "github.com/aasanchez/ocpp16types"
)

// AssertFields fails the test unless err wraps target and holds one
// [*types.ValidationError] for each of fields, in that order.
func AssertFields(t *testing.T, err, target error, fields ...string) {
	t.Helper()

	if !errors.Is(err, target) {
		t.Fatalf(ErrorWrapping, err, target)
	}

	validationErrs := types.ValidationErrors(err)

	got := make([]string, len(validationErrs))
	for index, validationErr := range validationErrs {
		got[index] = validationErr.Field
	}

	if !slices.Equal(got, fields) {
		t.Fatalf("ValidationError fields = %q, want %q", got, fields)
	}
}
