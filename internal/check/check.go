// Package check holds the helpers that the message packages use to report a
// validation failure in the error model of ocpp16types: every failure is a
// [*types.ValidationError] whose Field is the path of the field in the
// message, in the spec spelling, such as "idTagInfo.status".
//
// It is internal, so it is not part of the public API.
package check

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	types "github.com/aasanchez/ocpp16types"
)

const (
	// typeInteger is the OCPP type name of the integer field type.
	typeInteger = "integer"
	// typeString is the OCPP type name of the string[0..N] field types of
	// the Security Whitepaper.
	typeString = "string"
	// printableASCIIRule and printableASCIISection are the rule of OCPP 1.6
	// section 2.2 for a String: "Only printable ASCII allowed."
	printableASCIIRule    = "Only printable ASCII allowed."
	printableASCIISection = "2.2"
	// asciiPrintableMin and asciiPrintableMax are the space (32) and the
	// tilde (126), the ends of printable ASCII.
	asciiPrintableMin = 32
	asciiPrintableMax = 126
	// carriageReturn and lineFeed are the line breaks of PEM text.
	carriageReturn = '\r'
	lineFeed       = '\n'
	// zero is the bound of the chapter 6 connectorId rules.
	zero = 0
	// ruleRequired is the Rule of a required field that is empty.
	ruleRequired = "Required"
	// emptyText is the empty string, the zero value of an enumeration.
	emptyText = ""
	// emptyLen is the length of an empty list.
	emptyLen = 0
)

// enumeration is an OCPP enumeration of ocpp16types: a string type with an
// IsValid method.
type enumeration interface {
	~string
	IsValid() bool
}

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

// Empty returns a [*types.ValidationError] that wraps [types.ErrEmptyValue]
// for a required field of a message that holds no value. rule is the spec
// text of the field and section is the section of the message, such as
// "6.4".
func Empty(field, ocppType, rule, section string) error {
	return &types.ValidationError{
		Field:   field,
		Type:    ocppType,
		Value:   emptyText,
		Rule:    rule,
		Section: section,
		Err:     types.ErrEmptyValue,
	}
}

// RequiredEnum checks a required enumeration field of a message. It returns
// nil when value is a value of the enumeration ocppType. It returns a
// [*types.ValidationError] that wraps [types.ErrEmptyValue] when value is
// empty, with the section of the message, and one that wraps
// [types.ErrInvalidValue] for any other text, with enumSection, the section
// of the enumeration in chapter 7.
func RequiredEnum[E enumeration](
	field, ocppType string, value E, section, enumSection string,
) error {
	if value == emptyText {
		return Empty(field, ocppType, ruleRequired, section)
	}

	return OptionalEnum(field, ocppType, &value, enumSection)
}

// OptionalEnum checks an optional enumeration field of a message. It returns
// nil when value is nil or points to a value of the enumeration ocppType.
// Otherwise it returns a [*types.ValidationError] with enumSection, the
// section of the enumeration in chapter 7. The error wraps
// [types.ErrEmptyValue] when value points to an empty string, as in
// ocpp16types, and [types.ErrInvalidValue] for any other text.
func OptionalEnum[E enumeration](
	field, ocppType string, value *E, enumSection string,
) error {
	if value == nil || (*value).IsValid() {
		return nil
	}

	if *value == emptyText {
		return Empty(
			field,
			ocppType,
			"the empty string is not a value of the "+ocppType+" enumeration",
			enumSection,
		)
	}

	return &types.ValidationError{
		Field:   field,
		Type:    ocppType,
		Value:   string(*value),
		Rule:    "not a value of the " + ocppType + " enumeration",
		Section: enumSection,
		Err:     types.ErrInvalidValue,
	}
}

// The functions below check a class value that the caller built. A class
// constructor of ocpp16types checks every rule, but a zero value, such as
// types.MeterValue{}, was not built by a constructor. Each function builds
// the value again from its accessors, so the constructor checks every rule,
// and returns the error of the constructor.

// IdTagInfo checks value with [types.NewIdTagInfo].
func IdTagInfo(value types.IdTagInfo) error {
	_, err := types.NewIdTagInfo(types.IdTagInfoFields{
		Status:      value.Status(),
		ExpiryDate:  value.ExpiryDate(),
		ParentIdTag: value.ParentIdTag(),
	})

	return err
}

// MeterValue checks value with [types.NewMeterValue].
func MeterValue(value types.MeterValue) error {
	_, err := types.NewMeterValue(types.MeterValueFields{
		Timestamp:    value.Timestamp(),
		SampledValue: value.SampledValue(),
	})

	return err
}

// RequiredList returns nil when a list field of cardinality 1..* holds at
// least one item, and otherwise the error of [Empty] for it. length is the
// length of the list.
func RequiredList(
	field, ocppType string, length int, rule, section string,
) error {
	if length > emptyLen {
		return nil
	}

	return Empty(field, ocppType, rule, section)
}

// MeterValues checks each item of the list field values with [MeterValue].
// It returns nil when every item passes, and otherwise the join of the
// errors of the items that fail, each with the path of its item, such as
// "meterValue[1].sampledValue".
func MeterValues(field string, values []types.MeterValue) error {
	errs := make([]error, len(values))
	for index, value := range values {
		errs[index] = InField(Index(field, index), MeterValue(value))
	}

	return errors.Join(errs...)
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

// String checks a field of field type string[0..N] of the Security
// Whitepaper. It returns nil if value has at most maxLen characters and is
// printable ASCII, and otherwise one [*types.ValidationError] for each rule
// that fails, joined with [errors.Join]. Each one wraps
// [types.ErrInvalidValue] and has the Type "string":
//   - Too long: rule is the field type in the spec table, such as
//     "string[0..255]", and section is the section of the message, such as
//     "Security 5.10". The length counts characters, not bytes.
//   - Not printable ASCII: Rule "Only printable ASCII allowed.", Section
//     "2.2". The whitepaper does not define string, so the definition of
//     OCPP 1.6 section 2.2 applies.
func String(field, value string, maxLen int, rule, section string) error {
	return errors.Join(
		maxLength(field, value, maxLen, rule, section),
		characters(field, value, isPrintableASCII),
	)
}

// PEMString is [String] for a field that holds PEM encoded certificates,
// such as certificateChain of CertificateSigned.req. Requirement A00.FR.507
// of the Security Whitepaper (section 2.6.1) makes certificates PEM text,
// which has line breaks, so such a field also accepts CR and LF.
func PEMString(field, value string, maxLen int, rule, section string) error {
	return errors.Join(
		maxLength(field, value, maxLen, rule, section),
		characters(field, value, isPEMText),
	)
}

// maxLength returns nil if value has at most maxLen characters, and
// otherwise the [*types.ValidationError] of the field type rule.
func maxLength(field, value string, maxLen int, rule, section string) error {
	if utf8.RuneCountInString(value) <= maxLen {
		return nil
	}

	return Invalid(field, typeString, value, rule, section)
}

// characters returns nil if allowed reports true for value, and otherwise
// the [*types.ValidationError] of section 2.2 for field.
func characters(
	field, value string,
	allowed func(value string) bool,
) error {
	if allowed(value) {
		return nil
	}

	return Invalid(
		field, typeString, value, printableASCIIRule, printableASCIISection,
	)
}

// isPrintableASCII reports whether every byte of value is printable ASCII,
// from the space (32) to the tilde (126).
func isPrintableASCII(value string) bool {
	for index := range len(value) {
		if value[index] < asciiPrintableMin ||
			value[index] > asciiPrintableMax {
			return false
		}
	}

	return true
}

// isPEMText reports whether every byte of value is printable ASCII or a
// line break (CR or LF), the characters of PEM text.
func isPEMText(value string) bool {
	for index := range len(value) {
		if value[index] == carriageReturn || value[index] == lineFeed {
			continue
		}

		if value[index] < asciiPrintableMin ||
			value[index] > asciiPrintableMax {
			return false
		}
	}

	return true
}

// CertificateHashData checks value with [types.NewCertificateHashDataType].
func CertificateHashData(value types.CertificateHashDataType) error {
	_, err := types.NewCertificateHashDataType(
		types.CertificateHashDataTypeFields{
			HashAlgorithm:  value.HashAlgorithm(),
			IssuerNameHash: value.IssuerNameHash(),
			IssuerKeyHash:  value.IssuerKeyHash(),
			SerialNumber:   value.SerialNumber(),
		},
	)

	return err
}

// CertificateHashDataList checks each item of the list field values with
// [CertificateHashData]. It returns nil when every item passes, and
// otherwise the join of the errors of the items that fail, each with the
// path of its item, such as "certificateHashData[1].serialNumber".
func CertificateHashDataList(
	field string, values []types.CertificateHashDataType,
) error {
	errs := make([]error, len(values))
	for index, value := range values {
		errs[index] = InField(Index(field, index), CertificateHashData(value))
	}

	return errors.Join(errs...)
}
