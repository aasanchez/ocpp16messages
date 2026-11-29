package getdiagnostics

import (
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

// ConfFields holds the fields of a GetDiagnostics.conf message (section 6.26).
// Build each field with its constructor in ocpp16types.
type ConfFields struct {
	// FileName is fileName, CiString255Type, 0..1. Spec: "Optional. This
	// contains the name of the file with diagnostic information that will be
	// uploaded. This field is not present when no diagnostic information is
	// available."
	FileName *types.CiString255Type
}

// Conf is the OCPP 1.6 GetDiagnostics.conf message, sent by the Charge Point
// to the Central System in response to a GetDiagnostics.req message.
//
// Fields: fileName ([types.CiString255Type], 0..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.26 GetDiagnostics.conf.
type Conf struct {
	fileName *types.CiString255Type
}

// NewConf returns the GetDiagnostics.conf message with the given fields.
// Section 6.26 adds no rule to the rules of CiString255Type (section 7.18), so
// NewConf returns no error.
func NewConf(fields ConfFields) Conf {
	return Conf{
		fileName: clone.Pointer(fields.FileName),
	}
}

// FileName returns a copy of fileName (section 6.26), or nil when the message
// has none: "This contains the name of the file with diagnostic information
// that will be uploaded. This field is not present when no diagnostic
// information is available."
func (c Conf) FileName() *types.CiString255Type {
	return clone.Pointer(c.fileName)
}
