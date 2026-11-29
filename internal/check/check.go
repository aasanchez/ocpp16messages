// Package check holds the helpers that the message packages use to report a
// validation failure in the error model of ocpp16types: every failure is a
// [*types.ValidationError] whose Field is the path of the field in the
// message, in the spec spelling, such as "idTagInfo.status".
//
// It is internal, so it is not part of the public API.
package check

import (
	"strconv"
	"strings"

	types "github.com/aasanchez/ocpp16types"
)

const (
	// typeInteger is the OCPP type name of the integer field type.
	typeInteger = "integer"
	// zero is the bound of the chapter 6 connectorId rules.
	zero = 0
)

// InField adds field to the front of the Field path of every
// [*types.ValidationError] in err, and returns err. It returns nil if err is
// nil. Use it to report the error of a value that a field of the message
// holds, for example InField("idTagInfo", err) turns the Field "status"
// into "idTagInfo.status", and InField("meterValue[0]", err) turns
// "sampledValue[1].value" into "meterValue[0].sampledValue[1].value".
func InField(field string, err error) error {
	for _, validationErr := range types.ValidationErrors(err) {
		switch {
		case validationErr.Field == "":
			validationErr.Field = field
		case strings.HasPrefix(validationErr.Field, "["):
			validationErr.Field = field + validationErr.Field
		default:
			validationErr.Field = field + "." + validationErr.Field
		}
	}

	return err
}

// Index returns the path of the item at index in the list field, for
// example Index("meterValue", 0) returns "meterValue[0]".
func Index(field string, index int) string {
	return field + "[" + strconv.Itoa(index) + "]"
}

// Invalid returns a [*types.ValidationError] that wraps
// [types.ErrInvalidValue], for a rule of chapter 6. rule is the exact spec
// text and section is the section of the message, such as "6.7".
func Invalid(field, ocppType, value, rule, section string) error {
	return &types.ValidationError{
		Field:   field,
		Type:    ocppType,
		Value:   value,
		Rule:    rule,
		Section: section,
		Err:     types.ErrInvalidValue,
	}
}

// AtLeastZero returns nil if value is 0 or more, and otherwise a
// [*types.ValidationError] for field with the given rule and section. Use it
// for the chapter 6 rule "integer connectorId >= 0".
func AtLeastZero(
	field string, value types.Integer, rule, section string,
) error {
	if value.Value() >= zero {
		return nil
	}

	return Invalid(field, typeInteger, value.String(), rule, section)
}

// AboveZero returns nil if value is more than 0, and otherwise a
// [*types.ValidationError] for field with the given rule and section. Use it
// for the chapter 6 rule "integer connectorId > 0".
func AboveZero(field string, value types.Integer, rule, section string) error {
	if value.Value() > zero {
		return nil
	}

	return Invalid(field, typeInteger, value.String(), rule, section)
}

// The functions below check a class value that the caller built. A class
// constructor of ocpp16types checks every rule, but a zero value, such as
// types.MeterValue{}, was not built by a constructor. Each function builds
// the value again from its accessors, so the constructor checks every rule,
// and returns the error of the constructor.

// MeterValue checks value with [types.NewMeterValue].
func MeterValue(value types.MeterValue) error {
	_, err := types.NewMeterValue(types.MeterValueFields{
		Timestamp:    value.Timestamp(),
		SampledValue: value.SampledValue(),
	})

	return err
}

// ChargingProfile checks value with [types.NewChargingProfile]. That also
// checks its chargingSchedule.
func ChargingProfile(value types.ChargingProfile) error {
	_, err := types.NewChargingProfile(types.ChargingProfileFields{
		ChargingProfileId:      value.ChargingProfileId(),
		TransactionId:          value.TransactionId(),
		StackLevel:             value.StackLevel(),
		ChargingProfilePurpose: value.ChargingProfilePurpose(),
		ChargingProfileKind:    value.ChargingProfileKind(),
		RecurrencyKind:         value.RecurrencyKind(),
		ValidFrom:              value.ValidFrom(),
		ValidTo:                value.ValidTo(),
		ChargingSchedule:       value.ChargingSchedule(),
	})

	return err
}

// ChargingSchedule checks value with [types.NewChargingSchedule].
func ChargingSchedule(value types.ChargingSchedule) error {
	_, err := types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               value.Duration(),
		StartSchedule:          value.StartSchedule(),
		ChargingRateUnit:       value.ChargingRateUnit(),
		ChargingSchedulePeriod: value.ChargingSchedulePeriod(),
		MinChargingRate:        value.MinChargingRate(),
	})

	return err
}
