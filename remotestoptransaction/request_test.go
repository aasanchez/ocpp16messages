//go:build !functional && !integration

package remotestoptransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
)

// The spec gives transactionId the type integer with no other rule, so a
// negative transactionId is valid (section 6.35).
const negative = -1

func TestNewReq(t *testing.T) {
	t.Parallel()

	req := remotestoptransaction.NewReq(remotestoptransaction.ReqFields{
		TransactionId: testutil.Integer(negative),
	})

	if got := req.TransactionId().Value(); got != negative {
		t.Errorf(testutil.ErrorMismatchValue, negative, got)
	}
}
