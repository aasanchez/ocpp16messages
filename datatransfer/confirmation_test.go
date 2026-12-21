//go:build !functional && !integration

package datatransfer_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	data := testData
	fields := datatransfer.ConfFields{
		Status: types.DataTransferStatusUnknownMessageId,
		Data:   &data,
	}

	conf, err := datatransfer.NewConf(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status() != types.DataTransferStatusUnknownMessageId {
		t.Errorf(testutil.ErrorMismatch, "UnknownMessageId", conf.Status())
	}

	*fields.Data = testChanged
	*conf.Data() = testChanged

	if got := *conf.Data(); got != testData {
		t.Errorf(testutil.ErrorMismatch, testData, got)
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := datatransfer.NewConf(datatransfer.ConfFields{
		Status: "",
		Data:   nil,
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := datatransfer.NewConf(datatransfer.ConfFields{
		Status: "Unknown",
		Data:   nil,
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
