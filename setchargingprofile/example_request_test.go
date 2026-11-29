package setchargingprofile_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/setchargingprofile"
	types "github.com/aasanchez/ocpp16types"
)

const (
	exampleConnectorId     = 1
	exampleProfileId       = 100
	exampleStackLevel      = 0
	exampleStartPeriod     = 0
	exampleLimit           = "32.0"
	fmtConnectorId         = "ConnectorId: %d\n"
	fmtChargingProfileId   = "ChargingProfileId: %d\n"
	fmtChargingProfileKind = "ChargingProfileKind: %s\n"
)

// ExampleReq demonstrates creating a valid SetChargingProfile.req message
// with a basic charging profile. Build the profile with the constructors of
// ocpp16types, from the innermost class outwards.
func ExampleReq() { //nolint:funlen,revive // Shows every build step.
	startPeriod, err := types.NewInteger(exampleStartPeriod)
	if err != nil {
		fmt.Println(err)

		return
	}

	limit, err := types.NewDecimal(exampleLimit)
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  startPeriod,
			Limit:        limit,
			NumberPhases: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       types.ChargingRateUnitTypeW,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriod{period},
		MinChargingRate:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	profileId, err := types.NewInteger(exampleProfileId)
	if err != nil {
		fmt.Println(err)

		return
	}

	stackLevel, err := types.NewInteger(exampleStackLevel)
	if err != nil {
		fmt.Println(err)

		return
	}

	purpose := types.ChargingProfilePurposeTypeTxDefaultProfile

	profile, err := types.NewChargingProfile(types.ChargingProfileFields{
		ChargingProfileId:      profileId,
		TransactionId:          nil,
		StackLevel:             stackLevel,
		ChargingProfilePurpose: purpose,
		ChargingProfileKind:    types.ChargingProfileKindTypeAbsolute,
		RecurrencyKind:         nil,
		ValidFrom:              nil,
		ValidTo:                nil,
		ChargingSchedule:       schedule,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        exampleConnectorId,
		CsChargingProfiles: profile,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf(fmtConnectorId, req.ConnectorId.Value())

	gotProfileId := req.CsChargingProfiles.ChargingProfileId().Value()
	fmt.Printf(fmtChargingProfileId, gotProfileId)

	profileKind := req.CsChargingProfiles.ChargingProfileKind().String()
	fmt.Printf(fmtChargingProfileKind, profileKind)
	// Output:
	// ConnectorId: 1
	// ChargingProfileId: 100
	// ChargingProfileKind: Absolute
}

// ExampleReq_zeroValueProfile demonstrates that the message rejects a
// ChargingProfile that no constructor built.
func ExampleReq_zeroValueProfile() {
	_, err := setchargingprofile.Req(setchargingprofile.ReqInput{
		ConnectorId:        0,
		CsChargingProfiles: types.ChargingProfile{},
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field)
	}
	// Output:
	// csChargingProfiles.chargingProfilePurpose
	// csChargingProfiles.chargingProfileKind
	// csChargingProfiles.chargingSchedule.chargingRateUnit
	// csChargingProfiles.chargingSchedule.chargingSchedulePeriod
}
