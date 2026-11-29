package getlocallistversion

import (
	"fmt"

	types "github.com/aasanchez/ocpp16types"
)

// ConfInput represents the raw input data for creating a
// GetLocalListVersion.conf message. The constructor Conf validates all fields
// automatically.
type ConfInput struct {
	// Required: Version number of the local authorization list.
	// Special values:
	//   -1: Charge Point does not support Local Authorization Lists
	//    0: Local authorization list is empty
	ListVersion int
}

// ConfMessage represents an OCPP 1.6 GetLocalListVersion.conf message.
type ConfMessage struct {
	ListVersion types.Integer
}

// Conf creates a GetLocalListVersion.conf message from the given input.
// It validates all fields and returns an error if:
//   - ListVersion is outside the signed 32-bit range
func Conf(input ConfInput) (ConfMessage, error) {
	listVersion, err := types.NewInteger(input.ListVersion)
	if err != nil {
		return ConfMessage{}, fmt.Errorf("listVersion: %w", err)
	}

	return ConfMessage{ListVersion: listVersion}, nil
}
