//go:build !functional && !integration

package securityeventnotification_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/securityeventnotification"
)

const (
	// fuzzMaxType is the length of type (string[50]).
	fuzzMaxType = 50
	// fuzzSeedLength is one more than the length of type.
	fuzzSeedLength = fuzzMaxType + 1
	// fuzzTimestamp is the timestamp of the fuzzed messages.
	fuzzTimestamp = "2025-01-02T15:00:00Z"
)

// FuzzSecurityEventNotificationReq fuzzes type and techInfo: the
// constructor accepts a value of at most 50 characters that is printable
// ASCII (OCPP 1.6 section 2.2). techInfo (string[0..255]) holds every
// value that type holds.
func FuzzSecurityEventNotificationReq(f *testing.F) {
	f.Add("")
	f.Add("FirmwareUpdated")
	f.Add("tab\there")
	f.Add(strings.Repeat("A", fuzzSeedLength))

	f.Fuzz(func(t *testing.T, value string) {
		_, err := securityeventnotification.NewReq(
			securityeventnotification.ReqFields{
				Type:      value,
				Timestamp: testutil.DateTime(fuzzTimestamp),
				TechInfo:  &value,
			},
		)

		count := utf8.RuneCountInString(value)
		printable := testutil.IsText(value, "")

		if (err == nil) != (printable && count <= fuzzMaxType) {
			t.Fatalf("type and techInfo %q: error = %v", value, err)
		}
	})
}
