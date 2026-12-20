//go:build !functional && !integration

package remotestarttransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	rst "github.com/evcorehq/ocpp16messages/remotestarttransaction"
	types "github.com/evcorehq/ocpp16types"
)

const fuzzLimit = 16.0

func FuzzRemoteStartTransactionReq(f *testing.F) {
	f.Add(seedZero)
	f.Add(seedNegative)
	f.Add(seedOne)

	f.Fuzz(func(t *testing.T, connectorId int) {
		integer := integerOrSkip(t, connectorId)

		_, err := rst.NewReq(rst.ReqFields{
			ConnectorId:     &integer,
			IdTag:           types.IdToken{},
			ChargingProfile: nil,
		})

		if (err == nil) != (connectorId > minConnectorId) {
			t.Fatalf("connectorId %d: error = %v", connectorId, err)
		}
	})
}

func FuzzRemoteStartTransactionReq_Purpose(f *testing.F) {
	f.Add("TxProfile")
	f.Add("TxDefaultProfile")
	f.Add("ChargePointMaxProfile")

	f.Fuzz(func(t *testing.T, purpose string) {
		profile, err := testutil.BuildChargingProfile(
			testutil.ChargingProfileInput{
				ChargingProfileId:      seedOne,
				TransactionId:          nil,
				StackLevel:             seedZero,
				ChargingProfilePurpose: purpose,
				ChargingProfileKind:    "Relative",
				RecurrencyKind:         nil,
				ValidFrom:              nil,
				ValidTo:                nil,
				ChargingSchedule:       fuzzSchedule(),
			},
		)
		if err != nil {
			t.Skip()
		}

		_, err = rst.NewReq(rst.ReqFields{
			ConnectorId:     nil,
			IdTag:           types.IdToken{},
			ChargingProfile: &profile,
		})

		valid := purpose == types.ChargingProfilePurposeTypeTxProfile.String()
		if (err == nil) != valid {
			t.Fatalf("purpose %q: error = %v", purpose, err)
		}
	})
}

// fuzzSchedule returns a valid charging schedule with one period.
func fuzzSchedule() testutil.ChargingScheduleInput {
	return testutil.ChargingScheduleInput{
		Duration:         nil,
		ChargingRateUnit: "A",
		ChargingSchedulePeriod: []testutil.ChargingSchedulePeriodInput{
			{StartPeriod: seedZero, Limit: fuzzLimit, NumberPhases: nil},
		},
		MinChargingRate: nil,
		StartSchedule:   nil,
	}
}

const (
	// seedZero and seedOne are seed values of the integer arguments.
	seedNegative = -1
	seedZero     = 0
	seedOne      = 1
	// minConnectorId is connectorId 0: the whole Charge Point (section 6).
	minConnectorId = 0
)

// integerOrSkip returns the Integer for value, or skips the input when
// value is outside the range of the OCPP integer type.
func integerOrSkip(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Skip()
	}

	return integer
}

// FuzzRemoteStartTransactionConf fuzzes status of RemoteStartTransaction.conf:
// the constructor accepts exactly the values of RemoteStartStopStatus.
func FuzzRemoteStartTransactionConf(f *testing.F) {
	f.Add(string(types.RemoteStartStopStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := rst.NewConf(rst.ConfFields{
			Status: types.RemoteStartStopStatus(value),
		})

		valid := types.RemoteStartStopStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
