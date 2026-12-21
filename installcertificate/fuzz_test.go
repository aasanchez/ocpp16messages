//go:build !functional && !integration

package installcertificate_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzInstallCertificateConf fuzzes status of InstallCertificate.conf: the
// constructor accepts exactly the values of CertificateStatusEnumType.
func FuzzInstallCertificateConf(f *testing.F) {
	f.Add(string(types.CertificateStatusEnumTypeAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := installcertificate.NewConf(installcertificate.ConfFields{
			Status: types.CertificateStatusEnumType(value),
		})

		valid := types.CertificateStatusEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}

const (
	// fuzzMaxPEM is the length of certificate (string[0..5500]).
	fuzzMaxPEM = 5500
	// fuzzSeedLength is one more than the length of certificate.
	fuzzSeedLength = fuzzMaxPEM + 1
)

// FuzzInstallCertificateReq fuzzes certificate: the constructor accepts a value
// of at most 5500 characters that is printable ASCII, CR or LF (OCPP 1.6
// section 2.2, A00.FR.507).
func FuzzInstallCertificateReq(f *testing.F) {
	f.Add("")
	f.Add("-----BEGIN-----\r\nMIIB\n")
	f.Add("tab\there")
	f.Add(strings.Repeat("A", fuzzSeedLength))

	rootCertificate := types.CertificateUseEnumTypeManufacturerRootCertificate

	f.Fuzz(func(t *testing.T, value string) {
		_, err := installcertificate.NewReq(installcertificate.ReqFields{
			CertificateType: rootCertificate,
			Certificate:     value,
		})

		count := utf8.RuneCountInString(value)
		pem := testutil.IsText(value, testutil.PEMLineBreaks)

		if (err == nil) != (pem && count <= fuzzMaxPEM) {
			t.Fatalf("certificate: error = %v", err)
		}
	})
}
