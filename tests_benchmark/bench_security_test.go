//go:build bench

package benchmark

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/certificatesigned"
	"github.com/aasanchez/ocpp16messages/deletecertificate"
	etm "github.com/aasanchez/ocpp16messages/extendedtriggermessage"
	gici "github.com/aasanchez/ocpp16messages/getinstalledcertificateids"
	"github.com/aasanchez/ocpp16messages/getlog"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	sen "github.com/aasanchez/ocpp16messages/securityeventnotification"
	suf "github.com/aasanchez/ocpp16messages/signedupdatefirmware"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// maxCertificateChain is the length of certificateChain
	// (string[0..10000]).
	maxCertificateChain = 10000
	// sampleHashCount is the number of certificates that
	// GetInstalledCertificateIds.conf reports.
	sampleHashCount = 10
)

// BenchmarkCertificateSignedReq_MaxChain measures the length check of the
// longest certificateChain.
func BenchmarkCertificateSignedReq_MaxChain(b *testing.B) {
	b.ReportAllocs()

	fields := certificatesigned.ReqFields{
		CertificateChain: strings.Repeat("A", maxCertificateChain),
	}

	for b.Loop() {
		_, err := certificatesigned.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDeleteCertificateReq(b *testing.B) {
	b.ReportAllocs()

	fields := deletecertificate.ReqFields{
		CertificateHashData: testutil.CertificateHashData(),
	}

	for b.Loop() {
		_, err := deletecertificate.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetInstalledCertificateIdsConf_ManyHashes(b *testing.B) {
	b.ReportAllocs()

	hashData := make([]types.CertificateHashDataType, sampleHashCount)
	for index := range hashData {
		hashData[index] = testutil.CertificateHashData()
	}

	status := types.GetInstalledCertificateStatusEnumTypeAccepted
	fields := gici.ConfFields{
		Status:              status,
		CertificateHashData: hashData,
	}

	for b.Loop() {
		_, err := gici.NewConf(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetLogReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(sampleRetries)
	retryInterval := testutil.Integer(sampleRetryInterval)
	fields := getlog.ReqFields{
		LogType:       types.LogEnumTypeSecurityLog,
		RequestId:     testutil.Integer(sampleId),
		Retries:       &retries,
		RetryInterval: &retryInterval,
		Log:           testutil.LogParameters(),
	}

	for b.Loop() {
		_, err := getlog.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSecurityEventNotificationReq(b *testing.B) {
	b.ReportAllocs()

	techInfo := "firmware 1.2.0"
	fields := sen.ReqFields{
		Type:      sen.EventFirmwareUpdated,
		Timestamp: testutil.DateTime(sampleTimestamp),
		TechInfo:  &techInfo,
	}

	for b.Loop() {
		_, err := sen.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSignedUpdateFirmwareReq_AllFields(b *testing.B) {
	b.ReportAllocs()

	retries := testutil.Integer(sampleRetries)
	retryInterval := testutil.Integer(sampleRetryInterval)
	fields := suf.ReqFields{
		Retries:       &retries,
		RetryInterval: &retryInterval,
		RequestId:     testutil.Integer(sampleId),
		Firmware:      testutil.Firmware(),
	}

	for b.Loop() {
		_ = suf.NewReq(fields)
	}
}

func BenchmarkExtendedTriggerMessageReq(b *testing.B) {
	b.ReportAllocs()

	connectorId := testutil.Integer(sampleId)
	fields := etm.ReqFields{
		RequestedMessage: types.MessageTriggerEnumTypeStatusNotification,
		ConnectorId:      &connectorId,
	}

	for b.Loop() {
		_, err := etm.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
