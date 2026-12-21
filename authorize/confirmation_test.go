//go:build !functional && !integration

package authorize_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testExpiryDate  = "2025-12-31T23:59:59Z"
	testParentIdTag = "PARENT-1"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	expiryDate := testExpiryDate
	parentIdTag := testParentIdTag
	info := testutil.IdTagInfo(testutil.IdTagInfoInput{
		Status:      "Accepted",
		ExpiryDate:  &expiryDate,
		ParentIdTag: &parentIdTag,
	})

	conf, err := authorize.NewConf(authorize.ConfFields{IdTagInfo: info})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	got := conf.IdTagInfo()
	if got.Status() != types.AuthorizationStatusAccepted {
		t.Errorf(testutil.ErrorMismatch, "Accepted", got.Status())
	}

	if got.ExpiryDate().String() != testExpiryDate {
		t.Errorf(testutil.ErrorMismatch, testExpiryDate, got.ExpiryDate())
	}

	if got.ParentIdTag().String() != testParentIdTag {
		t.Errorf(testutil.ErrorMismatch, testParentIdTag, got.ParentIdTag())
	}
}

func TestNewConf_ZeroIdTagInfo(t *testing.T) {
	t.Parallel()

	_, err := authorize.NewConf(authorize.ConfFields{
		IdTagInfo: types.IdTagInfo{},
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "idTagInfo.status")
}
