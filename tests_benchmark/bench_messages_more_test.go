//go:build bench

package benchmark

import (
	"testing"

	ccp "github.com/aasanchez/ocpp16messages/clearchargingprofile"
	gconf "github.com/aasanchez/ocpp16messages/getconfiguration"
	gd "github.com/aasanchez/ocpp16messages/getdiagnostics"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	rn "github.com/aasanchez/ocpp16messages/reservenow"
	sll "github.com/aasanchez/ocpp16messages/sendlocallist"
	scp "github.com/aasanchez/ocpp16messages/setchargingprofile"
	uf "github.com/aasanchez/ocpp16messages/updatefirmware"
	types "github.com/aasanchez/ocpp16types"
)

func BenchmarkGetConfigurationReq_SingleKey(b *testing.B) {
	b.ReportAllocs()

	fields := gconf.ReqFields{
		Key: []types.CiString50Type{testutil.CiString50("HeartbeatInterval")},
	}

	for b.Loop() {
		_ = gconf.NewReq(fields)
	}
}

func BenchmarkGetConfigurationReq_25Keys(b *testing.B) {
	b.ReportAllocs()

	keys := make([]types.CiString50Type, 0, 25)
	for range 25 {
		keys = append(keys, testutil.CiString50("HeartbeatInterval"))
	}

	fields := gconf.ReqFields{Key: keys}

	for b.Loop() {
		_ = gconf.NewReq(fields)
	}
}

func BenchmarkClearChargingProfileReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	id := 1
	connectorId := 0
	stackLevel := 0
	purpose := types.ChargingProfilePurposeTypeTxProfile.String()

	input := ccp.ReqInput{
		Id:                     &id,
		ConnectorId:            &connectorId,
		ChargingProfilePurpose: &purpose,
		StackLevel:             &stackLevel,
	}

	for i := 0; i < b.N; i++ {
		if _, err := ccp.Req(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetDiagnosticsReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	retries := 3
	retryInterval := 60
	startTime := sampleTimestamp
	stopTime := "2025-01-02T16:00:00Z"

	input := gd.ReqInput{
		Location:      "https://example.com/upload",
		Retries:       &retries,
		RetryInterval: &retryInterval,
		StartTime:     &startTime,
		StopTime:      &stopTime,
	}

	for i := 0; i < b.N; i++ {
		if _, err := gd.Req(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetDiagnosticsConf_WithFileName(b *testing.B) {
	b.ReportAllocs()

	fileName := "diagnostics.log"
	input := gd.ConfInput{FileName: &fileName}

	for i := 0; i < b.N; i++ {
		if _, err := gd.Conf(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUpdateFirmwareReq_AllOptionals(b *testing.B) {
	b.ReportAllocs()

	retries := 3
	retryInterval := 60

	input := uf.ReqInput{
		Location:      "https://example.com/firmware.bin",
		RetrieveDate:  sampleTimestamp,
		Retries:       &retries,
		RetryInterval: &retryInterval,
	}

	for i := 0; i < b.N; i++ {
		if _, err := uf.Req(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReserveNowReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	parentIdTag := "PARENT-1"
	input := rn.ReqInput{
		ReservationId: 1,
		ConnectorId:   1,
		IdTag:         "TAG-1",
		ExpiryDate:    "2025-01-02T16:00:00Z",
		ParentIdTag:   &parentIdTag,
	}

	for i := 0; i < b.N; i++ {
		if _, err := rn.Req(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSendLocalListConf(b *testing.B) {
	b.ReportAllocs()

	input := sll.ConfInput{Status: types.UpdateStatusAccepted.String()}

	for i := 0; i < b.N; i++ {
		if _, err := sll.Conf(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSetChargingProfileConf(b *testing.B) {
	b.ReportAllocs()

	input := scp.ConfInput{Status: types.ChargingProfileStatusAccepted.String()}

	for i := 0; i < b.N; i++ {
		if _, err := scp.Conf(input); err != nil {
			b.Fatal(err)
		}
	}
}
