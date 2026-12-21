//go:build !functional && !integration

package check_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/check"
	types "github.com/evcorehq/ocpp16types"
)

const (
	ruleAtLeastZero = "integer connectorId >= 0"
	ruleAboveZero   = "integer connectorId > 0"
	sectionTest     = "6.7"
	fieldIdTagInfo  = "idTagInfo"
	wantOneError    = 1
	// typeString is the Type of a string[0..N] error.
	typeString     = "string"
	wantTwoErrors  = 2
	firstError     = 0
	fieldConnector = "connectorId"
	valueNegative  = -1
	valueZero      = 0
	valuePositive  = 1
	indexTwo       = 2
	fieldStatus    = "status"
	typeStatus     = "AuthorizationStatus"
	sectionEnum    = "7.2"
	fieldList      = "meterValue"
	typeList       = "MeterValue"
	textEmpty      = ""
	textRule       = "rule"
	wantItemField  = fieldList + "[0].sampledValue"
)

func mustInteger(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Fatalf("NewInteger(%d) error = %v", value, err)
	}

	return integer
}

func TestInField_Nil(t *testing.T) {
	t.Parallel()

	err := check.InField(fieldIdTagInfo, nil)
	if err != nil {
		t.Fatalf("InField(nil) = %v, want nil", err)
	}
}

func TestInField_Paths(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		field string
		want  string
	}{
		{name: "empty", field: "", want: "idTagInfo"},
		{name: "index", field: "[1].value", want: "idTagInfo[1].value"},
		{name: "name", field: "status", want: "idTagInfo.status"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assertInFieldPath(t, test.field, test.want)
		})
	}
}

func assertInFieldPath(t *testing.T, field, want string) {
	t.Helper()

	err := check.InField(
		fieldIdTagInfo,
		check.Invalid(field, "string", "x", "rule", sectionTest),
	)

	validationErrs := types.ValidationErrors(err)
	if len(validationErrs) != wantOneError {
		t.Fatalf("ValidationErrors() = %v, want one", validationErrs)
	}

	got := validationErrs[firstError].Field
	if got != want {
		t.Errorf("Field = %q, want %q", got, want)
	}
}

func TestIndex(t *testing.T) {
	t.Parallel()

	if got := check.Index("meterValue", indexTwo); got != "meterValue[2]" {
		t.Errorf("Index() = %q, want %q", got, "meterValue[2]")
	}
}

func TestInvalid(t *testing.T) {
	t.Parallel()

	err := check.Invalid(
		fieldConnector, "integer", "-1", ruleAtLeastZero, sectionTest,
	)

	if !errors.Is(err, types.ErrInvalidValue) {
		t.Fatalf("Invalid() = %v, want wrapping ErrInvalidValue", err)
	}

	var validationErr *types.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("Invalid() = %T, want *types.ValidationError", err)
	}

	if validationErr.Section != sectionTest {
		t.Errorf("Section = %q, want %q", validationErr.Section, sectionTest)
	}

	if validationErr.Rule != ruleAtLeastZero {
		t.Errorf("Rule = %q, want %q", validationErr.Rule, ruleAtLeastZero)
	}
}

func TestAtLeastZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value   int
		wantErr bool
	}{
		{value: valueNegative, wantErr: true},
		{value: valueZero, wantErr: false},
		{value: valuePositive, wantErr: false},
	}

	for _, test := range tests {
		err := check.AtLeastZero(
			fieldConnector,
			mustInteger(t, test.value),
			ruleAtLeastZero,
			sectionTest,
		)
		if (err != nil) != test.wantErr {
			t.Errorf(
				"AtLeastZero(%d) = %v, want error %v",
				test.value, err, test.wantErr,
			)
		}
	}
}

func TestAboveZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value   int
		wantErr bool
	}{
		{value: valueNegative, wantErr: true},
		{value: valueZero, wantErr: true},
		{value: valuePositive, wantErr: false},
	}

	for _, test := range tests {
		err := check.AboveZero(
			fieldConnector,
			mustInteger(t, test.value),
			ruleAboveZero,
			sectionTest,
		)
		if (err != nil) != test.wantErr {
			t.Errorf(
				"AboveZero(%d) = %v, want error %v",
				test.value, err, test.wantErr,
			)
		}
	}
}

func TestZeroClassValuesAreRejected(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{
			name: "MeterValue",
			err:  check.MeterValue(types.MeterValue{}),
		},
		{
			name: "ChargingProfile",
			err:  check.ChargingProfile(types.ChargingProfile{}),
		},
		{
			name: "IdTagInfo",
			err:  check.IdTagInfo(types.IdTagInfo{}),
		},
		{
			name: "ChargingSchedule",
			err:  check.ChargingSchedule(types.ChargingSchedule{}),
		},
		{
			name: "CertificateHashDataType",
			err:  check.CertificateHashData(types.CertificateHashDataType{}),
		},
	}

	for _, test := range tests {
		if !errors.Is(test.err, types.ErrEmptyValue) {
			t.Errorf(
				"%s(zero value) = %v, want wrapping ErrEmptyValue",
				test.name, test.err,
			)
		}
	}
}

func TestEmpty(t *testing.T) {
	t.Parallel()

	err := check.Empty(fieldConnector, "integer", "Required", sectionTest)

	if !errors.Is(err, types.ErrEmptyValue) {
		t.Fatalf("Empty() = %v, want wrapping ErrEmptyValue", err)
	}
}

func TestRequiredEnum(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value types.AuthorizationStatus
		want  error
	}{
		{value: types.AuthorizationStatusAccepted, want: nil},
		{value: textEmpty, want: types.ErrEmptyValue},
		{value: "Unknown", want: types.ErrInvalidValue},
	}

	for _, test := range tests {
		err := check.RequiredEnum(
			fieldStatus, typeStatus, test.value, sectionTest, sectionEnum,
		)
		if !errors.Is(err, test.want) || (test.want == nil) != (err == nil) {
			t.Errorf(
				"RequiredEnum(%q) = %v, want %v", test.value, err, test.want,
			)
		}
	}
}

func TestOptionalEnum(t *testing.T) {
	t.Parallel()

	accepted := types.AuthorizationStatusAccepted
	empty := types.AuthorizationStatus(textEmpty)
	unknown := types.AuthorizationStatus("Unknown")

	tests := []struct {
		value *types.AuthorizationStatus
		want  error
	}{
		{value: nil, want: nil},
		{value: &accepted, want: nil},
		{value: &empty, want: types.ErrEmptyValue},
		{value: &unknown, want: types.ErrInvalidValue},
	}

	for _, test := range tests {
		err := check.OptionalEnum(
			fieldStatus, typeStatus, test.value, sectionEnum,
		)
		if !errors.Is(err, test.want) || (test.want == nil) != (err == nil) {
			t.Errorf("OptionalEnum() = %v, want %v", err, test.want)
		}
	}
}

func TestRequiredList(t *testing.T) {
	t.Parallel()

	err := check.RequiredList(
		fieldList, typeList, valueZero, textRule, sectionTest,
	)
	if !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf("RequiredList(0) = %v, want wrapping ErrEmptyValue", err)
	}

	err = check.RequiredList(
		fieldList, typeList, valuePositive, textRule, sectionTest,
	)
	if err != nil {
		t.Errorf("RequiredList(1) = %v, want nil", err)
	}
}

func TestMeterValues(t *testing.T) {
	t.Parallel()

	err := check.MeterValues(fieldList, nil)
	if err != nil {
		t.Errorf("MeterValues(nil) = %v, want nil", err)
	}

	err = check.MeterValues(fieldList, []types.MeterValue{{}})

	validationErrs := types.ValidationErrors(err)
	if len(validationErrs) != wantOneError {
		t.Fatalf("ValidationErrors() = %v, want one", validationErrs)
	}

	got := validationErrs[firstError].Field
	if got != wantItemField {
		t.Errorf("Field = %q, want %q", got, wantItemField)
	}
}

func TestString(t *testing.T) {
	t.Parallel()

	const (
		maxLen     = 3
		ruleString = "string[0..3]"
		section    = "Security 5.10"
	)

	for _, value := range []string{textEmpty, "abc", " ~"} {
		err := check.String(fieldStatus, value, maxLen, ruleString, section)
		if err != nil {
			t.Errorf("String(%q) = %v, want nil", value, err)
		}
	}

	err := check.String(fieldStatus, "abcd", maxLen, ruleString, section)
	wantError(t, err, types.ValidationError{
		Field:   fieldStatus,
		Type:    typeString,
		Value:   "abcd",
		Rule:    ruleString,
		Section: section,
		Err:     types.ErrInvalidValue,
	})

	for _, value := range []string{"ä", "a\nb", "\x00", "\x7f"} {
		err = check.String(fieldStatus, value, maxLen, ruleString, section)
		wantError(t, err, types.ValidationError{
			Field:   fieldStatus,
			Type:    typeString,
			Value:   value,
			Rule:    "Only printable ASCII allowed.",
			Section: "2.2",
			Err:     types.ErrInvalidValue,
		})
	}

	err = check.String(fieldStatus, "äöüß", maxLen, ruleString, section)
	if found := types.ValidationErrors(err); len(found) != wantTwoErrors {
		t.Errorf("String(äöüß) = %v, want two errors", err)
	}
}

func TestPEMString(t *testing.T) {
	t.Parallel()

	const (
		maxLen     = 8
		ruleString = "string[0..8]"
		section    = "Security 5.1"
	)

	for _, value := range []string{textEmpty, "AB\r\nCD\n"} {
		err := check.PEMString(fieldStatus, value, maxLen, ruleString, section)
		if err != nil {
			t.Errorf("PEMString(%q) = %v, want nil", value, err)
		}
	}

	for _, value := range []string{"AB\tCD", "é"} {
		err := check.PEMString(fieldStatus, value, maxLen, ruleString, section)
		wantError(t, err, types.ValidationError{
			Field:   fieldStatus,
			Type:    typeString,
			Value:   value,
			Rule:    "Only printable ASCII allowed.",
			Section: "2.2",
			Err:     types.ErrInvalidValue,
		})
	}
}

// wantError fails t unless err holds exactly the one error want.
func wantError(t *testing.T, err error, want types.ValidationError) {
	t.Helper()

	found := types.ValidationErrors(err)
	if len(found) != wantOneError {
		t.Fatalf("error = %v, want one error", err)
	}

	if got := *found[firstError]; got != want {
		t.Errorf("error = %#v, want %#v", got, want)
	}
}

func TestCertificateHashDataList(t *testing.T) {
	t.Parallel()

	serial, err := types.NewCiString40Type("FFF")
	if err != nil {
		t.Fatal(err)
	}

	valid, err := types.NewCertificateHashDataType(
		types.CertificateHashDataTypeFields{
			HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
			IssuerNameHash: types.CiString128Type{},
			IssuerKeyHash:  types.CiString128Type{},
			SerialNumber:   serial,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = check.CertificateHashDataList(
		"certificateHashData",
		[]types.CertificateHashDataType{valid, {}},
	)

	found := types.ValidationErrors(err)
	if len(found) != wantOneError ||
		found[firstError].Field != "certificateHashData[1].hashAlgorithm" {
		t.Errorf("CertificateHashDataList() = %v, want hashAlgorithm of item 1",
			err)
	}
}
