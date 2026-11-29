package bootnotification_test

import (
	"errors"
	"strings"
	"testing"

	bn "github.com/aasanchez/ocpp16messages/bootnotification"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	types "github.com/aasanchez/ocpp16types"
)

const (
	statusAccepted = "Accepted"
	statusPending  = "Pending"
	statusRejected = "Rejected"
	validTime      = "2025-01-15T12:00:00Z"
	validInterval  = 300
	errStatus      = "status"
	errCurrentTime = "currentTime"
	errInterval    = "interval"
	zeroInterval   = 0
)

func TestConf_ValidAccepted(t *testing.T) {
	t.Parallel()

	conf, err := bn.Conf(bn.ConfInput{
		Status:      statusAccepted,
		CurrentTime: validTime,
		Interval:    validInterval,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status.String() != statusAccepted {
		t.Errorf(testutil.ErrorMismatch, statusAccepted, conf.Status.String())
	}
}

func TestConf_ValidPending(t *testing.T) {
	t.Parallel()

	conf, err := bn.Conf(bn.ConfInput{
		Status:      statusPending,
		CurrentTime: validTime,
		Interval:    validInterval,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status.String() != statusPending {
		t.Errorf(testutil.ErrorMismatch, statusPending, conf.Status.String())
	}
}

func TestConf_ValidRejected(t *testing.T) {
	t.Parallel()

	conf, err := bn.Conf(bn.ConfInput{
		Status:      statusRejected,
		CurrentTime: validTime,
		Interval:    validInterval,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Status.String() != statusRejected {
		t.Errorf(testutil.ErrorMismatch, statusRejected, conf.Status.String())
	}
}

func TestConf_InvalidStatus(t *testing.T) {
	t.Parallel()

	_, err := bn.Conf(bn.ConfInput{
		Status:      "Unknown",
		CurrentTime: validTime,
		Interval:    validInterval,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "invalid status")
	}

	if !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf("Conf() error = %v, want ErrInvalidValue", err)
	}
}

func TestConf_EmptyStatus(t *testing.T) {
	t.Parallel()

	_, err := bn.Conf(bn.ConfInput{
		Status:      "",
		CurrentTime: validTime,
		Interval:    validInterval,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "empty status")
	}

	if !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf("Conf() error = %v, want ErrInvalidValue", err)
	}
}

func TestConf_InvalidCurrentTime(t *testing.T) {
	t.Parallel()

	_, err := bn.Conf(bn.ConfInput{
		Status:      statusAccepted,
		CurrentTime: "not-a-date",
		Interval:    validInterval,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "invalid currentTime")
	}

	if !strings.Contains(err.Error(), errCurrentTime) {
		t.Errorf(testutil.ErrorWantContains, err, errCurrentTime)
	}
}

func TestConf_EmptyCurrentTime(t *testing.T) {
	t.Parallel()

	_, err := bn.Conf(bn.ConfInput{
		Status:      statusAccepted,
		CurrentTime: "",
		Interval:    validInterval,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "empty currentTime")
	}

	if !strings.Contains(err.Error(), errCurrentTime) {
		t.Errorf(testutil.ErrorWantContains, err, errCurrentTime)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestConf_NegativeIntervalAccepted(t *testing.T) {
	t.Parallel()

	_, err := bn.Conf(bn.ConfInput{
		Status:      statusAccepted,
		CurrentTime: validTime,
		Interval:    -1,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestConf_IntervalTooLarge(t *testing.T) {
	t.Parallel()

	_, err := bn.Conf(bn.ConfInput{
		Status:      statusAccepted,
		CurrentTime: validTime,
		Interval:    2147483648, // exceeds the Integer maximum (2147483647)
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "interval too large")
	}

	if !strings.Contains(err.Error(), errInterval) {
		t.Errorf(testutil.ErrorWantContains, err, errInterval)
	}
}

func TestConf_ZeroInterval(t *testing.T) {
	t.Parallel()

	conf, err := bn.Conf(bn.ConfInput{
		Status:      statusAccepted,
		CurrentTime: validTime,
		Interval:    0,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.Interval.Value() != zeroInterval {
		t.Errorf(
			"Conf() Interval = %d, want %d",
			conf.Interval.Value(),
			zeroInterval,
		)
	}
}

func TestConf_MultipleErrors(t *testing.T) {
	t.Parallel()

	_, err := bn.Conf(bn.ConfInput{
		Status:      "Invalid-Status",
		CurrentTime: "not-a-date",
		Interval:    testutil.Int32Overflow,
	})
	if err == nil {
		t.Error("Conf() error = nil, want multiple errors")
	}

	errStr := err.Error()

	if !strings.Contains(errStr, errStatus) {
		t.Errorf(testutil.ErrorWantContains, err, errStatus)
	}

	if !strings.Contains(errStr, errCurrentTime) {
		t.Errorf(testutil.ErrorWantContains, err, errCurrentTime)
	}

	if !strings.Contains(errStr, errInterval) {
		t.Errorf(testutil.ErrorWantContains, err, errInterval)
	}
}

// DateTime accepts any time zone offset and stores the value in UTC
// (sections 3.14 and 3.15).
func TestConf_CurrentTimeNormalizedToUTC(t *testing.T) {
	t.Parallel()

	conf, err := bn.Conf(bn.ConfInput{
		Status:      statusAccepted,
		CurrentTime: "2025-01-15T12:00:00+05:00",
		Interval:    validInterval,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	const want = "2025-01-15T07:00:00Z"
	if got := conf.CurrentTime.String(); got != want {
		t.Errorf("CurrentTime = %q, want %q", got, want)
	}
}
