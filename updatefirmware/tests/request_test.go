package updatefirmware_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/internal/testutil"
	uf "github.com/aasanchez/ocpp16messages/updatefirmware"
)

const (
	errLocation      = "location"
	errRetrieveDate  = "retrieveDate"
	errRetries       = "retries"
	errRetryInterval = "retryInterval"

	valueZero       = 0
	valueThree      = 3
	valueSixty      = 60
	valueNegative   = -1
	valueExceedsMax = 2147483648

	validLocationValue     = "https://example.com/firmware/v1.2.3.bin"
	validRetrieveDateValue = "2025-01-15T10:00:00Z"
	invalidDateTimeValue   = "invalid-datetime"

	retriesNotNil       = "Retries should not be nil"
	retryIntervalNotNil = "RetryInterval should not be nil"
)

func TestReq_Valid_RequiredFieldsOnly(t *testing.T) {
	t.Parallel()

	req, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  validRetrieveDateValue,
		Retries:       nil,
		RetryInterval: nil,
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
}

func TestReq_Valid_WithRetries(t *testing.T) {
	t.Parallel()

	req, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  validRetrieveDateValue,
		Retries:       new(valueThree),
		RetryInterval: nil,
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

	req, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  validRetrieveDateValue,
		Retries:       new(valueZero),
		RetryInterval: nil,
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

	req, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  validRetrieveDateValue,
		Retries:       nil,
		RetryInterval: new(valueSixty),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.RetryInterval == nil {
		t.Fatal(retryIntervalNotNil)
	}

	if req.RetryInterval.Value() != valueSixty {
		t.Errorf(
			testutil.ErrorMismatchValue, valueSixty, req.RetryInterval.Value(),
		)
	}
}

func TestReq_Valid_WithAllFields(t *testing.T) {
	t.Parallel()

	req, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  validRetrieveDateValue,
		Retries:       new(valueThree),
		RetryInterval: new(valueSixty),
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
}

// The spec gives location the type anyURI. The message stores it as a
// CiString255Type, and an empty CiString is valid, so the message accepts it.
func TestReq_Valid_EmptyLocation(t *testing.T) {
	t.Parallel()

	_, err := uf.Req(uf.ReqInput{
		Location:      "",
		RetrieveDate:  validRetrieveDateValue,
		Retries:       nil,
		RetryInterval: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_Invalid_EmptyRetrieveDate(t *testing.T) {
	t.Parallel()

	_, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  "",
		Retries:       nil,
		RetryInterval: nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "empty RetrieveDate")
	}

	if !strings.Contains(err.Error(), errRetrieveDate) {
		t.Errorf(testutil.ErrorWantContains, err, errRetrieveDate)
	}
}

func TestReq_Invalid_InvalidRetrieveDate(t *testing.T) {
	t.Parallel()

	_, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  invalidDateTimeValue,
		Retries:       nil,
		RetryInterval: nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "invalid RetrieveDate")
	}

	if !strings.Contains(err.Error(), errRetrieveDate) {
		t.Errorf(testutil.ErrorWantContains, err, errRetrieveDate)
	}
}

// The spec gives this field the type integer with no other rule, so a
// negative value is valid.
func TestReq_Valid_NegativeRetries(t *testing.T) {
	t.Parallel()

	_, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  validRetrieveDateValue,
		Retries:       new(valueNegative),
		RetryInterval: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_Invalid_RetriesExceedsMax(t *testing.T) {
	t.Parallel()

	_, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  validRetrieveDateValue,
		Retries:       new(valueExceedsMax),
		RetryInterval: nil,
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

	_, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  validRetrieveDateValue,
		Retries:       nil,
		RetryInterval: new(valueNegative),
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_Invalid_RetryIntervalExceedsMax(t *testing.T) {
	t.Parallel()

	_, err := uf.Req(uf.ReqInput{
		Location:      validLocationValue,
		RetrieveDate:  validRetrieveDateValue,
		Retries:       nil,
		RetryInterval: new(valueExceedsMax),
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "RetryInterval exceeds max")
	}

	if !strings.Contains(err.Error(), errRetryInterval) {
		t.Errorf(testutil.ErrorWantContains, err, errRetryInterval)
	}
}

func TestReq_Invalid_MultipleErrors(t *testing.T) {
	t.Parallel()

	_, err := uf.Req(uf.ReqInput{
		Location:      testutil.NonPrintable,
		RetrieveDate:  invalidDateTimeValue,
		Retries:       new(testutil.Int32Overflow),
		RetryInterval: new(testutil.Int32Overflow),
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "multiple invalid fields")
	}

	if !strings.Contains(err.Error(), errLocation) {
		t.Errorf(testutil.ErrorWantContains, err, errLocation)
	}

	if !strings.Contains(err.Error(), errRetrieveDate) {
		t.Errorf(testutil.ErrorWantContains, err, errRetrieveDate)
	}

	if !strings.Contains(err.Error(), errRetries) {
		t.Errorf(testutil.ErrorWantContains, err, errRetries)
	}

	if !strings.Contains(err.Error(), errRetryInterval) {
		t.Errorf(testutil.ErrorWantContains, err, errRetryInterval)
	}
}
