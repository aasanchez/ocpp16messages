// The raw input structs mirror the classes of chapter 7, so this file holds
// more public structs than the revive limit.
//
//revive:disable:max-public-structs

package testutil

import (
	"errors"
	"strconv"

	types "github.com/aasanchez/ocpp16types"
)

// Maximum lengths of the CiString types (sections 7.15 to 7.19), for tests
// that build input at or over the limit.
const (
	CiString20Max  = 20
	CiString25Max  = 25
	CiString50Max  = 50
	CiString255Max = 255
	CiString500Max = 500
)

const (
	// float64Bits is the bit size that strconv.FormatFloat uses for a
	// float64.
	float64Bits = 64
	// shortestPrecision makes strconv.FormatFloat use the fewest digits
	// that give back the same float64.
	shortestPrecision = -1
)

// The structs below hold the raw values of a chapter 7 class, as text and
// numbers. ocpp16types builds a class only from validated values, so the
// tests use these structs and the Build functions to turn test data into a
// class value. Converting wire data is the work of the transport library;
// these helpers exist only for the tests.

// SampledValueInput holds the raw values of a SampledValue (section 7.43).
type SampledValueInput struct {
	Value     string
	Context   *string
	Format    *string
	Measurand *string
	Phase     *string
	Location  *string
	Unit      *string
}

// MeterValueInput holds the raw values of a MeterValue (section 7.33).
type MeterValueInput struct {
	Timestamp    string
	SampledValue []SampledValueInput
}

// KeyValueInput holds the raw values of a KeyValue (section 7.29).
type KeyValueInput struct {
	Key      string
	Readonly bool
	Value    *string
}

// IdTagInfoInput holds the raw values of an IdTagInfo (section 7.27).
type IdTagInfoInput struct {
	Status      string
	ExpiryDate  *string
	ParentIdTag *string
}

// AuthorizationDataInput holds the raw values of an AuthorizationData
// (section 7.1).
type AuthorizationDataInput struct {
	IdTag     string
	IdTagInfo *IdTagInfoInput
}

// ChargingSchedulePeriodInput holds the raw values of a
// ChargingSchedulePeriod (section 7.14).
type ChargingSchedulePeriodInput struct {
	StartPeriod  int
	Limit        float64
	NumberPhases *int
}

// ChargingScheduleInput holds the raw values of a ChargingSchedule
// (section 7.13).
type ChargingScheduleInput struct {
	Duration               *int
	ChargingRateUnit       string
	ChargingSchedulePeriod []ChargingSchedulePeriodInput
	MinChargingRate        *float64
	StartSchedule          *string
}

// ChargingProfileInput holds the raw values of a ChargingProfile
// (section 7.8).
type ChargingProfileInput struct {
	ChargingProfileId      int
	TransactionId          *int
	StackLevel             int
	ChargingProfilePurpose string
	ChargingProfileKind    string
	RecurrencyKind         *string
	ValidFrom              *string
	ValidTo                *string
	ChargingSchedule       ChargingScheduleInput
}

// optional parses *input with parse, and returns nil for a nil input.
func optional[T any](input *string, parse func(string) (T, error)) (*T, error) {
	if input == nil {
		return nil, nil //nolint:nilnil // nil is the absent field
	}

	value, err := parse(*input)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

// optionalInteger builds an Integer from *input, and returns nil for a nil
// input.
func optionalInteger(input *int) (*types.Integer, error) {
	if input == nil {
		return nil, nil //nolint:nilnil // nil is the absent field
	}

	value, err := types.NewInteger(*input)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

// decimal builds a Decimal from a float64, through its shortest text form.
func decimal(value float64) (types.Decimal, error) {
	return types.NewDecimal(
		strconv.FormatFloat(value, 'f', shortestPrecision, float64Bits),
	)
}

// buildIdToken builds an IdToken from text.
func buildIdToken(value string) (types.IdToken, error) {
	ciString, err := types.NewCiString20Type(value)
	if err != nil {
		return types.IdToken{}, err
	}

	return types.NewIdToken(ciString), nil
}

// BuildSampledValue builds a SampledValue from input.
func BuildSampledValue(input SampledValueInput) (types.SampledValue, error) {
	context, errContext := optional(input.Context, types.ParseReadingContext)
	format, errFormat := optional(input.Format, types.ParseValueFormat)
	measurand, errMeasurand := optional(input.Measurand, types.ParseMeasurand)
	phase, errPhase := optional(input.Phase, types.ParsePhase)
	location, errLocation := optional(input.Location, types.ParseLocation)
	unit, errUnit := optional(input.Unit, types.ParseUnitOfMeasure)

	err := errors.Join(
		errContext, errFormat, errMeasurand, errPhase, errLocation, errUnit,
	)
	if err != nil {
		return types.SampledValue{}, err
	}

	return types.NewSampledValue(types.SampledValueFields{
		Value:     input.Value,
		Context:   context,
		Format:    format,
		Measurand: measurand,
		Phase:     phase,
		Location:  location,
		Unit:      unit,
	})
}

// BuildMeterValue builds a MeterValue from input.
func BuildMeterValue(input MeterValueInput) (types.MeterValue, error) {
	timestamp, err := types.NewDateTime(input.Timestamp)
	if err != nil {
		return types.MeterValue{}, err
	}

	var sampledValues []types.SampledValue

	for _, sampledInput := range input.SampledValue {
		sampledValue, err := BuildSampledValue(sampledInput)
		if err != nil {
			return types.MeterValue{}, err
		}

		sampledValues = append(sampledValues, sampledValue)
	}

	return types.NewMeterValue(types.MeterValueFields{
		Timestamp:    timestamp,
		SampledValue: sampledValues,
	})
}

// BuildMeterValues builds every MeterValue of inputs. It returns nil for a
// nil inputs, and an empty slice for an empty inputs.
func BuildMeterValues(inputs []MeterValueInput) ([]types.MeterValue, error) {
	if inputs == nil {
		return nil, nil
	}

	meterValues := []types.MeterValue{}

	for _, input := range inputs {
		meterValue, err := BuildMeterValue(input)
		if err != nil {
			return nil, err
		}

		meterValues = append(meterValues, meterValue)
	}

	return meterValues, nil
}

// BuildKeyValue builds a KeyValue from input.
func BuildKeyValue(input KeyValueInput) (types.KeyValue, error) {
	key, err := types.NewCiString50Type(input.Key)
	if err != nil {
		return types.KeyValue{}, err
	}

	value, err := optional(input.Value, types.NewCiString500Type)
	if err != nil {
		return types.KeyValue{}, err
	}

	return types.NewKeyValue(types.KeyValueFields{
		Key:      key,
		Readonly: input.Readonly,
		Value:    value,
	}), nil
}

// BuildKeyValues builds every KeyValue of inputs. It returns nil for a nil
// inputs.
func BuildKeyValues(inputs []KeyValueInput) ([]types.KeyValue, error) {
	if inputs == nil {
		return nil, nil
	}

	keyValues := []types.KeyValue{}

	for _, input := range inputs {
		keyValue, err := BuildKeyValue(input)
		if err != nil {
			return nil, err
		}

		keyValues = append(keyValues, keyValue)
	}

	return keyValues, nil
}

// BuildIdTagInfo builds an IdTagInfo from input.
func BuildIdTagInfo(input IdTagInfoInput) (types.IdTagInfo, error) {
	expiryDate, err := optional(input.ExpiryDate, types.NewDateTime)
	if err != nil {
		return types.IdTagInfo{}, err
	}

	parentIdTag, err := optional(input.ParentIdTag, buildIdToken)
	if err != nil {
		return types.IdTagInfo{}, err
	}

	return types.NewIdTagInfo(types.IdTagInfoFields{
		Status:      types.AuthorizationStatus(input.Status),
		ExpiryDate:  expiryDate,
		ParentIdTag: parentIdTag,
	})
}

// BuildAuthorizationData builds an AuthorizationData from input.
func BuildAuthorizationData(
	input AuthorizationDataInput,
) (types.AuthorizationData, error) {
	idTag, err := buildIdToken(input.IdTag)
	if err != nil {
		return types.AuthorizationData{}, err
	}

	var idTagInfo *types.IdTagInfo

	if input.IdTagInfo != nil {
		info, err := BuildIdTagInfo(*input.IdTagInfo)
		if err != nil {
			return types.AuthorizationData{}, err
		}

		idTagInfo = &info
	}

	return types.NewAuthorizationData(types.AuthorizationDataFields{
		IdTag:     idTag,
		IdTagInfo: idTagInfo,
	})
}

// BuildAuthorizationDataList builds every AuthorizationData of inputs. It
// returns nil for a nil inputs, and an empty slice for an empty inputs.
func BuildAuthorizationDataList(
	inputs []AuthorizationDataInput,
) ([]types.AuthorizationData, error) {
	if inputs == nil {
		return nil, nil
	}

	list := []types.AuthorizationData{}

	for _, input := range inputs {
		authorizationData, err := BuildAuthorizationData(input)
		if err != nil {
			return nil, err
		}

		list = append(list, authorizationData)
	}

	return list, nil
}

// BuildChargingSchedulePeriod builds a ChargingSchedulePeriod from input.
func BuildChargingSchedulePeriod(
	input ChargingSchedulePeriodInput,
) (types.ChargingSchedulePeriod, error) {
	startPeriod, err := types.NewInteger(input.StartPeriod)
	if err != nil {
		return types.ChargingSchedulePeriod{}, err
	}

	limit, err := decimal(input.Limit)
	if err != nil {
		return types.ChargingSchedulePeriod{}, err
	}

	numberPhases, err := optionalInteger(input.NumberPhases)
	if err != nil {
		return types.ChargingSchedulePeriod{}, err
	}

	return types.NewChargingSchedulePeriod(types.ChargingSchedulePeriodFields{
		StartPeriod:  startPeriod,
		Limit:        limit,
		NumberPhases: numberPhases,
	})
}

// buildPeriods builds the chargingSchedulePeriod list from inputs.
func buildPeriods(
	inputs []ChargingSchedulePeriodInput,
) ([]types.ChargingSchedulePeriod, error) {
	var periods []types.ChargingSchedulePeriod

	for _, periodInput := range inputs {
		period, err := BuildChargingSchedulePeriod(periodInput)
		if err != nil {
			return nil, err
		}

		periods = append(periods, period)
	}

	return periods, nil
}

// BuildChargingSchedule builds a ChargingSchedule from input.
func BuildChargingSchedule(
	input ChargingScheduleInput,
) (types.ChargingSchedule, error) {
	duration, err := optionalInteger(input.Duration)
	if err != nil {
		return types.ChargingSchedule{}, err
	}

	startSchedule, err := optional(input.StartSchedule, types.NewDateTime)
	if err != nil {
		return types.ChargingSchedule{}, err
	}

	periods, err := buildPeriods(input.ChargingSchedulePeriod)
	if err != nil {
		return types.ChargingSchedule{}, err
	}

	var minChargingRate *types.Decimal

	if input.MinChargingRate != nil {
		rate, err := decimal(*input.MinChargingRate)
		if err != nil {
			return types.ChargingSchedule{}, err
		}

		minChargingRate = &rate
	}

	unit := types.ChargingRateUnitType(input.ChargingRateUnit)

	return types.NewChargingSchedule(types.ChargingScheduleFields{
		Duration:               duration,
		StartSchedule:          startSchedule,
		ChargingRateUnit:       unit,
		ChargingSchedulePeriod: periods,
		MinChargingRate:        minChargingRate,
	})
}

// BuildChargingProfile builds a ChargingProfile from input.
func BuildChargingProfile(
	input ChargingProfileInput,
) (types.ChargingProfile, error) {
	profileId, err := types.NewInteger(input.ChargingProfileId)
	if err != nil {
		return types.ChargingProfile{}, err
	}

	transactionId, err := optionalInteger(input.TransactionId)
	if err != nil {
		return types.ChargingProfile{}, err
	}

	stackLevel, err := types.NewInteger(input.StackLevel)
	if err != nil {
		return types.ChargingProfile{}, err
	}

	recurrencyKind, err := optional(
		input.RecurrencyKind, types.ParseRecurrencyKindType,
	)
	if err != nil {
		return types.ChargingProfile{}, err
	}

	validFrom, err := optional(input.ValidFrom, types.NewDateTime)
	if err != nil {
		return types.ChargingProfile{}, err
	}

	validTo, err := optional(input.ValidTo, types.NewDateTime)
	if err != nil {
		return types.ChargingProfile{}, err
	}

	schedule, err := BuildChargingSchedule(input.ChargingSchedule)
	if err != nil {
		return types.ChargingProfile{}, err
	}

	return types.NewChargingProfile(types.ChargingProfileFields{
		ChargingProfileId: profileId,
		TransactionId:     transactionId,
		StackLevel:        stackLevel,
		ChargingProfilePurpose: types.ChargingProfilePurposeType(
			input.ChargingProfilePurpose,
		),
		ChargingProfileKind: types.ChargingProfileKindType(
			input.ChargingProfileKind,
		),
		RecurrencyKind:   recurrencyKind,
		ValidFrom:        validFrom,
		ValidTo:          validTo,
		ChargingSchedule: schedule,
	})
}

// The functions below build a fixture that is valid by design. They panic if
// the build fails, because that means a broken test, not a broken message.

// MeterValues returns the result of BuildMeterValues.
func MeterValues(inputs []MeterValueInput) []types.MeterValue {
	values, err := BuildMeterValues(inputs)
	if err != nil {
		panic(err)
	}

	return values
}

// KeyValues returns the result of BuildKeyValues.
func KeyValues(inputs []KeyValueInput) []types.KeyValue {
	values, err := BuildKeyValues(inputs)
	if err != nil {
		panic(err)
	}

	return values
}

// AuthorizationDataList returns the result of BuildAuthorizationDataList.
func AuthorizationDataList(
	inputs []AuthorizationDataInput,
) []types.AuthorizationData {
	list, err := BuildAuthorizationDataList(inputs)
	if err != nil {
		panic(err)
	}

	return list
}

// ChargingSchedule returns the result of BuildChargingSchedule.
func ChargingSchedule(input ChargingScheduleInput) types.ChargingSchedule {
	schedule, err := BuildChargingSchedule(input)
	if err != nil {
		panic(err)
	}

	return schedule
}

// ChargingProfile returns the result of BuildChargingProfile.
func ChargingProfile(input ChargingProfileInput) types.ChargingProfile {
	profile, err := BuildChargingProfile(input)
	if err != nil {
		panic(err)
	}

	return profile
}
