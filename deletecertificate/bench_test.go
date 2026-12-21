//go:build !functional && !integration

package deletecertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

func BenchmarkDeleteCertificateReq(b *testing.B) {
	b.ReportAllocs()

	fields := deletecertificate.ReqFields{
		CertificateHashData: testutil.CertificateHashData(),
	}

	for b.Loop() {
		_, err := deletecertificate.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
