//go:build !functional && !integration

package statusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testInfo      = "info"
	testTimestamp = "2025-01-02T15:00:00Z"
	testVendorId  = "com.example"
	testVendorErr = "E42"
	testChanged   = "changed"
	connectorZero = 0
	connectorOne  = 1
	negative      = -1
)

func fullReqFields(connectorId int) statusnotification.ReqFields {
	info := testutil.CiString50(testInfo)
	timestamp := testutil.DateTime(testTimestamp)
	vendorId := testutil.CiString255(testVendorId)
	vendorErr := testutil.CiString50(testVendorErr)

	return statusnotification.ReqFields{
		ConnectorId:     testutil.Integer(connectorId),
		ErrorCode:       types.ChargePointErrorCodeOtherError,
		Info:            &info,
		Status:          types.ChargePointStatusFaulted,
		Timestamp:       &timestamp,
		VendorId:        &vendorId,
		VendorErrorCode: &vendorErr,
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	req, err := statusnotification.NewReq(fullReqFields(connectorZero))
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	got := []string{
		req.ConnectorId().String(), string(req.ErrorCode()),
		req.Info().String(), string(req.Status()),
		req.Timestamp().String(), req.VendorId().String(),
		req.VendorErrorCode().String(),
	}
	want := []string{
		"0", "OtherError", testInfo, "Faulted",
		testTimestamp, testVendorId, testVendorErr,
	}

	for index := range want {
		if got[index] != want[index] {
			t.Errorf(testutil.ErrorMismatch, want[index], got[index])
		}
	}
}

func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := fullReqFields(negative)
	fields.ErrorCode = "Unknown"
	fields.Status = ""

	_, err := statusnotification.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "connectorId", "errorCode", "status",
	)
	testutil.AssertFields(
		t, err, types.ErrEmptyValue, "connectorId", "errorCode", "status",
	)
}

// A change to a field the caller passed in, or to a value an accessor
// returned, does not change the message.
func TestNewReq_Immutable(t *testing.T) {
	t.Parallel()

	fields := fullReqFields(connectorOne)

	req, err := statusnotification.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.Info = testutil.CiString50(testChanged)
	*req.VendorId() = testutil.CiString255(testChanged)

	if got := req.Info().String(); got != testInfo {
		t.Errorf(testutil.ErrorMismatch, testInfo, got)
	}

	if got := req.VendorId().String(); got != testVendorId {
		t.Errorf(testutil.ErrorMismatch, testVendorId, got)
	}
}
