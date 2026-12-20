//go:build !functional && !integration

package diagnosticsstatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzDiagnosticsStatusNotificationReq fuzzes status of
// DiagnosticsStatusNotification.req: the constructor accepts exactly the values
// of DiagnosticsStatus.
func FuzzDiagnosticsStatusNotificationReq(f *testing.F) {
	f.Add(string(types.DiagnosticsStatusUploaded))
	f.Add("")
	f.Add("uploaded")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := diagnosticsstatusnotification.NewReq(
			diagnosticsstatusnotification.ReqFields{
				Status: types.DiagnosticsStatus(value),
			},
		)

		valid := types.DiagnosticsStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
