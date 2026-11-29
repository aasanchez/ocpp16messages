package setchargingprofile

import (
	"errors"
	"fmt"

	"github.com/aasanchez/ocpp16messages/internal/check"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// errCountZero is the empty error count.
	errCountZero = 0
)

// ReqInput represents the raw input data for creating a SetChargingProfile.req
// message. The constructor Req validates all fields automatically.
type ReqInput struct {
	// Required: The connector to which the charging profile applies.
	// connectorId 0 is associated with the entire Charge Point.
	ConnectorId int
	// Required: The charging profile to be set at the Charge Point. Build
	// it with types.NewChargingProfile.
	CsChargingProfiles types.ChargingProfile
}

// ReqMessage represents an OCPP 1.6 SetChargingProfile.req message.
type ReqMessage struct {
	ConnectorId        types.Integer
	CsChargingProfiles types.ChargingProfile
}

// Req creates a SetChargingProfile.req message from the given input.
// It validates all fields and accumulates all errors, returning them together.
// Returns an error if:
//   - ConnectorId is outside the signed 32-bit range
//   - CsChargingProfiles is invalid
func Req(input ReqInput) (ReqMessage, error) {
	var errs []error

	connectorId, err := types.NewInteger(input.ConnectorId)
	if err != nil {
		errs = append(errs, fmt.Errorf("connectorId: %w", err))
	}

	err = check.ChargingProfile(input.CsChargingProfiles)
	if err != nil {
		errs = append(errs, check.InField("csChargingProfiles", err))
	}

	if len(errs) > errCountZero {
		return ReqMessage{}, errors.Join(errs...)
	}

	return ReqMessage{
		ConnectorId:        connectorId,
		CsChargingProfiles: input.CsChargingProfiles,
	}, nil
}
