//go:build !functional && !integration

package datatransfer_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testVendorId  = "com.example.vendor"
	testMessageId = "GetConfig"
	testData      = "payload"
	testChanged   = "changed"
)

func TestNewReq(t *testing.T) {
	t.Parallel()

	messageId := testutil.CiString50(testMessageId)
	data := testData

	req := datatransfer.NewReq(datatransfer.ReqFields{
		VendorId:  testutil.CiString255(testVendorId),
		MessageId: &messageId,
		Data:      &data,
	})

	if got := req.VendorId().String(); got != testVendorId {
		t.Errorf(testutil.ErrorMismatch, testVendorId, got)
	}

	if got := req.MessageId().String(); got != testMessageId {
		t.Errorf(testutil.ErrorMismatch, testMessageId, got)
	}

	if got := *req.Data(); got != testData {
		t.Errorf(testutil.ErrorMismatch, testData, got)
	}
}

func TestNewReq_Optional(t *testing.T) {
	t.Parallel()

	req := datatransfer.NewReq(datatransfer.ReqFields{
		VendorId:  testutil.CiString255(testVendorId),
		MessageId: nil,
		Data:      nil,
	})

	if req.MessageId() != nil {
		t.Errorf("MessageId() = %v, want nil", req.MessageId())
	}

	if req.Data() != nil {
		t.Errorf("Data() = %v, want nil", *req.Data())
	}
}

// A change to a field the caller passed in, or to a value an accessor
// returned, does not change the message.
func TestNewReq_Immutable(t *testing.T) {
	t.Parallel()

	messageId := testutil.CiString50(testMessageId)
	data := testData
	fields := datatransfer.ReqFields{
		VendorId:  testutil.CiString255(testVendorId),
		MessageId: &messageId,
		Data:      &data,
	}

	req := datatransfer.NewReq(fields)

	*fields.MessageId = testutil.CiString50(testChanged)
	*fields.Data = testChanged
	*req.MessageId() = types.CiString50Type{}
	*req.Data() = testChanged

	if got := req.MessageId().String(); got != testMessageId {
		t.Errorf(testutil.ErrorMismatch, testMessageId, got)
	}

	if got := *req.Data(); got != testData {
		t.Errorf(testutil.ErrorMismatch, testData, got)
	}
}
