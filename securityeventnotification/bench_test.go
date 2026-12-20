//go:build !functional && !integration

package securityeventnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	sen "github.com/evcorehq/ocpp16messages/securityeventnotification"
)

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
)

func BenchmarkSecurityEventNotificationReq(b *testing.B) {
	b.ReportAllocs()

	techInfo := "firmware 1.2.0"
	fields := sen.ReqFields{
		Type:      sen.EventFirmwareUpdated,
		Timestamp: testutil.DateTime(sampleTimestamp),
		TechInfo:  &techInfo,
	}

	for b.Loop() {
		_, err := sen.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
