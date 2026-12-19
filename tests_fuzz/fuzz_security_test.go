//go:build fuzz

package fuzz

import (
	"strings"
	"testing"
	"unicode/utf8"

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

// The targets below fuzz the rules that the messages of the Security
// Whitepaper add: the string[0..N] lengths, the connectorId rule of
// ExtendedTriggerMessage.req and the enumeration fields.
// SignedUpdateFirmware.req adds no rule, so it has no target.

const (
	// maxType is the length of SecurityEventNotification.req type
	// (string[50]).
	maxType = 50
	// maxText255 is the length of GetLog.conf filename and
	// SecurityEventNotification.req techInfo (string[0..255]).
	maxText255 = 255
	// maxText5500 is the length of InstallCertificate.req certificate and
	// SignCertificate.req csr (string[0..5500]).
	maxText5500 = 5500
	// maxText10000 is the length of CertificateSigned.req certificateChain
	// (string[0..10000]).
	maxText10000 = 10000
	// seedText is the text that the long seeds repeat.
	seedText = "A"
	// pemLineBreaks are the characters that PEM text adds to printable
	// ASCII.
	pemLineBreaks = "\r\n"
)

// isText reports whether each character of value is printable ASCII (32
// to 126) or one of extra.
func isText(value, extra string) bool {
	for _, char := range value {
		printable := char >= ' ' && char <= '~'
		if !printable && !strings.ContainsRune(extra, char) {
			return false
		}
	}

	return true
}

// FuzzSecurityStrings fuzzes the string[0..N] fields: the constructor
// accepts a value of at most N characters that is printable ASCII (OCPP 1.6
// section 2.2). The PEM fields also accept CR and LF (A00.FR.507).
func FuzzSecurityStrings(f *testing.F) {
	f.Add("")
	f.Add("FirmwareUpdated")
	f.Add("-----BEGIN-----\r\nMIIB\n")
	f.Add("tab\there")
	f.Add(strings.Repeat(seedText, maxType+seedOne))
	f.Add(strings.Repeat(seedText, maxText255+seedOne))

	f.Fuzz(func(t *testing.T, value string) {
		checkSecurityEventStrings(t, value)
		checkCertificateStrings(t, value)
	})
}

// checkSecurityEventStrings checks type and techInfo of
// SecurityEventNotification.req and filename of GetLog.conf.
func checkSecurityEventStrings(t *testing.T, value string) {
	t.Helper()

	count := utf8.RuneCountInString(value)
	printable := isText(value, "")

	_, err := sen.NewReq(sen.ReqFields{
		Type:      value,
		Timestamp: testutil.DateTime(fuzzTimestamp),
		TechInfo:  &value,
	})
	if (err == nil) != (printable && count <= maxType) {
		t.Fatalf("type and techInfo %q: error = %v", value, err)
	}

	_, err = getlog.NewConf(getlog.ConfFields{
		Status:   types.LogStatusEnumTypeAccepted,
		Filename: &value,
	})
	if (err == nil) != (printable && count <= maxText255) {
		t.Fatalf("filename %q: error = %v", value, err)
	}
}

// checkCertificateStrings checks certificateChain of CertificateSigned.req,
// certificate of InstallCertificate.req and csr of SignCertificate.req.
func checkCertificateStrings(t *testing.T, value string) {
	t.Helper()

	count := utf8.RuneCountInString(value)
	pem := isText(value, pemLineBreaks)

	_, err := certificatesigned.NewReq(certificatesigned.ReqFields{
		CertificateChain: value,
	})
	if (err == nil) != (pem && count <= maxText10000) {
		t.Fatalf("certificateChain: error = %v", err)
	}

	rootCertificate := types.CertificateUseEnumTypeManufacturerRootCertificate

	_, err = installcertificate.NewReq(installcertificate.ReqFields{
		CertificateType: rootCertificate,
		Certificate:     value,
	})
	if (err == nil) != (pem && count <= maxText5500) {
		t.Fatalf("certificate: error = %v", err)
	}

	_, err = signcertificate.NewReq(signcertificate.ReqFields{Csr: value})
	if (err == nil) != (pem && count <= maxText5500) {
		t.Fatalf("csr: error = %v", err)
	}
}

func FuzzExtendedTriggerMessageReq(f *testing.F) {
	f.Add("Heartbeat", seedOne)
	f.Add("", seedZero)
	f.Add("SignChargePointCertificate", seedNegative)

	f.Fuzz(func(t *testing.T, requestedMessage string, connectorId int) {
		integer := integerOrSkip(t, connectorId)
		trigger := types.MessageTriggerEnumType(requestedMessage)

		_, err := etm.NewReq(etm.ReqFields{
			RequestedMessage: trigger,
			ConnectorId:      &integer,
		})

		valid := connectorId > minConnectorId && trigger.IsValid()
		if (err == nil) != valid {
			t.Fatalf(
				"requestedMessage %q, connectorId %d: error = %v",
				requestedMessage, connectorId, err,
			)
		}
	})
}

// FuzzSecurityStatus fuzzes the enumeration fields of every message of the
// Security Whitepaper.
func FuzzSecurityStatus(f *testing.F) {
	f.Add("Accepted")
	f.Add("")
	f.Add("Uploaded")

	f.Fuzz(func(t *testing.T, status string) {
		checkCertificateStatus(t, status)
		checkLogAndFirmwareStatus(t, status)
	})
}

// checkCertificateStatus checks the enumerations of the certificate
// messages.
func checkCertificateStatus(t *testing.T, status string) {
	t.Helper()

	_, err := certificatesigned.NewConf(certificatesigned.ConfFields{
		Status: types.CertificateSignedStatusEnumType(status),
	})
	wantEnumErr(t, err, status,
		types.CertificateSignedStatusEnumType(status).IsValid())

	_, err = deletecertificate.NewConf(deletecertificate.ConfFields{
		Status: types.DeleteCertificateStatusEnumType(status),
	})
	wantEnumErr(t, err, status,
		types.DeleteCertificateStatusEnumType(status).IsValid())

	_, err = gici.NewReq(gici.ReqFields{
		CertificateType: types.CertificateUseEnumType(status),
	})
	wantEnumErr(t, err, status, types.CertificateUseEnumType(status).IsValid())

	installedStatus := types.GetInstalledCertificateStatusEnumType(status)

	_, err = gici.NewConf(gici.ConfFields{
		Status:              installedStatus,
		CertificateHashData: nil,
	})
	wantEnumErr(t, err, status, installedStatus.IsValid())

	_, err = installcertificate.NewConf(installcertificate.ConfFields{
		Status: types.CertificateStatusEnumType(status),
	})
	wantEnumErr(t, err, status,
		types.CertificateStatusEnumType(status).IsValid())

	_, err = signcertificate.NewConf(signcertificate.ConfFields{
		Status: types.GenericStatusEnumType(status),
	})
	wantEnumErr(t, err, status, types.GenericStatusEnumType(status).IsValid())
}

// checkLogAndFirmwareStatus checks the enumerations of the log, firmware
// and trigger messages.
func checkLogAndFirmwareStatus(t *testing.T, status string) {
	t.Helper()

	_, err := getlog.NewConf(getlog.ConfFields{
		Status:   types.LogStatusEnumType(status),
		Filename: nil,
	})
	wantEnumErr(t, err, status, types.LogStatusEnumType(status).IsValid())

	_, err = lsn.NewReq(lsn.ReqFields{
		Status:    types.UploadLogStatusEnumType(status),
		RequestId: nil,
	})
	wantEnumErr(t, err, status,
		types.UploadLogStatusEnumType(status).IsValid())

	_, err = sfsn.NewReq(sfsn.ReqFields{
		Status:    types.FirmwareStatusEnumType(status),
		RequestId: nil,
	})
	wantEnumErr(t, err, status, types.FirmwareStatusEnumType(status).IsValid())

	_, err = suf.NewConf(suf.ConfFields{
		Status: types.UpdateFirmwareStatusEnumType(status),
	})
	wantEnumErr(t, err, status,
		types.UpdateFirmwareStatusEnumType(status).IsValid())

	_, err = etm.NewConf(etm.ConfFields{
		Status: types.TriggerMessageStatusEnumType(status),
	})
	wantEnumErr(t, err, status,
		types.TriggerMessageStatusEnumType(status).IsValid())
}
