//go:build !functional && !integration

package certificatesigned_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
)

const (
	// maxCertificateChain is the length of certificateChain
	// (string[0..10000]).
	maxCertificateChain = 10000
)

// BenchmarkCertificateSignedReq_MaxChain measures the length check of the
// longest certificateChain.
func BenchmarkCertificateSignedReq_MaxChain(b *testing.B) {
	b.ReportAllocs()

	fields := certificatesigned.ReqFields{
		CertificateChain: strings.Repeat("A", maxCertificateChain),
	}

	for b.Loop() {
		_, err := certificatesigned.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
