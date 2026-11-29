package remotestoptransaction_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
	rst "github.com/aasanchez/ocpp16messages/v2/remotestoptransaction"
)

const (
	testTransactionIdValid = 12345
	testTransactionIdZero  = 0
	testTransactionIdMax   = 2147483647
	testTransactionIdOver  = 2147483648
	testTransactionIdNeg   = -1
	errTransactionId       = "transactionId"
)

func TestReq_Valid(t *testing.T) {
	t.Parallel()

	req, err := rst.Req(rst.ReqInput{TransactionId: testTransactionIdValid})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.TransactionId.Value() != uint32(testTransactionIdValid) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			uint32(testTransactionIdValid),
			req.TransactionId.Value(),
		)
	}
}

func TestReq_Valid_Zero(t *testing.T) {
	t.Parallel()

	req, err := rst.Req(rst.ReqInput{TransactionId: testTransactionIdZero})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.TransactionId.Value() != uint32(testTransactionIdZero) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			uint32(testTransactionIdZero),
			req.TransactionId.Value(),
		)
	}
}

func TestReq_Valid_Max(t *testing.T) {
	t.Parallel()

	req, err := rst.Req(rst.ReqInput{TransactionId: testTransactionIdMax})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.TransactionId.Value() != uint32(testTransactionIdMax) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			uint32(testTransactionIdMax),
			req.TransactionId.Value(),
		)
	}
}

func TestReq_TransactionIdNegative(t *testing.T) {
	t.Parallel()

	_, err := rst.Req(rst.ReqInput{TransactionId: testTransactionIdNeg})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "negative transactionId")
	}

	if !strings.Contains(err.Error(), errTransactionId) {
		t.Errorf(testutil.ErrorWantContains, err, errTransactionId)
	}
}

func TestReq_TransactionIdExceedsMax(t *testing.T) {
	t.Parallel()

	_, err := rst.Req(rst.ReqInput{TransactionId: testTransactionIdOver})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "transactionId exceeds max")
	}

	if !strings.Contains(err.Error(), errTransactionId) {
		t.Errorf(testutil.ErrorWantContains, err, errTransactionId)
	}
}
