//go:build !functional && !integration

package signcertificate_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/signcertificate"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzSignCertificateConf fuzzes status of SignCertificate.conf: the
// constructor accepts exactly the values of GenericStatusEnumType.
func FuzzSignCertificateConf(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := signcertificate.NewConf(signcertificate.ConfFields{
			Status: types.GenericStatusEnumType(value),
		})

		valid := types.GenericStatusEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}

const (
	// fuzzMaxPEM is the length of csr (string[0..5500]).
	fuzzMaxPEM = 5500
	// fuzzSeedLength is one more than the length of csr.
	fuzzSeedLength = fuzzMaxPEM + 1
)

// FuzzSignCertificateReq fuzzes csr: the constructor accepts a value of at
// most 5500 characters that is printable ASCII, CR or LF (OCPP 1.6
// section 2.2, A00.FR.507).
func FuzzSignCertificateReq(f *testing.F) {
	f.Add("")
	f.Add("-----BEGIN-----\r\nMIIB\n")
	f.Add("tab\there")
	f.Add(strings.Repeat("A", fuzzSeedLength))

	f.Fuzz(func(t *testing.T, value string) {
		_, err := signcertificate.NewReq(signcertificate.ReqFields{
			Csr: value,
		})

		count := utf8.RuneCountInString(value)
		pem := testutil.IsText(value, testutil.PEMLineBreaks)

		if (err == nil) != (pem && count <= fuzzMaxPEM) {
			t.Fatalf("csr: error = %v", err)
		}
	})
}
