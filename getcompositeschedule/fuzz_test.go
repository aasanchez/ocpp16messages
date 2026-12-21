//go:build !functional && !integration

package getcompositeschedule_test

import (
	"testing"

	gcs "github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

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

		testutil.WantEnumErr(t, err, unit, value.IsValid())
	})
}

// FuzzGetCompositeScheduleConf fuzzes status of GetCompositeSchedule.conf: the
// constructor accepts exactly the values of GetCompositeScheduleStatus.
func FuzzGetCompositeScheduleConf(f *testing.F) {
	f.Add(string(types.GetCompositeScheduleStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := gcs.NewConf(gcs.ConfFields{
			Status:           types.GetCompositeScheduleStatus(value),
			ConnectorId:      nil,
			ScheduleStart:    nil,
			ChargingSchedule: nil,
		})

		valid := types.GetCompositeScheduleStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
