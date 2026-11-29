package datatransfer

import (
	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// sectionConf is the section of DataTransfer.conf in OCPP 1.6.
const sectionConf = "6.16"

// ConfFields holds the fields of a DataTransfer.conf message (section 6.16).
type ConfFields struct {
	// Status is status, DataTransferStatus, 1..1. Spec: "Required. This
	// indicates the success or failure of the data transfer."
	Status types.DataTransferStatus
	// Data is data, Text Length undefined, 0..1. Spec: "Optional. Data in
	// response to request."
	Data *string
}

// Conf is the OCPP 1.6 DataTransfer.conf message, sent in response to a
// DataTransfer.req message.
//
// Fields: status ([types.DataTransferStatus], 1..1) and data (text, 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.16 DataTransfer.conf.
type Conf struct {
	status types.DataTransferStatus
	data   *string
}

// NewConf returns the DataTransfer.conf message with the given fields, or a
// [*types.ValidationError] for the Field "status" if status is empty (it
// wraps [types.ErrEmptyValue]) or not a value of DataTransferStatus (it wraps
// [types.ErrInvalidValue]).
func NewConf(fields ConfFields) (Conf, error) {
	err := check.RequiredEnum(
		"status", "DataTransferStatus", fields.Status, sectionConf, "7.23",
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{status: fields.Status, data: clone.Pointer(fields.Data)}, nil
}

// Status returns status (section 6.16): "This indicates the success or
// failure of the data transfer."
func (c Conf) Status() types.DataTransferStatus {
	return c.status
}

// Data returns a copy of data (section 6.16), or nil when the message has
// none: "Data in response to request."
func (c Conf) Data() *string {
	return clone.Pointer(c.data)
}
