//go:build fuzz

package fuzz

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/cancelreservation"
	"github.com/aasanchez/ocpp16messages/clearchargingprofile"
	dsn "github.com/aasanchez/ocpp16messages/diagnosticsstatusnotification"
	fsn "github.com/aasanchez/ocpp16messages/firmwarestatusnotification"
	gcs "github.com/aasanchez/ocpp16messages/getcompositeschedule"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/reservenow"
	"github.com/aasanchez/ocpp16messages/sendlocallist"
	"github.com/aasanchez/ocpp16messages/setchargingprofile"
	"github.com/aasanchez/ocpp16messages/triggermessage"
	types "github.com/aasanchez/ocpp16types"
)

// The targets below fuzz the rules that the messages of the other profiles
// add: the connectorId rules, the rules of SendLocalList.req and the
// enumeration fields. GetDiagnostics, GetLocalListVersion.conf,
// CancelReservation.req and UpdateFirmware.req add no rule, so they have no
// target.

func FuzzClearChargingProfileReq(f *testing.F) {
	f.Add("TxProfile")
	f.Add("")
	f.Add("txprofile")

	f.Fuzz(func(t *testing.T, purpose string) {
		value := types.ChargingProfilePurposeType(purpose)

		_, err := clearchargingprofile.NewReq(clearchargingprofile.ReqFields{
			Id:                     nil,
			ConnectorId:            nil,
			ChargingProfilePurpose: &value,
			StackLevel:             nil,
		})

		wantEnumErr(t, err, purpose, value.IsValid())
	})
}

func FuzzGetCompositeScheduleReq(f *testing.F) {
	f.Add("W")
	f.Add("")
	f.Add("kW")

	f.Fuzz(func(t *testing.T, unit string) {
		value := types.ChargingRateUnitType(unit)

		_, err := gcs.NewReq(gcs.ReqFields{
			ConnectorId:      types.Integer{},
			Duration:         types.Integer{},
			ChargingRateUnit: &value,
		})

		wantEnumErr(t, err, unit, value.IsValid())
	})
}

func FuzzReserveNowReq(f *testing.F) {
	f.Add(seedZero)
	f.Add(seedNegative)
	f.Add(seedOne)

	f.Fuzz(func(t *testing.T, connectorId int) {
		_, err := reservenow.NewReq(reservenow.ReqFields{
			ConnectorId:   integerOrSkip(t, connectorId),
			ExpiryDate:    testutil.DateTime(fuzzTimestamp),
			IdTag:         types.IdToken{},
			ParentIdTag:   nil,
			ReservationId: types.Integer{},
		})

		if (err == nil) != (connectorId >= minConnectorId) {
			t.Fatalf("connectorId %d: error = %v", connectorId, err)
		}
	})
}

func FuzzTriggerMessageReq(f *testing.F) {
	f.Add("Heartbeat", seedOne)
	f.Add("", seedZero)
	f.Add("heartbeat", seedNegative)

	f.Fuzz(func(t *testing.T, requestedMessage string, connectorId int) {
		integer := integerOrSkip(t, connectorId)

		_, err := triggermessage.NewReq(triggermessage.ReqFields{
			RequestedMessage: types.MessageTrigger(requestedMessage),
			ConnectorId:      &integer,
		})

		valid := connectorId > minConnectorId &&
			types.MessageTrigger(requestedMessage).IsValid()
		if (err == nil) != valid {
			t.Fatalf(
				"requestedMessage %q, connectorId %d: error = %v",
				requestedMessage, connectorId, err,
			)
		}
	})
}

// FuzzSendLocalListReq fuzzes the listVersion rule of errata v4.0, item 3.52
// and the case-insensitive uniqueness of the idTags (section 6.41).
func FuzzSendLocalListReq(f *testing.F) {
	f.Add(seedOne, "TAG-A", "TAG-B")
	f.Add(seedZero, "TAG-A", "tag-a")
	f.Add(seedNegative, "", "")

	f.Fuzz(func(t *testing.T, listVersion int, first, second string) {
		entries, err := testutil.BuildAuthorizationDataList(
			[]testutil.AuthorizationDataInput{
				{IdTag: first, IdTagInfo: nil},
				{IdTag: second, IdTagInfo: nil},
			},
		)
		if err != nil {
			t.Skip()
		}

		_, err = sendlocallist.NewReq(sendlocallist.ReqFields{
			ListVersion:            integerOrSkip(t, listVersion),
			LocalAuthorizationList: entries,
			UpdateType:             types.UpdateTypeDifferential,
		})

		firstIdTag := entries[firstEntry].IdTag()
		unique := !firstIdTag.Equal(entries[secondEntry].IdTag())
		valid := listVersion != noListVersion &&
			listVersion != emptyListVersion && unique

		if (err == nil) != valid {
			t.Fatalf(
				"listVersion %d, idTags %q %q: error = %v",
				listVersion, first, second, err,
			)
		}
	})
}

// FuzzOtherStatus fuzzes the status of every message of the other profiles
// whose only rule is a required enumeration.
func FuzzOtherStatus(f *testing.F) {
	f.Add("Accepted")
	f.Add("")
	f.Add("Uploaded")

	f.Fuzz(func(t *testing.T, status string) {
		checkFirmwareAndReservationStatus(t, status)
		checkChargingAndListStatus(t, status)
	})
}

// checkFirmwareAndReservationStatus checks the status of CancelReservation,
// ClearChargingProfile, DiagnosticsStatusNotification and
// FirmwareStatusNotification.
func checkFirmwareAndReservationStatus(t *testing.T, status string) {
	t.Helper()

	_, err := cancelreservation.NewConf(cancelreservation.ConfFields{
		Status: types.CancelReservationStatus(status),
	})
	wantEnumErr(
		t, err, status, types.CancelReservationStatus(status).IsValid(),
	)

	_, err = clearchargingprofile.NewConf(clearchargingprofile.ConfFields{
		Status: types.ClearChargingProfileStatus(status),
	})
	wantEnumErr(
		t, err, status, types.ClearChargingProfileStatus(status).IsValid(),
	)

	_, err = dsn.NewReq(dsn.ReqFields{
		Status: types.DiagnosticsStatus(status),
	})
	wantEnumErr(t, err, status, types.DiagnosticsStatus(status).IsValid())

	_, err = fsn.NewReq(fsn.ReqFields{Status: types.FirmwareStatus(status)})
	wantEnumErr(t, err, status, types.FirmwareStatus(status).IsValid())
}

// checkChargingAndListStatus checks the status of GetCompositeSchedule,
// ReserveNow, SendLocalList, SetChargingProfile and TriggerMessage.
func checkChargingAndListStatus(t *testing.T, status string) {
	t.Helper()

	_, err := gcs.NewConf(gcs.ConfFields{
		Status:           types.GetCompositeScheduleStatus(status),
		ConnectorId:      nil,
		ScheduleStart:    nil,
		ChargingSchedule: nil,
	})
	wantEnumErr(
		t, err, status, types.GetCompositeScheduleStatus(status).IsValid(),
	)

	_, err = reservenow.NewConf(reservenow.ConfFields{
		Status: types.ReservationStatus(status),
	})
	wantEnumErr(t, err, status, types.ReservationStatus(status).IsValid())

	_, err = sendlocallist.NewConf(sendlocallist.ConfFields{
		Status: types.UpdateStatus(status),
	})
	wantEnumErr(t, err, status, types.UpdateStatus(status).IsValid())

	_, err = setchargingprofile.NewConf(setchargingprofile.ConfFields{
		Status: types.ChargingProfileStatus(status),
	})
	wantEnumErr(
		t, err, status, types.ChargingProfileStatus(status).IsValid(),
	)

	_, err = triggermessage.NewConf(triggermessage.ConfFields{
		Status: types.TriggerMessageStatus(status),
	})
	wantEnumErr(
		t, err, status, types.TriggerMessageStatus(status).IsValid(),
	)
}
