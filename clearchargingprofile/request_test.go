//go:build !functional && !integration

package clearchargingprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testId      = 10
	testChanged = 11
)

// A change to a pointer the caller passed in, or to a pointer an accessor
// returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	id := testutil.Integer(testId)
	purpose := types.ChargingProfilePurposeTypeTxProfile
	fields := clearchargingprofile.ReqFields{
		Id:                     &id,
		ConnectorId:            nil,
		ChargingProfilePurpose: &purpose,
		StackLevel:             nil,
	}

	req, err := clearchargingprofile.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.Id = testutil.Integer(testChanged)
	*fields.ChargingProfilePurpose = types.
		ChargingProfilePurposeTypeTxDefaultProfile
	*req.Id() = testutil.Integer(testChanged)

	if got := req.Id().Value(); got != testId {
		t.Errorf(testutil.ErrorMismatchValue, testId, got)
	}

	want := types.ChargingProfilePurposeTypeTxProfile
	if got := *req.ChargingProfilePurpose(); got != want {
		t.Errorf(testutil.ErrorMismatch, want, got)
	}

	if req.ConnectorId() != nil || req.StackLevel() != nil {
		t.Errorf("NewReq() = %+v, want nil connectorId and stackLevel", req)
	}
}

func TestNewReq_ChargingProfilePurpose(t *testing.T) {
	t.Parallel()

	tests := []struct {
		purpose types.ChargingProfilePurposeType
		want    error
	}{
		{purpose: "", want: types.ErrEmptyValue},
		{purpose: "Unknown", want: types.ErrInvalidValue},
	}

	for _, test := range tests {
		purpose := test.purpose

		_, err := clearchargingprofile.NewReq(clearchargingprofile.ReqFields{
			Id:                     nil,
			ConnectorId:            nil,
			ChargingProfilePurpose: &purpose,
			StackLevel:             nil,
		})

		testutil.AssertFields(t, err, test.want, "chargingProfilePurpose")
	}
}
