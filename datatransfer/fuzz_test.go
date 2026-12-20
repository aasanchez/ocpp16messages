//go:build !functional && !integration

package datatransfer_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func FuzzDataTransferConf(f *testing.F) {
	f.Add("Accepted")
	f.Add("")
	f.Add("UnknownVendor")

	f.Fuzz(func(t *testing.T, status string) {
		_, err := datatransfer.NewConf(datatransfer.ConfFields{
			Status: types.DataTransferStatus(status),
			Data:   nil,
		})

		testutil.WantEnumErr(
			t, err, status, types.DataTransferStatus(status).IsValid(),
		)
	})
}
