package cancelreservation_test

import (
	"strings"
	"testing"

	cr "github.com/aasanchez/ocpp16messages/v2/cancelreservation"
	"github.com/aasanchez/ocpp16messages/v2/internal/testutil"
)

const (
	errReservationId = "reservationId"

	valueZero         = 0
	valuePositive     = 123
	valueMaxUint16    = 2147483647
	valueExceedsMax   = 2147483648
	valueNegative     = -1
	valueLargeNegativ = -65536
)

func TestReq_Valid_Zero(t *testing.T) {
	t.Parallel()

	req, err := cr.Req(cr.ReqInput{ReservationId: valueZero})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ReservationId.Value() != valueZero {
		t.Errorf(
			testutil.ErrorMismatchValue,
			valueZero,
			req.ReservationId.Value(),
		)
	}
}

func TestReq_Valid_PositiveValue(t *testing.T) {
	t.Parallel()

	req, err := cr.Req(cr.ReqInput{ReservationId: valuePositive})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ReservationId.Value() != valuePositive {
		t.Errorf(
			testutil.ErrorMismatchValue,
			valuePositive,
			req.ReservationId.Value(),
		)
	}
}

func TestReq_Valid_MaxValue(t *testing.T) {
	t.Parallel()

	req, err := cr.Req(cr.ReqInput{ReservationId: valueMaxUint16})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ReservationId.Value() != valueMaxUint16 {
		t.Errorf(
			testutil.ErrorMismatchValue,
			valueMaxUint16,
			req.ReservationId.Value(),
		)
	}
}

func TestReq_NegativeValue(t *testing.T) {
	t.Parallel()

	_, err := cr.Req(cr.ReqInput{ReservationId: valueNegative})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "negative reservation ID")
	}

	if !strings.Contains(err.Error(), errReservationId) {
		t.Errorf(testutil.ErrorWantContains, err, errReservationId)
	}
}

func TestReq_ExceedsMaxValue(t *testing.T) {
	t.Parallel()

	_, err := cr.Req(cr.ReqInput{ReservationId: valueExceedsMax})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "reservation ID exceeds max")
	}

	if !strings.Contains(err.Error(), errReservationId) {
		t.Errorf(testutil.ErrorWantContains, err, errReservationId)
	}
}

func TestReq_LargeNegativeValue(t *testing.T) {
	t.Parallel()

	_, err := cr.Req(cr.ReqInput{ReservationId: valueLargeNegativ})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "large negative reservation ID")
	}

	if !strings.Contains(err.Error(), errReservationId) {
		t.Errorf(testutil.ErrorWantContains, err, errReservationId)
	}
}
