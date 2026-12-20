//go:build !functional && !integration

package bootnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func BenchmarkBootNotificationConf(b *testing.B) {
	b.ReportAllocs()

	fields := bootnotification.ConfFields{
		CurrentTime: testutil.DateTime(sampleTimestamp),
		Interval:    testutil.Integer(sampleInterval),
		Status:      types.RegistrationStatusAccepted,
	}

	for b.Loop() {
		_, err := bootnotification.NewConf(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
	// sampleInterval is a heartbeat interval in seconds.
	sampleInterval = 300
)
