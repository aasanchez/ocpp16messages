//go:build !functional && !integration

package extendedtriggermessage_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// zeroConnectorId breaks the rule connectorId > 0.
	zeroConnectorId = 0
	// testConnectorId is the connectorId of the tests.
	testConnectorId = 1
	// testChanged is the value that the tests write to a copy.
	testChanged = 99
	// testInvalid is not a value of any enumeration.
	testInvalid = "Invalid"
)

// validReqFields returns ReqFields with every field set to a valid value.
func validReqFields() extendedtriggermessage.ReqFields {
	connectorId := testutil.Integer(testConnectorId)

	return extendedtriggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerEnumTypeBootNotification,
		ConnectorId:      &connectorId,
	}
}

// A change to a pointer or slice that the caller passed in, or that an
// accessor returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	want := validReqFields()

	msg, err := extendedtriggermessage.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.ConnectorId = testutil.Integer(testChanged)
	*msg.ConnectorId() = testutil.Integer(testChanged)

	fields = want

	if got := msg.RequestedMessage(); got != fields.RequestedMessage {
		t.Errorf(testutil.ErrorMismatchValue, fields.RequestedMessage, got)
	}

	if got := msg.ConnectorId(); got == nil || *got != *fields.ConnectorId {
		t.Errorf(testutil.ErrorMismatchValue, *fields.ConnectorId, got)
	}
}

func TestNewReq_WithoutOptionalFields(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.ConnectorId = nil

	msg, err := extendedtriggermessage.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if msg.ConnectorId() != nil {
		t.Errorf("NewReq() = %+v, want no optional field", msg)
	}
}

// NewReq reports every rule that the fields break.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.RequestedMessage = testInvalid
	zero := testutil.Integer(zeroConnectorId)
	fields.ConnectorId = &zero

	_, err := extendedtriggermessage.NewReq(fields)

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "requestedMessage", "connectorId",
	)
}

func TestNewReq_EmptyRequestedMessage(t *testing.T) {
	t.Parallel()

	fields := validReqFields()
	fields.RequestedMessage = ""

	_, err := extendedtriggermessage.NewReq(fields)

	testutil.AssertFields(t, err, types.ErrEmptyValue, "requestedMessage")
}
