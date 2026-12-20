//go:build !functional && !integration

package stoptransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	expiryDate := testTimestamp
	info := testutil.IdTagInfo(testutil.IdTagInfoInput{
		Status:      "Accepted",
		ExpiryDate:  &expiryDate,
		ParentIdTag: nil,
	})

	conf, err := stoptransaction.NewConf(stoptransaction.ConfFields{
		IdTagInfo: &info,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := conf.IdTagInfo().ExpiryDate().String(); got != testTimestamp {
		t.Errorf(testutil.ErrorMismatch, testTimestamp, got)
	}
}

func TestNewConf_NoIdTagInfo(t *testing.T) {
	t.Parallel()

	conf, err := stoptransaction.NewConf(stoptransaction.ConfFields{
		IdTagInfo: nil,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if conf.IdTagInfo() != nil {
		t.Errorf("IdTagInfo() = %v, want nil", conf.IdTagInfo())
	}
}

func TestNewConf_ZeroIdTagInfo(t *testing.T) {
	t.Parallel()

	_, err := stoptransaction.NewConf(stoptransaction.ConfFields{
		IdTagInfo: &types.IdTagInfo{},
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "idTagInfo.status")
}
