package statusnotification

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of StatusNotification.req in OCPP 1.6.
	sectionReq = "6.47"
	// ruleConnectorId is the spec rule of connectorId (section 6.47).
	ruleConnectorId = "integer connectorId >= 0"
)

// ReqFields holds the fields of a StatusNotification.req message (section
// 6.47). Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ConnectorId is connectorId, integer connectorId >= 0, 1..1. Spec:
	// "Required. The id of the connector for which the status is reported. Id
	// '0' (zero) is used if the status is for the Charge Point main
	// controller."
	ConnectorId types.Integer
	// ErrorCode is errorCode, ChargePointErrorCode, 1..1. Spec: "Required.
	// This contains the error code reported by the Charge Point."
	ErrorCode types.ChargePointErrorCode
	// Info is info, CiString50Type, 0..1. Spec: "Optional. Additional free
	// format information related to the error."
	Info *types.CiString50Type
	// Status is status, ChargePointStatus, 1..1. Spec: "Required. This
	// contains the current status of the Charge Point."
	Status types.ChargePointStatus
	// Timestamp is timestamp, dateTime, 0..1. Spec: "Optional. The time for
	// which the status is reported. If absent time of receipt of the message
	// will be assumed."
	Timestamp *types.DateTime
	// VendorId is vendorId, CiString255Type, 0..1. Spec: "Optional. This
	// identifies the vendor-specific implementation."
	VendorId *types.CiString255Type
	// VendorErrorCode is vendorErrorCode, CiString50Type, 0..1. Spec:
	// "Optional. This contains the vendor-specific error code."
	VendorErrorCode *types.CiString50Type
}

// Req is the OCPP 1.6 StatusNotification.req message, sent by the Charge Point
// to the Central System.
//
// Fields: connectorId ([types.Integer], 1..1), errorCode
// ([types.ChargePointErrorCode], 1..1), info ([types.CiString50Type], 0..1),
// status ([types.ChargePointStatus], 1..1), timestamp ([types.DateTime],
// 0..1), vendorId ([types.CiString255Type], 0..1) and vendorErrorCode
// ([types.CiString50Type], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.47 StatusNotification.req.
type Req struct {
	connectorId     types.Integer
	errorCode       types.ChargePointErrorCode
	info            *types.CiString50Type
	status          types.ChargePointStatus
	timestamp       *types.DateTime
	vendorId        *types.CiString255Type
	vendorErrorCode *types.CiString50Type
}

// NewReq returns the StatusNotification.req message with the given fields.
// It returns an error, a join of [*types.ValidationError] values, if:
//   - connectorId is less than 0 (rule "integer connectorId >= 0"). The
//     error wraps [types.ErrInvalidValue].
//   - errorCode or status is empty (the error wraps [types.ErrEmptyValue])
//     or not a value of its enumeration (the error wraps
//     [types.ErrInvalidValue]).
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		check.AtLeastZero(
			"connectorId", fields.ConnectorId, ruleConnectorId, sectionReq,
		),
		check.RequiredEnum(
			"errorCode", "ChargePointErrorCode", fields.ErrorCode,
			sectionReq, "7.6",
		),
		check.RequiredEnum(
			"status", "ChargePointStatus", fields.Status, sectionReq, "7.7",
		),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		connectorId:     fields.ConnectorId,
		errorCode:       fields.ErrorCode,
		info:            clone.Pointer(fields.Info),
		status:          fields.Status,
		timestamp:       clone.Pointer(fields.Timestamp),
		vendorId:        clone.Pointer(fields.VendorId),
		vendorErrorCode: clone.Pointer(fields.VendorErrorCode),
	}, nil
}

// ConnectorId returns connectorId (section 6.47): "The id of the connector for
// which the status is reported. Id '0' (zero) is used if the status is for the
// Charge Point main controller."
func (r Req) ConnectorId() types.Integer {
	return r.connectorId
}

// ErrorCode returns errorCode (section 6.47): "This contains the error code
// reported by the Charge Point."
func (r Req) ErrorCode() types.ChargePointErrorCode {
	return r.errorCode
}

// Info returns a copy of info (section 6.47), or nil when the message has
// none: "Additional free format information related to the error."
func (r Req) Info() *types.CiString50Type {
	return clone.Pointer(r.info)
}

// Status returns status (section 6.47): "This contains the current status of
// the Charge Point."
func (r Req) Status() types.ChargePointStatus {
	return r.status
}

// Timestamp returns a copy of timestamp (section 6.47), or nil when the
// message has none: "The time for which the status is reported. If absent time
// of receipt of the message will be assumed."
func (r Req) Timestamp() *types.DateTime {
	return clone.Pointer(r.timestamp)
}

// VendorId returns a copy of vendorId (section 6.47), or nil when the message
// has none: "This identifies the vendor-specific implementation."
func (r Req) VendorId() *types.CiString255Type {
	return clone.Pointer(r.vendorId)
}

// VendorErrorCode returns a copy of vendorErrorCode (section 6.47), or nil
// when the message has none: "This contains the vendor-specific error code."
func (r Req) VendorErrorCode() *types.CiString50Type {
	return clone.Pointer(r.vendorErrorCode)
}
