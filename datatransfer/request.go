package datatransfer

import (
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ReqFields holds the fields of a DataTransfer.req message (section 6.15).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// VendorId is vendorId, CiString255Type, 1..1. Spec: "Required. This
	// identifies the Vendor specific implementation"
	VendorId types.CiString255Type
	// MessageId is messageId, CiString50Type, 0..1. Spec: "Optional.
	// Additional identification field"
	MessageId *types.CiString50Type
	// Data is data, Text Length undefined, 0..1. Spec: "Optional. Data
	// without specified length or format."
	Data *string
}

// Req is the OCPP 1.6 DataTransfer.req message, sent by the Central System
// to the Charge Point or by the Charge Point to the Central System.
//
// Fields: vendorId ([types.CiString255Type], 1..1), messageId
// ([types.CiString50Type], 0..1) and data (text, 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.15 DataTransfer.req.
type Req struct {
	vendorId  types.CiString255Type
	messageId *types.CiString50Type
	data      *string
}

// NewReq returns the DataTransfer.req message with the given fields. Section
// 6.15 adds no rule to the rules of the field types, so NewReq returns no
// error.
func NewReq(fields ReqFields) Req {
	return Req{
		vendorId:  fields.VendorId,
		messageId: clone.Pointer(fields.MessageId),
		data:      clone.Pointer(fields.Data),
	}
}

// VendorId returns vendorId (section 6.15): "This identifies the Vendor
// specific implementation"
func (r Req) VendorId() types.CiString255Type {
	return r.vendorId
}

// MessageId returns a copy of messageId (section 6.15), or nil when the
// message has none: "Additional identification field"
func (r Req) MessageId() *types.CiString50Type {
	return clone.Pointer(r.messageId)
}

// Data returns a copy of data (section 6.15), or nil when the message has
// none: "Data without specified length or format."
func (r Req) Data() *string {
	return clone.Pointer(r.data)
}
