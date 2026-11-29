package heartbeat_test

import (
	"strings"
	"testing"
	"time"

	"github.com/aasanchez/ocpp16messages/heartbeat"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
)

const (
	testValidCurrentTime = "2025-01-15T10:30:00Z"
	errFieldCurrentTime  = "currentTime"
	testNanoseconds      = 123456789
)

func TestConf_Valid(t *testing.T) {
	t.Parallel()

	conf, err := heartbeat.Conf(heartbeat.ConfInput{
		CurrentTime: testValidCurrentTime,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	expectedTime, _ := time.Parse(time.RFC3339, testValidCurrentTime)
	if !conf.CurrentTime.Value().Equal(expectedTime) {
		t.Errorf(
			testutil.ErrorMismatch,
			expectedTime,
			conf.CurrentTime.Value(),
		)
	}
}

func TestConf_EmptyCurrentTime(t *testing.T) {
	t.Parallel()

	_, err := heartbeat.Conf(heartbeat.ConfInput{CurrentTime: ""})
	if err == nil {
		t.Error("Conf() error = nil, want error for empty currentTime")
	}

	if !strings.Contains(err.Error(), errFieldCurrentTime) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldCurrentTime)
	}
}

func TestConf_InvalidCurrentTime(t *testing.T) {
	t.Parallel()

	_, err := heartbeat.Conf(heartbeat.ConfInput{CurrentTime: "not-a-date"})
	if err == nil {
		t.Error("Conf() error = nil, want error for invalid currentTime")
	}

	if !strings.Contains(err.Error(), errFieldCurrentTime) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldCurrentTime)
	}
}

// DateTime accepts any time zone offset and stores the value in UTC
// (sections 3.14 and 3.15).
func TestConf_CurrentTimeNormalizesToUTC(t *testing.T) {
	t.Parallel()

	conf, err := heartbeat.Conf(heartbeat.ConfInput{
		CurrentTime: "2025-01-15T12:30:00+02:00",
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	const want = "2025-01-15T10:30:00Z"
	if got := conf.CurrentTime.String(); got != want {
		t.Errorf("CurrentTime = %q, want %q", got, want)
	}
}

func TestConf_CurrentTimeWithNanoseconds(t *testing.T) {
	t.Parallel()

	conf, err := heartbeat.Conf(heartbeat.ConfInput{
		CurrentTime: "2025-01-15T10:30:00.123456789Z",
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	// Verify nanoseconds are preserved
	if conf.CurrentTime.Value().Nanosecond() != testNanoseconds {
		t.Errorf(
			"Conf() nanoseconds = %d, want %d",
			conf.CurrentTime.Value().Nanosecond(),
			testNanoseconds,
		)
	}
}
