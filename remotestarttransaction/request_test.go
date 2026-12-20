//go:build !functional && !integration

package remotestarttransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testIdTag        = "RFID-ABC123"
	testConnectorId  = 1
	testChanged      = 2
	testProfileId    = 100
	testLimit        = 32.0
	purposeTx        = "TxProfile"
	purposeTxDefault = "TxDefaultProfile"
	fieldConnectorId = "connectorId"
	fieldPurposeOfTx = "chargingProfile.chargingProfilePurpose"
	invalidConnector = 0
	firstError       = 0
	testStackLevel   = 0
	testStartPeriod  = 0
)

func profile(purpose string) types.ChargingProfile {
	return testutil.ChargingProfile(testutil.ChargingProfileInput{
		ChargingProfileId:      testProfileId,
		TransactionId:          nil,
		StackLevel:             testStackLevel,
		ChargingProfilePurpose: purpose,
		ChargingProfileKind:    "Relative",
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule: testutil.ChargingScheduleInput{
			Duration:         nil,
			ChargingRateUnit: "A",
			ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
				{
					StartPeriod:  testStartPeriod,
					Limit:        testLimit,
					NumberPhases: nil,
				},
			},
			MinChargingRate: nil,
			StartSchedule:   nil,
		},
	})
}

// A change to a pointer the caller passed in, or to a pointer an accessor
// returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(testConnectorId)
	chargingProfile := profile(purposeTx)
	fields := remotestarttransaction.ReqFields{
		ConnectorId:     &connectorId,
		IdTag:           testutil.IdToken(testIdTag),
		ChargingProfile: &chargingProfile,
	}

	req, err := remotestarttransaction.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.ConnectorId = testutil.Integer(testChanged)
	*req.ConnectorId() = testutil.Integer(testChanged)
	*fields.ChargingProfile = profile(purposeTxDefault)

	if got := req.ConnectorId().Value(); got != testConnectorId {
		t.Errorf(testutil.ErrorMismatchValue, testConnectorId, got)
	}

	if got := req.IdTag().String(); got != testIdTag {
		t.Errorf(testutil.ErrorMismatch, testIdTag, got)
	}

	purpose := req.ChargingProfile().ChargingProfilePurpose()
	if purpose != types.ChargingProfilePurposeTypeTxProfile {
		t.Errorf(testutil.ErrorMismatch, purposeTx, purpose)
	}
}

func TestNewReq_Optional(t *testing.T) {
	t.Parallel()

	req, err := remotestarttransaction.NewReq(remotestarttransaction.ReqFields{
		ConnectorId:     nil,
		IdTag:           testutil.IdToken(testIdTag),
		ChargingProfile: nil,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId() != nil || req.ChargingProfile() != nil {
		t.Errorf("NewReq() = %+v, want nil optional fields", req)
	}
}

// Section 6.33: "connectorId SHALL be > 0".
func TestNewReq_ZeroConnectorId(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(invalidConnector)

	_, err := remotestarttransaction.NewReq(remotestarttransaction.ReqFields{
		ConnectorId:     &connectorId,
		IdTag:           testutil.IdToken(testIdTag),
		ChargingProfile: nil,
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, fieldConnectorId)
}

// Section 6.33: "ChargingProfilePurpose MUST be set to TxProfile".
func TestNewReq_ChargingProfilePurpose(t *testing.T) {
	t.Parallel()

	chargingProfile := profile(purposeTxDefault)

	_, err := remotestarttransaction.NewReq(remotestarttransaction.ReqFields{
		ConnectorId:     nil,
		IdTag:           testutil.IdToken(testIdTag),
		ChargingProfile: &chargingProfile,
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, fieldPurposeOfTx)
}

// A zero ChargingProfile reports the errors of NewChargingProfile only, not
// the purpose rule as well.
func TestNewReq_ZeroChargingProfile(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(invalidConnector)
	chargingProfile := types.ChargingProfile{}

	_, err := remotestarttransaction.NewReq(remotestarttransaction.ReqFields{
		ConnectorId:     &connectorId,
		IdTag:           testutil.IdToken(testIdTag),
		ChargingProfile: &chargingProfile,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		if validationErr.Rule == "ChargingProfilePurpose MUST be set to "+
			purposeTx {
			t.Errorf("unexpected purpose rule error: %v", validationErr)
		}
	}

	if len(types.ValidationErrors(err)) < testChanged {
		t.Fatalf(testutil.ErrorWantNil, "a zero ChargingProfile")
	}

	got := types.ValidationErrors(err)[firstError].Field
	if got != fieldConnectorId {
		t.Errorf(testutil.ErrorMismatch, fieldConnectorId, got)
	}
}
