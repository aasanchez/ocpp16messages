//go:build !functional && !integration

package deletecertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzDeleteCertificateConf fuzzes status of DeleteCertificate.conf: the
// constructor accepts exactly the values of DeleteCertificateStatusEnumType.
func FuzzDeleteCertificateConf(f *testing.F) {
	f.Add(string(types.DeleteCertificateStatusEnumTypeAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := deletecertificate.NewConf(deletecertificate.ConfFields{
			Status: types.DeleteCertificateStatusEnumType(value),
		})

		valid := types.DeleteCertificateStatusEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
