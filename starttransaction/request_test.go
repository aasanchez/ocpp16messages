//go:build !functional && !integration

package starttransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testIdTag         = "RFID-ABC123"
	testTimestamp     = "2025-01-02T15:00:00Z"
	testMeterStart    = 1000
	testReservationId = 7
	connectorOne      = 1
	connectorZero     = 0
	negative          = -1
)

func reqFields(connectorId int) starttransaction.ReqFields {
	reservationId := testutil.Integer(testReservationId)

	return starttransaction.ReqFields{
		ConnectorId:   testutil.Integer(connectorId),
		IdTag:         testutil.IdToken(testIdTag),
		MeterStart:    testutil.Integer(testMeterStart),
		ReservationId: &reservationId,
		Timestamp:     testutil.DateTime(testTimestamp),
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := reqFields(connectorOne)

	req, err := starttransaction.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.ReservationId = testutil.Integer(connectorZero)

	got := []string{
		req.ConnectorId().String(), req.IdTag().String(),
		req.MeterStart().String(), req.ReservationId().String(),
		req.Timestamp().String(),
	}
	want := []string{"1", testIdTag, "1000", "7", testTimestamp}

	for index := range want {
		if got[index] != want[index] {
			t.Errorf(testutil.ErrorMismatch, want[index], got[index])
		}
	}
}

// The spec gives meterStart and reservationId no bound, so NewReq accepts a
// negative value.
func TestNewReq_NegativeIntegers(t *testing.T) {
	t.Parallel()

	fields := reqFields(connectorOne)
	fields.MeterStart = testutil.Integer(negative)
	*fields.ReservationId = testutil.Integer(negative)

	_, err := starttransaction.NewReq(fields)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestNewReq_ConnectorIdNotAboveZero(t *testing.T) {
	t.Parallel()

	for _, connectorId := range []int{connectorZero, negative} {
		_, err := starttransaction.NewReq(reqFields(connectorId))

		testutil.AssertFields(t, err, types.ErrInvalidValue, "connectorId")
	}
}
