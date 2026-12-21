//go:build !functional && !integration

package reset_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/reset"
	types "github.com/evcorehq/ocpp16types"
)

const unknown = "Unknown"

// TestNewReq builds a Reset.req message for each value of ResetType
// (section 7.42), and checks the errors for an empty and an unknown type.
func TestNewReq(t *testing.T) {
	t.Parallel()

	tests := []struct {
		resetType types.ResetType
		want      error
	}{
		{resetType: types.ResetTypeHard, want: nil},
		{resetType: types.ResetTypeSoft, want: nil},
		{resetType: "", want: types.ErrEmptyValue},
		{resetType: "hard", want: types.ErrInvalidValue},
	}

	for _, test := range tests {
		req, err := reset.NewReq(reset.ReqFields{Type: test.resetType})

		if test.want != nil {
			testutil.AssertFields(t, err, test.want, "type")

			continue
		}

		if err != nil {
			t.Fatalf(testutil.ErrorUnexpectedError, err)
		}

		if req.Type() != test.resetType {
			t.Errorf(testutil.ErrorMismatch, test.resetType, req.Type())
		}
	}
}
