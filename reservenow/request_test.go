//go:build !functional && !integration

package reservenow_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/reservenow"
	types "github.com/evcorehq/ocpp16types"
)

const (
	anyConnector      = 0
	negative          = -1
	testExpiryDate    = "2025-01-02T16:00:00Z"
	testIdTag         = "RFID-ABC123"
	testParentIdTag   = "PARENT-1"
	testChangedIdTag  = "OTHER"
	testReservationId = 42
)

func fields(connectorId int, parentIdTag *types.IdToken) reservenow.ReqFields {
	return reservenow.ReqFields{
		ConnectorId:   testutil.Integer(connectorId),
		ExpiryDate:    testutil.DateTime(testExpiryDate),
		IdTag:         testutil.IdToken(testIdTag),
		ParentIdTag:   parentIdTag,
		ReservationId: testutil.Integer(testReservationId),
	}
}

// connectorId 0 means that the reservation is not for a specific connector
// (section 6.37). A change to the pointer the caller passed in, or to the
// pointer the accessor returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	parentIdTag := testutil.IdToken(testParentIdTag)
	input := fields(anyConnector, &parentIdTag)

	req, err := reservenow.NewReq(input)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*input.ParentIdTag = testutil.IdToken(testChangedIdTag)
	*req.ParentIdTag() = testutil.IdToken(testChangedIdTag)

	if got := req.ParentIdTag().String(); got != testParentIdTag {
		t.Errorf(testutil.ErrorMismatch, testParentIdTag, got)
	}

	if got := req.IdTag().String(); got != testIdTag {
		t.Errorf(testutil.ErrorMismatch, testIdTag, got)
	}

	if got := req.ExpiryDate().String(); got != testExpiryDate {
		t.Errorf(testutil.ErrorMismatch, testExpiryDate, got)
	}

	if got := req.ReservationId().Value(); got != testReservationId {
		t.Errorf(testutil.ErrorMismatchValue, testReservationId, got)
	}

	if got := req.ConnectorId().Value(); got != anyConnector {
		t.Errorf(testutil.ErrorMismatchValue, anyConnector, got)
	}
}

func TestNewReq_NegativeConnectorId(t *testing.T) {
	t.Parallel()

	_, err := reservenow.NewReq(fields(negative, nil))

	testutil.AssertFields(t, err, types.ErrInvalidValue, "connectorId")
}
