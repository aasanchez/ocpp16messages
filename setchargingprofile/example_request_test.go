//go:build !functional && !integration

package setchargingprofile_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	types "github.com/evcorehq/ocpp16types"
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

// exampleSchedule builds the ChargingSchedule of ExampleNewReq: one period of
// 32.0 W from the start of the schedule.
func exampleSchedule() (types.ChargingSchedule, error) {
	startPeriod, err := types.NewInteger(exampleStartPeriod)
	if err != nil {
		return types.ChargingSchedule{}, err
	}

	limit, err := types.NewDecimal(exampleLimit)
	if err != nil {
		return types.ChargingSchedule{}, err
	}

	period, err := types.NewChargingSchedulePeriod(
		types.ChargingSchedulePeriodFields{
			StartPeriod:  startPeriod,
			Limit:        limit,
			NumberPhases: nil,
		},
	)
	if err != nil {
		return types.ChargingSchedule{}, err
	}

	return types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               nil,
		StartSchedule:          nil,
		ChargingRateUnit:       types.ChargingRateUnitTypeW,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriod{period},
		MinChargingRate:        nil,
	})
}

// exampleProfile builds the ChargingProfile of ExampleNewReq around schedule.
func exampleProfile(
	schedule types.ChargingSchedule,
) (types.ChargingProfile, error) {
	profileId, err := types.NewInteger(exampleProfileId)
	if err != nil {
		return types.ChargingProfile{}, err
	}

	stackLevel, err := types.NewInteger(exampleStackLevel)
	if err != nil {
		return types.ChargingProfile{}, err
	}

	purpose := types.ChargingProfilePurposeTypeTxDefaultProfile

	return types.NewChargingProfile(types.ChargingProfileFields{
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
}

// ExampleNewReq builds a SetChargingProfile.req message. Build the profile
// with the constructors of ocpp16types, from the innermost class outwards:
// see exampleSchedule and exampleProfile.
func ExampleNewReq() {
	schedule, err := exampleSchedule()
	if err != nil {
		fmt.Println(err)

		return
	}

	profile, err := exampleProfile(schedule)
	if err != nil {
		fmt.Println(err)

		return
	}

	connectorId, err := types.NewInteger(exampleConnectorId)
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := setchargingprofile.NewReq(setchargingprofile.ReqFields{
		ConnectorId:        connectorId,
		CsChargingProfiles: profile,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf(fmtConnectorId, req.ConnectorId().Value())

	gotProfileId := req.CsChargingProfiles().ChargingProfileId().Value()
	fmt.Printf(fmtChargingProfileId, gotProfileId)

	profileKind := req.CsChargingProfiles().ChargingProfileKind().String()
	fmt.Printf(fmtChargingProfileKind, profileKind)
	// Output:
	// ConnectorId: 1
	// ChargingProfileId: 100
	// ChargingProfileKind: Absolute
}

// ExampleNewReq_zeroValueProfile shows that NewReq rejects a ChargingProfile
// that [types.NewChargingProfile] did not build. The Field of each error is
// the path of the field in the message.
func ExampleNewReq_zeroValueProfile() {
	_, err := setchargingprofile.NewReq(setchargingprofile.ReqFields{
		ConnectorId:        types.Integer{},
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
