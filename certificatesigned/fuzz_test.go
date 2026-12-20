//go:build !functional && !integration

package certificatesigned_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzCertificateSignedConf fuzzes status of CertificateSigned.conf: the
// constructor accepts exactly the values of CertificateSignedStatusEnumType.
func FuzzCertificateSignedConf(f *testing.F) {
	f.Add(string(types.CertificateSignedStatusEnumTypeAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := certificatesigned.NewConf(certificatesigned.ConfFields{
			Status: types.CertificateSignedStatusEnumType(value),
		})

		valid := types.CertificateSignedStatusEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}

const (
	// fuzzMaxPEM is the length of certificateChain (string[0..10000]).
	fuzzMaxPEM = 10000
	// fuzzSeedLength is one more than the length of certificateChain.
	fuzzSeedLength = fuzzMaxPEM + 1
)

// FuzzCertificateSignedReq fuzzes certificateChain: the constructor accepts a
// value of at most 10000 characters that is printable ASCII, CR or LF (OCPP 1.6
// section 2.2, A00.FR.507).
func FuzzCertificateSignedReq(f *testing.F) {
	f.Add("")
	f.Add("-----BEGIN-----\r\nMIIB\n")
	f.Add("tab\there")
	f.Add(strings.Repeat("A", fuzzSeedLength))

	f.Fuzz(func(t *testing.T, value string) {
		_, err := certificatesigned.NewReq(certificatesigned.ReqFields{
			CertificateChain: value,
		})

		count := utf8.RuneCountInString(value)
		pem := testutil.IsText(value, testutil.PEMLineBreaks)

		if (err == nil) != (pem && count <= fuzzMaxPEM) {
			t.Fatalf("certificateChain: error = %v", err)
		}
	})
}
