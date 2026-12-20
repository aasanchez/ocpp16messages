//go:build !functional && !integration

package stoptransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testIdTag         = "RFID-ABC123"
	testTimestamp     = "2025-01-15T10:30:00Z"
	testValue         = "50000"
	testChanged       = "changed"
	first             = 0
	negative          = -1
	testMeterStop     = 0
	testTransactionId = 1
)

func reqFields() stoptransaction.ReqFields {
	idTag := testutil.IdToken(testIdTag)
	reason := types.ReasonLocal

	return stoptransaction.ReqFields{
		IdTag:         &idTag,
		MeterStop:     testutil.Integer(negative),
		Timestamp:     testutil.DateTime(testTimestamp),
		TransactionId: testutil.Integer(negative),
		Reason:        &reason,
		TransactionData: []types.MeterValue{
			testutil.SimpleMeterValue(testTimestamp, testValue),
		},
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	req, err := stoptransaction.NewReq(reqFields())
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	got := []string{
		req.IdTag().String(), req.MeterStop().String(),
		req.Timestamp().String(), req.TransactionId().String(),
		string(*req.Reason()),
		req.TransactionData()[first].SampledValue()[first].Value(),
	}
	want := []string{testIdTag, "-1", testTimestamp, "-1", "Local", testValue}

	for index := range want {
		if got[index] != want[index] {
			t.Errorf(testutil.ErrorMismatch, want[index], got[index])
		}
	}
}

func TestNewReq_RequiredOnly(t *testing.T) {
	t.Parallel()

	req, err := stoptransaction.NewReq(stoptransaction.ReqFields{
		IdTag:           nil,
		MeterStop:       testutil.Integer(testMeterStop),
		Timestamp:       testutil.DateTime(testTimestamp),
		TransactionId:   testutil.Integer(testTransactionId),
		Reason:          nil,
		TransactionData: nil,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if req.IdTag() != nil || req.Reason() != nil ||
		req.TransactionData() != nil {
		t.Errorf("optional field set, want nil: %+v", req)
	}
}

func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := reqFields()
	*fields.Reason = "Unplugged"
	fields.TransactionData = append(fields.TransactionData, types.MeterValue{})

	_, err := stoptransaction.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue,
		"reason", "transactionData[1].sampledValue",
	)
}

func TestNewReq_ZeroTransactionData(t *testing.T) {
	t.Parallel()

	fields := reqFields()
	fields.TransactionData = []types.MeterValue{{}}

	_, err := stoptransaction.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrEmptyValue, "transactionData[0].sampledValue",
	)
}

// A change to a field the caller passed in, or to a value an accessor
// returned, does not change the message.
func TestNewReq_Immutable(t *testing.T) {
	t.Parallel()

	fields := reqFields()

	req, err := stoptransaction.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	changed := testutil.SimpleMeterValue(testTimestamp, testChanged)
	fields.TransactionData[first] = changed
	req.TransactionData()[first] = changed
	*fields.IdTag = testutil.IdToken(testChanged)
	*req.Reason() = types.ReasonOther

	got := req.TransactionData()[first].SampledValue()[first].Value()
	if got != testValue {
		t.Errorf(testutil.ErrorMismatch, testValue, got)
	}

	if got := req.IdTag().String(); got != testIdTag {
		t.Errorf(testutil.ErrorMismatch, testIdTag, got)
	}

	if *req.Reason() != types.ReasonLocal {
		t.Errorf(testutil.ErrorMismatch, "Local", *req.Reason())
	}
}
