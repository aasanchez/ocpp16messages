package getlog

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionConf is the section of GetLog.conf in the Security Whitepaper.
	sectionConf = "Security 5.10"
	// maxFilename is the maximum length of filename, in characters
	// (string[0..255]).
	maxFilename = 255
)

// ConfFields holds the fields of a GetLog.conf message (Security Whitepaper
// section 5.10). Build each typed field with its constructor in ocpp16types.
type ConfFields struct {
	// Status is status, LogStatusEnumType, 1..1. Spec: "Required. This field
	// indicates whether the Charge Point was able to accept the request."
	Status types.LogStatusEnumType
	// Filename is filename, string[0..255], 0..1. Spec: "Optional. This
	// contains the name of the log file that will be uploaded. This field is
	// not present when no logging information is available." Set it to nil to
	// leave the field absent.
	Filename *string
}

// Conf is the GetLog.conf message of the OCPP 1.6 Security Whitepaper, sent by
// the Charge Point to the Central System in response to a GetLog.req message.
//
// Fields: status ([types.LogStatusEnumType], 1..1) and filename
// (string[0..255], 0..1).
//
// Spec: Improved security for OCPP 1.6-J, Edition 4, section 5.10 GetLog.conf.
type Conf struct {
	status   types.LogStatusEnumType
	filename *string
}

// NewConf returns the GetLog.conf message with the given fields. It returns an
// error, a join of [*types.ValidationError] values, if:
//   - status is empty (the error wraps [types.ErrEmptyValue]) or not a value
//     of LogStatusEnumType (section 6.15; the error wraps
//     [types.ErrInvalidValue]).
//   - filename is present and has more than 255 characters: its field type is
//     string[0..255] (section 5.10). The error wraps [types.ErrInvalidValue].
//   - filename is present and is not printable ASCII (OCPP 1.6 section 2.2, as
//     the whitepaper does not define string). The error wraps
//     [types.ErrInvalidValue].
func NewConf(fields ConfFields) (Conf, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"LogStatusEnumType",
			fields.Status,
			sectionConf,
			"Security 6.15",
		),
		checkFilename(fields.Filename),
	)
	if err != nil {
		return Conf{}, err
	}

	return Conf{
		status:   fields.Status,
		filename: clone.Pointer(fields.Filename),
	}, nil
}

// checkFilename checks the field type string[0..255] of filename when the
// message has a filename.
func checkFilename(filename *string) error {
	if filename == nil {
		return nil
	}

	return check.String(
		"filename",
		*filename,
		maxFilename,
		"string[0..255]",
		sectionConf,
	)
}

// Status returns status (section 5.10): "This field indicates whether the
// Charge Point was able to accept the request."
func (c Conf) Status() types.LogStatusEnumType {
	return c.status
}

// Filename returns a copy of filename (section 5.10), or nil when the message
// has none: "This contains the name of the log file that will be uploaded. This
// field is not present when no logging information is available."
func (c Conf) Filename() *string {
	return clone.Pointer(c.filename)
}
