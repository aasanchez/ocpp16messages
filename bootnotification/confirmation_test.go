//go:build !functional && !integration

package bootnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testCurrentTime  = "2025-01-02T15:00:00Z"
	testInterval     = 300
	negativeInterval = -1
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	conf, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: testutil.DateTime(testCurrentTime),
		Interval:    testutil.Integer(testInterval),
		Status:      types.RegistrationStatusPending,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if got := conf.CurrentTime().String(); got != testCurrentTime {
		t.Errorf(testutil.ErrorMismatch, testCurrentTime, got)
	}

	if got := conf.Interval().Value(); got != testInterval {
		t.Errorf(testutil.ErrorMismatchValue, testInterval, got)
	}

	if conf.Status() != types.RegistrationStatusPending {
		t.Errorf(testutil.ErrorMismatch, "Pending", conf.Status())
	}
}

// The spec gives interval no bound, so NewConf accepts a negative value.
func TestNewConf_NegativeInterval(t *testing.T) {
	t.Parallel()

	_, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: testutil.DateTime(testCurrentTime),
		Interval:    testutil.Integer(negativeInterval),
		Status:      types.RegistrationStatusRejected,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestNewConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: types.DateTime{},
		Interval:    types.Integer{},
		Status:      "",
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "status")
}

func TestNewConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: testutil.DateTime(testCurrentTime),
		Interval:    testutil.Integer(testInterval),
		Status:      "Unknown",
	})

	testutil.AssertFields(t, err, types.ErrInvalidValue, "status")
}
