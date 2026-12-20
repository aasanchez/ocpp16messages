//go:build !functional && !integration

package authorize_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

func BenchmarkAuthorizeConf(b *testing.B) {
	b.ReportAllocs()

	expiry := sampleTimestamp
	parent := "PARENT-1"
	fields := authorize.ConfFields{
		IdTagInfo: testutil.IdTagInfo(testutil.IdTagInfoInput{
			Status:      "Accepted",
			ExpiryDate:  &expiry,
			ParentIdTag: &parent,
		}),
	}

	for b.Loop() {
		_, err := authorize.NewConf(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
)
