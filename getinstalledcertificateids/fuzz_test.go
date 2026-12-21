//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzGetInstalledCertificateIdsReq fuzzes certificateType of
// GetInstalledCertificateIds.req: the constructor accepts exactly the values of
// CertificateUseEnumType.
func FuzzGetInstalledCertificateIdsReq(f *testing.F) {
	f.Add(string(types.CertificateUseEnumTypeCentralSystemRootCertificate))
	f.Add("")
	f.Add("centralsystemrootcertificate")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := getinstalledcertificateids.NewReq(
			getinstalledcertificateids.ReqFields{
				CertificateType: types.CertificateUseEnumType(value),
			},
		)

		valid := types.CertificateUseEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}

// FuzzGetInstalledCertificateIdsConf fuzzes status of
// GetInstalledCertificateIds.conf: the constructor accepts exactly the values
// of GetInstalledCertificateStatusEnumType.
func FuzzGetInstalledCertificateIdsConf(f *testing.F) {
	f.Add(string(types.GetInstalledCertificateStatusEnumTypeAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		status := types.GetInstalledCertificateStatusEnumType(value)

		_, err := getinstalledcertificateids.NewConf(
			getinstalledcertificateids.ConfFields{
				Status:              status,
				CertificateHashData: nil,
			},
		)

		testutil.WantEnumErr(t, err, value, status.IsValid())
	})
}
