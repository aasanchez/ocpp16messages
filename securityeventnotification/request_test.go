//go:build !functional && !integration

package securityeventnotification_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/securityeventnotification"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// tooLongType is one character more than the maximum length of type
	// (string[50]).
	tooLongType = 50 + 1
	// tooLongTechInfo is one character more than the maximum length of techInfo
	// (string[0..255]).
	tooLongTechInfo = 255 + 1
	// testTimestamp is a dateTime that the tests use.
	testTimestamp = "2025-01-02T15:00:00Z"
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() securityeventnotification.ReqFields {
	techInfo := "firmware 1.2.0"

	return securityeventnotification.ReqFields{
		Type:      "FirmwareUpdated",
		Timestamp: testutil.DateTime(testTimestamp),
		TechInfo:  &techInfo,
	}
}

// A change to a pointer or slice that the caller passed in, or that an
// accessor returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	want := validReqFields()

	msg, err := securityeventnotification.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.TechInfo = "changed"
	*msg.TechInfo() = "changed"

	fields = want

	if got := msg.Type(); got != fields.Type {
		t.Errorf(testutil.ErrorMismatchValue, fields.Type, got)
	}

	if got := msg.Timestamp(); got != fields.Timestamp {
		t.Errorf(testutil.ErrorMismatchValue, fields.Timestamp, got)
	}

	if got := msg.TechInfo(); got == nil || *got != *fields.TechInfo {
		t.Errorf(testutil.ErrorMismatchValue, *fields.TechInfo, got)
	}
}

func TestNewReq_WithoutOptionalFields(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.TechInfo = nil

	msg, err := securityeventnotification.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if msg.TechInfo() != nil {
		t.Errorf("NewReq() = %+v, want no optional field", msg)
	}
}

// NewReq reports every rule that the fields break.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.Type = strings.Repeat("A", tooLongType)
	longTechInfo := strings.Repeat("A", tooLongTechInfo)
	fields.TechInfo = &longTechInfo

	_, err := securityeventnotification.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "type", "techInfo",
	)
}

// TestNewReq_NotPrintableASCII checks the rule of OCPP 1.6 section 2.2 on
// type and techInfo. A line break is not printable ASCII.
func TestNewReq_NotPrintableASCII(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	techInfo := "{\"user\": \"é\"}"
	fields.Type = "FirmwareUpdated\n"
	fields.TechInfo = &techInfo

	_, err := securityeventnotification.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "type", "techInfo",
	)
}
