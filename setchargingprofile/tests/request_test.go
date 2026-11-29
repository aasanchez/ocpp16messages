package setchargingprofile_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/setchargingprofile"
	types "github.com/aasanchez/ocpp16types"
)

const (
	errConnectorId        = "connectorId"
	errCsChargingProfiles = "csChargingProfiles"

	valueZero        = 0
	valueOne         = 1
	valueTwo         = 2
	valueNegative    = -1
	valueExceedsMax  = 2147483648
	valueLimitThirty = 30.0
)

func validChargingProfile() types.ChargingProfile {
	return testutil.ChargingProfile(validChargingProfileInput())
}

func validChargingProfileInput() testutil.ChargingProfileInput {
	return testutil.ChargingProfileInput{
		ChargingProfileId:      valueOne,
		TransactionId:          nil,
		StackLevel:             valueZero,
		ChargingProfilePurpose: "TxDefaultProfile",
		ChargingProfileKind:    "Absolute",
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: testutil.ChargingScheduleInput{
			Duration:         nil,
			ChargingRateUnit: "W",
			ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
				{
					StartPeriod:  valueZero,
					Limit:        valueLimitThirty,
					NumberPhases: nil,
				},
			},
			MinChargingRate: nil,
			StartSchedule:   nil,
		},
	}
}

func TestReq_Valid_MinimalInput(t *testing.T) {
	t.Parallel()

	req, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        valueZero,
		CsChargingProfiles: validChargingProfile(),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != valueZero {
		t.Errorf(
			testutil.ErrorMismatchValue,
			valueZero,
			req.ConnectorId.Value(),
		)
	}
}

func TestReq_Valid_WithConnectorId(t *testing.T) {
	t.Parallel()

	req, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        valueTwo,
		CsChargingProfiles: validChargingProfile(),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId.Value() != valueTwo {
		t.Errorf(testutil.ErrorMismatchValue, valueTwo, req.ConnectorId.Value())
	}
}

func TestReq_Valid_ChargingProfileId(t *testing.T) {
	t.Parallel()

	req, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        valueZero,
		CsChargingProfiles: validChargingProfile(),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.CsChargingProfiles.ChargingProfileId().Value() != valueOne {
		t.Errorf(
			testutil.ErrorMismatchValue,
			valueOne,
			req.CsChargingProfiles.ChargingProfileId().Value(),
		)
	}
}

func TestReq_Valid_StackLevel(t *testing.T) {
	t.Parallel()

	req, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        valueZero,
		CsChargingProfiles: validChargingProfile(),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.CsChargingProfiles.StackLevel().Value() != valueZero {
		t.Errorf(
			testutil.ErrorMismatchValue,
			valueZero,
			req.CsChargingProfiles.StackLevel().Value(),
		)
	}
}

func TestReq_Valid_ChargingProfilePurpose(t *testing.T) {
	t.Parallel()

	req, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        valueZero,
		CsChargingProfiles: validChargingProfile(),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	purpose := req.CsChargingProfiles.ChargingProfilePurpose()
	if purpose != types.ChargingProfilePurposeTypeTxDefaultProfile {
		t.Errorf(
			testutil.ErrorMismatch,
			types.ChargingProfilePurposeTypeTxDefaultProfile,
			purpose,
		)
	}
}

func TestReq_Valid_ChargingProfileKind(t *testing.T) {
	t.Parallel()

	req, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        valueZero,
		CsChargingProfiles: validChargingProfile(),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.CsChargingProfiles.ChargingProfileKind() !=
		types.ChargingProfileKindTypeAbsolute {
		t.Errorf(
			testutil.ErrorMismatch,
			types.ChargingProfileKindTypeAbsolute,
			req.CsChargingProfiles.ChargingProfileKind(),
		)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_Valid_NegativeConnectorId(t *testing.T) {
	t.Parallel()

	_, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        valueNegative,
		CsChargingProfiles: validChargingProfile(),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_Invalid_ConnectorIdExceedsMax(t *testing.T) {
	t.Parallel()

	_, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        valueExceedsMax,
		CsChargingProfiles: validChargingProfile(),
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "ConnectorId exceeds max")
	}

	if !strings.Contains(err.Error(), errConnectorId) {
		t.Errorf(testutil.ErrorWantContains, err, errConnectorId)
	}
}

// The zero value of types.ChargingProfile has no purpose, kind or schedule,
// so the message rejects it.
func TestReq_Invalid_ZeroChargingProfile(t *testing.T) {
	t.Parallel()

	_, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        valueZero,
		CsChargingProfiles: types.ChargingProfile{},
	})
	if err == nil {
		t.Fatal("Req() error = nil, want error for zero charging profile")
	}

	if !strings.Contains(err.Error(), errCsChargingProfiles) {
		t.Errorf(testutil.ErrorWantContains, err, errCsChargingProfiles)
	}
}
