//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"testing"

	gici "github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// sampleHashCount is the number of certificates that
	// GetInstalledCertificateIds.conf reports.
	sampleHashCount = 10
)

func BenchmarkGetInstalledCertificateIdsConf_ManyHashes(b *testing.B) {
	b.ReportAllocs()

	hashData := make([]types.CertificateHashDataType, sampleHashCount)
	for index := range hashData {
		hashData[index] = testutil.CertificateHashData()
	}

	status := types.GetInstalledCertificateStatusEnumTypeAccepted
	fields := gici.ConfFields{
		Status:              status,
		CertificateHashData: hashData,
	}

	for b.Loop() {
		_, err := gici.NewConf(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
