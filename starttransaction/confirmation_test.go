//go:build !functional && !integration

package starttransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	types "github.com/evcorehq/ocpp16types"
)

// Errata v4.0, item 3.54: negative numbers and zero are possible
// transactionIds.
func TestNewConf(t *testing.T) {
	t.Parallel()

	conf, err := starttransaction.NewConf(starttransaction.ConfFields{
		IdTagInfo: testutil.IdTagInfo(testutil.IdTagInfoInput{
			Status:      "Blocked",
			ExpiryDate:  nil,
			ParentIdTag: nil,
		}),
		TransactionId: testutil.Integer(negative),
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if conf.IdTagInfo().Status() != types.AuthorizationStatusBlocked {
		t.Errorf(testutil.ErrorMismatch, "Blocked", conf.IdTagInfo().Status())
	}

	if conf.TransactionId().Value() != negative {
		t.Errorf(
			testutil.ErrorMismatchValue, negative, conf.TransactionId().Value(),
		)
	}
}

func TestNewConf_ZeroIdTagInfo(t *testing.T) {
	t.Parallel()

	_, err := starttransaction.NewConf(starttransaction.ConfFields{
		IdTagInfo:     types.IdTagInfo{},
		TransactionId: types.Integer{},
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "idTagInfo.status")
}
