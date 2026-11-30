//go:build fuzz

package fuzz

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/changeavailability"
	"github.com/aasanchez/ocpp16messages/changeconfiguration"
	"github.com/aasanchez/ocpp16messages/clearcache"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	rst "github.com/aasanchez/ocpp16messages/remotestarttransaction"
	"github.com/aasanchez/ocpp16messages/remotestoptransaction"
	"github.com/aasanchez/ocpp16messages/reset"
	"github.com/aasanchez/ocpp16messages/unlockconnector"
	types "github.com/aasanchez/ocpp16types"
)

// The targets below fuzz the rules that the Central System Core messages
// add: the chapter 6 connectorId rules, the chargingProfile purpose rule of
// RemoteStartTransaction.req and the enumeration fields. ChangeConfiguration
// .req, GetConfiguration and RemoteStopTransaction.req add no rule, so they
// have no target.

const fuzzLimit = 16.0

func FuzzChangeAvailabilityReq(f *testing.F) {
	f.Add(seedZero, "Operative")
	f.Add(seedNegative, "Inoperative")
	f.Add(seedOne, "")

	f.Fuzz(func(t *testing.T, connectorId int, availabilityType string) {
		_, err := changeavailability.NewReq(changeavailability.ReqFields{
			ConnectorId: integerOrSkip(t, connectorId),
			Type:        types.AvailabilityType(availabilityType),
		})

		valid := connectorId >= minConnectorId &&
			types.AvailabilityType(availabilityType).IsValid()
		if (err == nil) != valid {
			t.Fatalf(
				"connectorId %d, type %q: error = %v",
				connectorId, availabilityType, err,
			)
		}
	})
}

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

func FuzzUnlockConnectorReq(f *testing.F) {
	f.Add(seedZero)
	f.Add(seedNegative)
	f.Add(seedOne)

	f.Fuzz(func(t *testing.T, connectorId int) {
		_, err := unlockconnector.NewReq(unlockconnector.ReqFields{
			ConnectorId: integerOrSkip(t, connectorId),
		})

		if (err == nil) != (connectorId > minConnectorId) {
			t.Fatalf("connectorId %d: error = %v", connectorId, err)
		}
	})
}

func FuzzResetReq(f *testing.F) {
	f.Add("Hard")
	f.Add("")
	f.Add("hard")

	f.Fuzz(func(t *testing.T, resetType string) {
		_, err := reset.NewReq(reset.ReqFields{
			Type: types.ResetType(resetType),
		})

		wantEnumErr(t, err, resetType, types.ResetType(resetType).IsValid())
	})
}

// FuzzStatusConf fuzzes the status of every Central System Core .conf
// message whose only field is a required enumeration.
func FuzzStatusConf(f *testing.F) {
	f.Add("Accepted")
	f.Add("")
	f.Add("Unlocked")

	f.Fuzz(func(t *testing.T, status string) {
		_, err := changeavailability.NewConf(changeavailability.ConfFields{
			Status: types.AvailabilityStatus(status),
		})
		wantEnumErr(t, err, status, types.AvailabilityStatus(status).IsValid())

		_, err = changeconfiguration.NewConf(changeconfiguration.ConfFields{
			Status: types.ConfigurationStatus(status),
		})
		wantEnumErr(t, err, status, types.ConfigurationStatus(status).IsValid())

		_, err = clearcache.NewConf(clearcache.ConfFields{
			Status: types.ClearCacheStatus(status),
		})
		wantEnumErr(t, err, status, types.ClearCacheStatus(status).IsValid())

		valid := types.RemoteStartStopStatus(status).IsValid()

		_, err = rst.NewConf(rst.ConfFields{
			Status: types.RemoteStartStopStatus(status),
		})
		wantEnumErr(t, err, status, valid)

		_, err = remotestoptransaction.NewConf(
			remotestoptransaction.ConfFields{
				Status: types.RemoteStartStopStatus(status),
			},
		)
		wantEnumErr(t, err, status, valid)

		_, err = reset.NewConf(reset.ConfFields{
			Status: types.ResetStatus(status),
		})
		wantEnumErr(t, err, status, types.ResetStatus(status).IsValid())

		_, err = unlockconnector.NewConf(unlockconnector.ConfFields{
			Status: types.UnlockStatus(status),
		})
		wantEnumErr(t, err, status, types.UnlockStatus(status).IsValid())
	})
}
