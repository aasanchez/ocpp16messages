//go:build race

package race

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/aasanchez/ocpp16messages/certificatesigned"
	"github.com/aasanchez/ocpp16messages/deletecertificate"
	etm "github.com/aasanchez/ocpp16messages/extendedtriggermessage"
	gici "github.com/aasanchez/ocpp16messages/getinstalledcertificateids"
	"github.com/aasanchez/ocpp16messages/getlog"
	"github.com/aasanchez/ocpp16messages/installcertificate"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
	lsn "github.com/aasanchez/ocpp16messages/logstatusnotification"
	sen "github.com/aasanchez/ocpp16messages/securityeventnotification"
	"github.com/aasanchez/ocpp16messages/signcertificate"
	sfsn "github.com/aasanchez/ocpp16messages/signedfirmwarestatusnotification"
	suf "github.com/aasanchez/ocpp16messages/signedupdatefirmware"
	types "github.com/aasanchez/ocpp16types"
)

// The tests below change the fields the caller passed in (worker 0) while
// the other workers read the message, as in race_core_charge_point_test.go.
// They cover the messages of the Security Whitepaper.

// sampleTechInfo is the techInfo of SecurityEventNotification.req.
const sampleTechInfo = "firmware 1.2.0"

func TestRace_GetInstalledCertificateIdsConf(t *testing.T) {
	t.Parallel()

	fields := gici.ConfFields{
		Status: types.GetInstalledCertificateStatusEnumTypeAccepted,
		CertificateHashData: []types.CertificateHashDataType{
			testutil.CertificateHashData(),
		},
	}
	want := fields.CertificateHashData[firstIndex].SerialNumber().Value()

	conf, err := gici.NewConf(fields)
	if err != nil {
		t.Fatalf("getinstalledcertificateids.NewConf: %v", err)
	}

	runConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			hashData := fields.CertificateHashData
			hashData[firstIndex] = types.CertificateHashDataType{}

			return nil
		}

		got := conf.CertificateHashData()[firstIndex].SerialNumber().Value()
		if got != want {
			return fmt.Errorf(
				"%w: SerialNumber() = %q, want %q", errChanged, got, want,
			)
		}

		return nil
	})
}

func TestRace_GetLogReq(t *testing.T) {
	t.Parallel()

	retries := testutil.Integer(sampleRetries)
	fields := getlog.ReqFields{
		LogType:       types.LogEnumTypeDiagnosticsLog,
		RequestId:     testutil.Integer(sampleId),
		Retries:       &retries,
		RetryInterval: nil,
		Log:           testutil.LogParameters(),
	}

	req, err := getlog.NewReq(fields)
	if err != nil {
		t.Fatalf("getlog.NewReq: %v", err)
	}

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.Retries = testutil.Integer(iteration)

			return nil
		}

		if got := req.Retries().Value(); got != sampleRetries {
			return fmt.Errorf("%w: Retries() = %d, want 3", errChanged, got)
		}

		return nil
	})
}

func TestRace_SecurityEventNotificationReq(t *testing.T) {
	t.Parallel()

	techInfo := sampleTechInfo
	fields := sen.ReqFields{
		Type:      sen.EventFirmwareUpdated,
		Timestamp: testutil.DateTime(raceTimestamp),
		TechInfo:  &techInfo,
	}

	req, err := sen.NewReq(fields)
	if err != nil {
		t.Fatalf("securityeventnotification.NewReq: %v", err)
	}

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.TechInfo = strconv.Itoa(iteration)

			return nil
		}

		if got := *req.TechInfo(); got != sampleTechInfo {
			return fmt.Errorf(
				"%w: TechInfo() = %q, want %q",
				errChanged, got, sampleTechInfo,
			)
		}

		return nil
	})
}

func TestRace_SignedUpdateFirmwareReq(t *testing.T) {
	t.Parallel()

	retries := testutil.Integer(sampleRetries)
	fields := suf.ReqFields{
		Retries:       &retries,
		RetryInterval: nil,
		RequestId:     testutil.Integer(sampleId),
		Firmware:      testutil.Firmware(),
	}
	req := suf.NewReq(fields)

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.Retries = testutil.Integer(iteration)

			return nil
		}

		if got := req.Retries().Value(); got != sampleRetries {
			return fmt.Errorf("%w: Retries() = %d, want 3", errChanged, got)
		}

		return nil
	})
}

func TestRace_ExtendedTriggerMessageReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(sampleId)
	fields := etm.ReqFields{
		RequestedMessage: types.MessageTriggerEnumTypeHeartbeat,
		ConnectorId:      &connectorId,
	}

	req, err := etm.NewReq(fields)
	if err != nil {
		t.Fatalf("extendedtriggermessage.NewReq: %v", err)
	}

	runConcurrent(t, func(worker, iteration int) error {
		if worker == writerWorker {
			*fields.ConnectorId = testutil.Integer(iteration)

			return nil
		}

		if got := req.ConnectorId().Value(); got != sampleId {
			return fmt.Errorf("%w: ConnectorId() = %d, want 1", errChanged, got)
		}

		return nil
	})
}

// TestRace_SecurityMessages builds the other messages of the Security
// Whitepaper from many goroutines at once.
func TestRace_SecurityMessages(t *testing.T) {
	t.Parallel()

	runConcurrent(t, func(_, _ int) error {
		_ = lsn.NewConf()
		_ = sen.NewConf()
		_ = sfsn.NewConf()

		return buildSecurityMessages()
	})
}

// buildSecurityMessages builds the Security Whitepaper messages that have a
// rule, and returns the first error.
func buildSecurityMessages() error {
	err := buildCertificateMessages()
	if err != nil {
		return err
	}

	_, err = lsn.NewReq(lsn.ReqFields{
		Status:    types.UploadLogStatusEnumTypeUploaded,
		RequestId: nil,
	})
	if err != nil {
		return fmt.Errorf("logstatusnotification.NewReq: %w", err)
	}

	_, err = sfsn.NewReq(sfsn.ReqFields{
		Status:    types.FirmwareStatusEnumTypeDownloaded,
		RequestId: nil,
	})
	if err != nil {
		return fmt.Errorf("signedfirmwarestatusnotification.NewReq: %w", err)
	}

	return nil
}

// buildCertificateMessages builds the certificate messages of the Security
// Whitepaper, and returns the first error.
func buildCertificateMessages() error {
	_, err := certificatesigned.NewReq(certificatesigned.ReqFields{
		CertificateChain: "-----BEGIN CERTIFICATE-----",
	})
	if err != nil {
		return fmt.Errorf("certificatesigned.NewReq: %w", err)
	}

	_, err = deletecertificate.NewReq(deletecertificate.ReqFields{
		CertificateHashData: testutil.CertificateHashData(),
	})
	if err != nil {
		return fmt.Errorf("deletecertificate.NewReq: %w", err)
	}

	rootCertificate := types.CertificateUseEnumTypeCentralSystemRootCertificate

	_, err = installcertificate.NewReq(installcertificate.ReqFields{
		CertificateType: rootCertificate,
		Certificate:     "-----BEGIN CERTIFICATE-----",
	})
	if err != nil {
		return fmt.Errorf("installcertificate.NewReq: %w", err)
	}

	_, err = signcertificate.NewConf(signcertificate.ConfFields{
		Status: types.GenericStatusEnumTypeAccepted,
	})
	if err != nil {
		return fmt.Errorf("signcertificate.NewConf: %w", err)
	}

	return nil
}
