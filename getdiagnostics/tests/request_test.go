package getdiagnostics_test

import (
	"strings"
	"testing"

	gd "github.com/aasanchez/ocpp16messages/getdiagnostics"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
)

const (
	errLocation      = "location"
	errRetries       = "retries"
	errRetryInterval = "retryInterval"
	errStartTime     = "startTime"
	errStopTime      = "stopTime"

	valueZero       = 0
	valueThree      = 3
	valueSixty      = 60
	valueNegative   = -1
	valueExceedsMax = 2147483648

	validLocationValue  = "https://example.com/diagnostics"
	validStartTimeValue = "2025-01-01T00:00:00Z"
	validStopTimeValue  = "2025-01-02T00:00:00Z"
	invalidTimeValue    = "invalid-datetime"

	retriesNotNil       = "Retries should not be nil"
	retryIntervalNotNil = "RetryInterval should not be nil"
	startTimeNotNil     = "StartTime should not be nil"
	stopTimeNotNil      = "StopTime should not be nil"
)

func TestReq_Valid_RequiredFieldsOnly(t *testing.T) {
	t.Parallel()

	req, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Location.Value() != validLocationValue {
		t.Errorf(
			testutil.ErrorMismatch,
			validLocationValue,
			req.Location.Value(),
		)
	}

	if req.Retries != nil {
		t.Errorf("Retries should be nil, got %v", req.Retries)
	}

	if req.RetryInterval != nil {
		t.Errorf("RetryInterval should be nil, got %v", req.RetryInterval)
	}

	if req.StartTime != nil {
		t.Errorf("StartTime should be nil, got %v", req.StartTime)
	}

	if req.StopTime != nil {
		t.Errorf("StopTime should be nil, got %v", req.StopTime)
	}
}

func TestReq_Valid_WithRetries(t *testing.T) {
	t.Parallel()

	req, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       new(valueThree),
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Retries == nil {
		t.Fatal(retriesNotNil)
	}

	if req.Retries.Value() != valueThree {
		t.Errorf(testutil.ErrorMismatchValue, valueThree, req.Retries.Value())
	}
}

func TestReq_Valid_WithRetriesZero(t *testing.T) {
	t.Parallel()

	req, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       new(valueZero),
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Retries == nil {
		t.Fatal(retriesNotNil)
	}

	if req.Retries.Value() != valueZero {
		t.Errorf(testutil.ErrorMismatchValue, valueZero, req.Retries.Value())
	}
}

func TestReq_Valid_WithRetryInterval(t *testing.T) {
	t.Parallel()

	req, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       nil,
		RetryInterval: new(valueSixty),
		StartTime:     nil,
		StopTime:      nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.RetryInterval == nil {
		t.Fatal(retryIntervalNotNil)
	}

	if req.RetryInterval.Value() != valueSixty {
		t.Errorf(
			testutil.ErrorMismatchValue,
			valueSixty,
			req.RetryInterval.Value(),
		)
	}
}

func TestReq_Valid_WithStartTime(t *testing.T) {
	t.Parallel()

	req, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     new(validStartTimeValue),
		StopTime:      nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.StartTime == nil {
		t.Fatal(startTimeNotNil)
	}
}

func TestReq_Valid_WithStopTime(t *testing.T) {
	t.Parallel()

	req, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      new(validStopTimeValue),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.StopTime == nil {
		t.Fatal(stopTimeNotNil)
	}
}

func TestReq_Valid_WithAllFields(t *testing.T) {
	t.Parallel()

	req, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       new(valueThree),
		RetryInterval: new(valueSixty),
		StartTime:     new(validStartTimeValue),
		StopTime:      new(validStopTimeValue),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Location.Value() != validLocationValue {
		t.Errorf(
			testutil.ErrorMismatch,
			validLocationValue,
			req.Location.Value(),
		)
	}

	if req.Retries == nil {
		t.Fatal(retriesNotNil)
	}

	if req.RetryInterval == nil {
		t.Fatal(retryIntervalNotNil)
	}

	if req.StartTime == nil {
		t.Fatal(startTimeNotNil)
	}

	if req.StopTime == nil {
		t.Fatal(stopTimeNotNil)
	}
}

// The spec gives location the type anyURI. The message stores it as a
// CiString255Type, and an empty CiString is valid, so the message accepts it.
func TestReq_Valid_EmptyLocation(t *testing.T) {
	t.Parallel()

	_, err := gd.Req(gd.ReqInput{
		Location:      "",
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_Valid_NegativeRetries(t *testing.T) {
	t.Parallel()

	_, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       new(valueNegative),
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_Invalid_RetriesExceedsMax(t *testing.T) {
	t.Parallel()

	_, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       new(valueExceedsMax),
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "Retries exceeds max")
	}

	if !strings.Contains(err.Error(), errRetries) {
		t.Errorf(testutil.ErrorWantContains, err, errRetries)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_Valid_NegativeRetryInterval(t *testing.T) {
	t.Parallel()

	_, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       nil,
		RetryInterval: new(valueNegative),
		StartTime:     nil,
		StopTime:      nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_Invalid_RetryIntervalExceedsMax(t *testing.T) {
	t.Parallel()

	_, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       nil,
		RetryInterval: new(valueExceedsMax),
		StartTime:     nil,
		StopTime:      nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "RetryInterval exceeds max")
	}

	if !strings.Contains(err.Error(), errRetryInterval) {
		t.Errorf(testutil.ErrorWantContains, err, errRetryInterval)
	}
}

func TestReq_Invalid_InvalidStartTime(t *testing.T) {
	t.Parallel()

	_, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     new(invalidTimeValue),
		StopTime:      nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "invalid StartTime")
	}

	if !strings.Contains(err.Error(), errStartTime) {
		t.Errorf(testutil.ErrorWantContains, err, errStartTime)
	}
}

func TestReq_Invalid_InvalidStopTime(t *testing.T) {
	t.Parallel()

	_, err := gd.Req(gd.ReqInput{
		Location:      validLocationValue,
		Retries:       nil,
		RetryInterval: nil,
		StartTime:     nil,
		StopTime:      new(invalidTimeValue),
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "invalid StopTime")
	}

	if !strings.Contains(err.Error(), errStopTime) {
		t.Errorf(testutil.ErrorWantContains, err, errStopTime)
	}
}

func TestReq_Invalid_MultipleErrors(t *testing.T) {
	t.Parallel()

	_, err := gd.Req(gd.ReqInput{
		Location:      testutil.NonPrintable,
		Retries:       new(testutil.Int32Overflow),
		RetryInterval: new(testutil.Int32Overflow),
		StartTime:     new(invalidTimeValue),
		StopTime:      new(invalidTimeValue),
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "multiple invalid fields")
	}

	if !strings.Contains(err.Error(), errLocation) {
		t.Errorf(testutil.ErrorWantContains, err, errLocation)
	}

	if !strings.Contains(err.Error(), errRetries) {
		t.Errorf(testutil.ErrorWantContains, err, errRetries)
	}

	if !strings.Contains(err.Error(), errRetryInterval) {
		t.Errorf(testutil.ErrorWantContains, err, errRetryInterval)
	}

	if !strings.Contains(err.Error(), errStartTime) {
		t.Errorf(testutil.ErrorWantContains, err, errStartTime)
	}

	if !strings.Contains(err.Error(), errStopTime) {
		t.Errorf(testutil.ErrorWantContains, err, errStopTime)
	}
}
