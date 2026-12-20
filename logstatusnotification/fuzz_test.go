//go:build !functional && !integration

package logstatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/logstatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzLogStatusNotificationReq fuzzes status of LogStatusNotification.req: the
// constructor accepts exactly the values of UploadLogStatusEnumType.
func FuzzLogStatusNotificationReq(f *testing.F) {
	f.Add(string(types.UploadLogStatusEnumTypeUploaded))
	f.Add("")
	f.Add("uploaded")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := logstatusnotification.NewReq(logstatusnotification.ReqFields{
			Status:    types.UploadLogStatusEnumType(value),
			RequestId: nil,
		})

		valid := types.UploadLogStatusEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
