//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzFirmwareStatusNotificationReq fuzzes status of
// FirmwareStatusNotification.req: the constructor accepts exactly the values of
// FirmwareStatus.
func FuzzFirmwareStatusNotificationReq(f *testing.F) {
	f.Add(string(types.FirmwareStatusDownloaded))
	f.Add("")
	f.Add("downloaded")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := firmwarestatusnotification.NewReq(
			firmwarestatusnotification.ReqFields{
				Status: types.FirmwareStatus(value),
			},
		)

		valid := types.FirmwareStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
