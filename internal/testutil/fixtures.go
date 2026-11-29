package testutil

import types "github.com/aasanchez/ocpp16types"

// The functions below build a value that is valid by design, for a test. They
// panic if the build fails, because that means a broken test, not a broken
// message.

// must returns value, or panics with err.
func must[T any](value T, err error) T { //nolint:ireturn // T is concrete.
	if err != nil {
		panic(err)
	}

	return value
}

// CiString20 returns the CiString20Type for value.
func CiString20(value string) types.CiString20Type {
	return must(types.NewCiString20Type(value))
}

// CiString25 returns the CiString25Type for value.
func CiString25(value string) types.CiString25Type {
	return must(types.NewCiString25Type(value))
}

// CiString50 returns the CiString50Type for value.
func CiString50(value string) types.CiString50Type {
	return must(types.NewCiString50Type(value))
}

// CiString255 returns the CiString255Type for value.
func CiString255(value string) types.CiString255Type {
	return must(types.NewCiString255Type(value))
}

// CiString500 returns the CiString500Type for value.
func CiString500(value string) types.CiString500Type {
	return must(types.NewCiString500Type(value))
}

// IdToken returns the IdToken for value.
func IdToken(value string) types.IdToken {
	return types.NewIdToken(CiString20(value))
}

// Integer returns the Integer for value.
func Integer(value int) types.Integer {
	return must(types.NewInteger(value))
}

// DateTime returns the DateTime for value, an RFC 3339 date and time.
func DateTime(value string) types.DateTime {
	return must(types.NewDateTime(value))
}

// IdTagInfo returns the result of BuildIdTagInfo.
func IdTagInfo(input IdTagInfoInput) types.IdTagInfo {
	return must(BuildIdTagInfo(input))
}

// SimpleMeterValue returns a MeterValue at timestamp, an RFC 3339 date and
// time, with one sampled value that holds value and no optional field.
func SimpleMeterValue(timestamp, value string) types.MeterValue {
	return must(BuildMeterValue(MeterValueInput{
		Timestamp: timestamp,
		SampledValue: []SampledValueInput{{
			Value:     value,
			Context:   nil,
			Format:    nil,
			Measurand: nil,
			Phase:     nil,
			Location:  nil,
			Unit:      nil,
		}},
	}))
}
