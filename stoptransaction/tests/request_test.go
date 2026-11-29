package stoptransaction_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	"github.com/aasanchez/ocpp16messages/stoptransaction"
	types "github.com/aasanchez/ocpp16types"
)

const (
	testValidIdTag          = "RFID-TAG-12345"
	testValidTimestamp      = "2025-01-15T10:30:00Z"
	testTransactionId12345  = 12345
	testMeterStop5000       = 5000
	testValueZero           = 0
	testValueNegativeOne    = -1
	testTxDataLenZero       = 0
	testExpectedTxDataLen   = 1
	errFieldTransactionId   = "transactionId"
	errFieldMeterStop       = "meterStop"
	errFieldTimestamp       = "timestamp"
	errFieldIdTag           = "idTag"
	errFieldReason          = "reason"
	errReqReasonNil         = "Req() Reason = nil, want non-nil"
	errReqIdTagNil          = "Req() IdTag = nil, want non-nil"
	errMsgExceedsMaxLen     = "maximum length of"
	errMsgWantExceedsMaxLen = "Req() error = %v, want 'maximum length of'"
	errMsgNonPrintable      = "only printable ASCII allowed"
	errMsgWantNonPrintable  = "Req() error = %v, want printable ASCII error"
	errMsgInvalidTxData     = "transactionData[0]"
)

func TestReq_Valid(t *testing.T) {
	t.Parallel()

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	expectedTransactionId := int32(testTransactionId12345)
	if req.TransactionId.Value() != expectedTransactionId {
		t.Errorf(
			testutil.ErrorMismatchValue,
			expectedTransactionId,
			req.TransactionId.Value(),
		)
	}

	expectedMeterStop := int32(testMeterStop5000)
	if req.MeterStop.Value() != expectedMeterStop {
		t.Errorf(
			testutil.ErrorMismatchValue,
			expectedMeterStop,
			req.MeterStop.Value(),
		)
	}
}

func TestReq_ValidWithIdTag(t *testing.T) {
	t.Parallel()

	idTag := testValidIdTag

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           &idTag,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.IdTag == nil {
		t.Error(errReqIdTagNil)
	}

	if req.IdTag.String() != testValidIdTag {
		t.Errorf(testutil.ErrorMismatch, testValidIdTag, req.IdTag.String())
	}
}

func TestReq_ValidWithReasonLocal(t *testing.T) {
	t.Parallel()

	reason := "Local"

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          &reason,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Reason == nil {
		t.Error(errReqReasonNil)
	}

	if req.Reason.String() != reason {
		t.Errorf(testutil.ErrorMismatch, reason, req.Reason.String())
	}
}

func TestReq_ValidWithReasonRemote(t *testing.T) {
	t.Parallel()

	reason := "Remote"

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          &reason,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Reason == nil {
		t.Error(errReqReasonNil)
	}

	if req.Reason.String() != reason {
		t.Errorf(testutil.ErrorMismatch, reason, req.Reason.String())
	}
}

func TestReq_ValidWithReasonEVDisconnected(t *testing.T) {
	t.Parallel()

	reason := "EVDisconnected"

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          &reason,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Reason == nil {
		t.Error(errReqReasonNil)
	}

	if req.Reason.String() != reason {
		t.Errorf(testutil.ErrorMismatch, reason, req.Reason.String())
	}
}

func TestReq_ValidWithTransactionData(t *testing.T) {
	t.Parallel()

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId: testTransactionId12345,
		IdTag:         nil,
		MeterStop:     testMeterStop5000,
		Timestamp:     testValidTimestamp,
		Reason:        nil,
		TransactionData: testutil.MeterValues([]testutil.MeterValueInput{
			{
				Timestamp: testValidTimestamp,
				SampledValue: []testutil.SampledValueInput{
					{
						Value:     "5000",
						Context:   nil,
						Format:    nil,
						Measurand: nil,
						Phase:     nil,
						Location:  nil,
						Unit:      nil,
					},
				},
			},
		}),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if len(req.TransactionData) != testExpectedTxDataLen {
		t.Errorf(
			testutil.ErrorMismatchValue,
			testExpectedTxDataLen,
			len(req.TransactionData),
		)
	}
}

func TestReq_ValidWithEmptyTransactionData(t *testing.T) {
	t.Parallel()

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: testutil.MeterValues([]testutil.MeterValueInput{}),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.TransactionData == nil {
		t.Error("TransactionData = nil, want empty slice")
	}

	if len(req.TransactionData) != testTxDataLenZero {
		t.Errorf(
			testutil.ErrorMismatchValue,
			testTxDataLenZero,
			len(req.TransactionData),
		)
	}
}

func TestReq_TransactionIdZero(t *testing.T) {
	t.Parallel()

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testValueZero,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.TransactionId.Value() != testValueZero {
		t.Errorf(
			testutil.ErrorMismatchValue,
			testValueZero,
			req.TransactionId.Value(),
		)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_TransactionIdNegativeAccepted(t *testing.T) {
	t.Parallel()

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testValueNegativeOne,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_MeterStopZero(t *testing.T) {
	t.Parallel()

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testValueZero,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.MeterStop.Value() != testValueZero {
		t.Errorf(
			testutil.ErrorMismatchValue,
			testValueZero,
			req.MeterStop.Value(),
		)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_MeterStopNegativeAccepted(t *testing.T) {
	t.Parallel()

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testValueNegativeOne,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_InvalidTimestamp(t *testing.T) {
	t.Parallel()

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       "not-a-timestamp",
		Reason:          nil,
		TransactionData: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for invalid timestamp")
	}

	if !strings.Contains(err.Error(), errFieldTimestamp) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldTimestamp)
	}
}

func TestReq_EmptyTimestamp(t *testing.T) {
	t.Parallel()

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       "",
		Reason:          nil,
		TransactionData: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for empty timestamp")
	}

	if !strings.Contains(err.Error(), errFieldTimestamp) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldTimestamp)
	}
}

// An empty CiString is a valid value (sections 7.15 to 7.19 and errata
// v4.0 items 3.58 to 3.62), so the message accepts it.
func TestReq_EmptyIdTagAccepted(t *testing.T) {
	t.Parallel()

	emptyTag := ""

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           &emptyTag,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_IdTagTooLong(t *testing.T) {
	t.Parallel()

	longTag := "RFID-ABC123456789012345" // 23 chars, max is 20

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           &longTag,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for IdTag too long")
	}

	if !strings.Contains(err.Error(), errMsgExceedsMaxLen) {
		t.Errorf(errMsgWantExceedsMaxLen, err)
	}
}

func TestReq_IdTagInvalidCharacters(t *testing.T) {
	t.Parallel()

	invalidTag := "RFID\x00ABC"

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           &invalidTag,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for non-printable chars")
	}

	if !strings.Contains(err.Error(), errMsgNonPrintable) {
		t.Errorf(errMsgWantNonPrintable, err)
	}
}

func TestReq_InvalidReason(t *testing.T) {
	t.Parallel()

	invalidReason := "InvalidReason"

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          &invalidReason,
		TransactionData: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for invalid reason")
	}

	if !strings.Contains(err.Error(), errFieldReason) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldReason)
	}

	if !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf(testutil.ErrorWrapping, err, types.ErrInvalidValue)
	}
}

// The zero value of types.MeterValue has no timestamp and no sampledValue,
// so the message rejects it.
func TestReq_InvalidTransactionData(t *testing.T) {
	t.Parallel()

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           nil,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          nil,
		TransactionData: []types.MeterValue{{}},
	})
	if err == nil {
		t.Fatal("Req() error = nil, want error for invalid transactionData")
	}

	if !strings.Contains(err.Error(), errMsgInvalidTxData) {
		t.Errorf(testutil.ErrorWantContains, err, errMsgInvalidTxData)
	}
}

func TestReq_MultipleErrors(t *testing.T) {
	t.Parallel()

	invalidTag := testutil.NonPrintable
	invalidReason := "BadReason"

	_, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testutil.Int32Overflow,
		IdTag:           &invalidTag,
		MeterStop:       testutil.Int32Overflow,
		Timestamp:       "invalid",
		Reason:          &invalidReason,
		TransactionData: nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want error for multiple invalid fields")
	}

	errStr := err.Error()

	if !strings.Contains(errStr, errFieldTransactionId) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldTransactionId)
	}

	if !strings.Contains(errStr, errFieldIdTag) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldIdTag)
	}

	if !strings.Contains(errStr, errFieldMeterStop) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldMeterStop)
	}

	if !strings.Contains(errStr, errFieldTimestamp) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldTimestamp)
	}

	if !strings.Contains(errStr, errFieldReason) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldReason)
	}
}

func TestReq_Complete(t *testing.T) {
	t.Parallel()

	idTag := testValidIdTag
	reason := "Local"

	req, err := stoptransaction.Req(stoptransaction.ReqInput{
		TransactionId:   testTransactionId12345,
		IdTag:           &idTag,
		MeterStop:       testMeterStop5000,
		Timestamp:       testValidTimestamp,
		Reason:          &reason,
		TransactionData: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	expectedTxId := int32(testTransactionId12345)
	if req.TransactionId.Value() != expectedTxId {
		t.Errorf(
			testutil.ErrorMismatchValue,
			expectedTxId,
			req.TransactionId.Value(),
		)
	}

	if req.IdTag == nil {
		t.Error(errReqIdTagNil)
	}

	expectedMeterStop := int32(testMeterStop5000)
	if req.MeterStop.Value() != expectedMeterStop {
		t.Errorf(
			testutil.ErrorMismatchValue,
			expectedMeterStop,
			req.MeterStop.Value(),
		)
	}

	if req.Reason == nil {
		t.Error(errReqReasonNil)
	}
}
