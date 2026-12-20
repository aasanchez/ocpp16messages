//go:build !functional && !integration

package signedfirmwarestatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzSignedFirmwareStatusNotificationReq fuzzes status of
// SignedFirmwareStatusNotification.req: the constructor accepts exactly the
// values of FirmwareStatusEnumType.
func FuzzSignedFirmwareStatusNotificationReq(f *testing.F) {
	f.Add(string(types.FirmwareStatusEnumTypeDownloaded))
	f.Add("")
	f.Add("downloaded")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := signedfirmwarestatusnotification.NewReq(
			signedfirmwarestatusnotification.ReqFields{
				Status:    types.FirmwareStatusEnumType(value),
				RequestId: nil,
			},
		)

		valid := types.FirmwareStatusEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
