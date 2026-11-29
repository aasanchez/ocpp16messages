// Package getcompositeschedule implements the Open Charge Point Protocol
// (OCPP) 1.6 GetCompositeSchedule message for EV charging.
//
// # Handling Rules
//
// The Central System MAY request a Composite Charging Schedule by sending
// GetCompositeSchedule.req.
//
// The Charge Point SHALL calculate and return the Composite Charging
// Schedule in GetCompositeSchedule.conf, based on all active charging
// schedules and applicable local limits.
//
// The reported schedule SHALL cover the interval from the time the request
// is received (X) up to X + Duration.
//
// If ConnectorId is set to 0, the Charge Point SHALL report the total
// expected power or current consumption of the entire Charge Point for
// the requested period.
//
// The returned schedule is indicative at the time of reporting and MAY
// change due to external factors such as local load balancing.
//
// If the Charge Point cannot report the requested schedule (e.g. unknown
// ConnectorId), it SHALL respond with status Rejected.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build GetCompositeSchedule.req with [NewReq] and [ReqFields]. NewReq returns
// an error if chargingRateUnit is present and not a value of
// ChargingRateUnitType (section 7.12). Build GetCompositeSchedule.conf with
// [NewConf] and [ConfFields]. NewConf returns an error if status is not a value
// of GetCompositeScheduleStatus (section 7.26), or if chargingSchedule is
// present and was not built by [types.NewChargingSchedule].
package getcompositeschedule
