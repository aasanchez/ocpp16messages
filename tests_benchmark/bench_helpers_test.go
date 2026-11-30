//go:build bench

package benchmark

// Sample wire values that the benchmarks share.
const (
	sampleTimestamp = "2025-01-02T15:00:00Z"
	sampleValue     = "12345"

	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
	// sampleStackLevel is the lowest stackLevel.
	sampleStackLevel = 0
	// sampleInterval is a heartbeat interval in seconds.
	sampleInterval = 300
	// sampleMeterStop is a meter value in Wh.
	sampleMeterStop = 100
	// sampleDuration is a schedule duration in seconds.
	sampleDuration = 3600
	// sampleMinChargingRate is a minChargingRate in W.
	sampleMinChargingRate = 6.0
	// sampleFirstPeriod and sampleSecondPeriod are startPeriod values in
	// seconds.
	sampleFirstPeriod  = 0
	sampleSecondPeriod = 1800
	// sampleFirstLimit and sampleSecondLimit are period limits in W.
	sampleFirstLimit  = 11000.0
	sampleSecondLimit = 7400.0
	// sampleRetries and sampleRetryInterval are retry settings.
	sampleRetries       = 3
	sampleRetryInterval = 60
	// sampleConfigurationKey is a standard configuration key.
	sampleConfigurationKey = "HeartbeatInterval"
)
