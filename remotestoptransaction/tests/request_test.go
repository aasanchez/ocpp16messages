package remotestoptransaction_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	rst "github.com/aasanchez/ocpp16messages/remotestoptransaction"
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

	if req.TransactionId.Value() != int32(testTransactionIdValid) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			int32(testTransactionIdValid),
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

	if req.TransactionId.Value() != int32(testTransactionIdZero) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			int32(testTransactionIdZero),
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

	if req.TransactionId.Value() != int32(testTransactionIdMax) {
		t.Errorf(
			testutil.ErrorMismatchValue,
			int32(testTransactionIdMax),
			req.TransactionId.Value(),
		)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_TransactionIdNegativeAccepted(t *testing.T) {
	t.Parallel()

	_, err := rst.Req(rst.ReqInput{TransactionId: testTransactionIdNeg})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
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
