package bootnotification_test

import (
	"strings"
	"testing"

	bn "github.com/aasanchez/ocpp16messages/bootnotification"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
)

const (
	vendorABC    = "VendorABC"
	modelXYZ     = "ModelXYZ"
	errVendor    = "chargePointVendor"
	errModel     = "chargePointModel"
	errSerial    = "chargePointSerialNumber"
	errFirmware  = "firmwareVersion"
	errIccid     = "iccid"
	longString21 = "123456789012345678901"
	longString26 = "12345678901234567890123456"
	longString51 = "123456789012345678901234567890123456789012345678901"
)

func TestReq_Valid_RequiredOnly(t *testing.T) {
	t.Parallel()

	req, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       vendorABC,
		ChargePointModel:        modelXYZ,
		ChargePointSerialNumber: nil,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.ChargePointVendor.Value() != vendorABC {
		t.Errorf(
			testutil.ErrorMismatch,
			vendorABC,
			req.ChargePointVendor.Value(),
		)
	}

	if req.ChargePointModel.Value() != modelXYZ {
		t.Errorf(testutil.ErrorMismatch, modelXYZ, req.ChargePointModel.Value())
	}
}

func TestReq_Valid_AllFields(t *testing.T) {
	t.Parallel()

	serial := "SN12345"
	chargeBox := "CB12345"
	firmware := "1.0.0"
	iccid := "89012345678901234567"
	imsi := "310150123456789"
	meterType := "ABB"
	meterSerial := "MS12345"

	req, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       vendorABC,
		ChargePointModel:        modelXYZ,
		ChargePointSerialNumber: &serial,
		ChargeBoxSerialNumber:   &chargeBox,
		FirmwareVersion:         &firmware,
		Iccid:                   &iccid,
		Imsi:                    &imsi,
		MeterType:               &meterType,
		MeterSerialNumber:       &meterSerial,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	verifyAllFieldsNotNil(t, req)
}

func verifyAllFieldsNotNil(t *testing.T, req bn.ReqMessage) {
	t.Helper()

	if req.ChargePointSerialNumber == nil {
		t.Errorf(testutil.ErrorWantNonNil, "ChargePointSerialNumber")
	}

	if req.ChargeBoxSerialNumber == nil {
		t.Errorf(testutil.ErrorWantNonNil, "ChargeBoxSerialNumber")
	}

	if req.FirmwareVersion == nil {
		t.Errorf(testutil.ErrorWantNonNil, "FirmwareVersion")
	}

	if req.Iccid == nil {
		t.Errorf(testutil.ErrorWantNonNil, "Iccid")
	}

	if req.Imsi == nil {
		t.Errorf(testutil.ErrorWantNonNil, "Imsi")
	}

	if req.MeterType == nil {
		t.Errorf(testutil.ErrorWantNonNil, "MeterType")
	}

	if req.MeterSerialNumber == nil {
		t.Errorf(testutil.ErrorWantNonNil, "MeterSerialNumber")
	}
}

// An empty CiString is a valid value (sections 7.15 to 7.19 and errata
// v4.0 items 3.58 to 3.62), so the message accepts it.
func TestReq_EmptyVendorAccepted(t *testing.T) {
	t.Parallel()

	_, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       "",
		ChargePointModel:        modelXYZ,
		ChargePointSerialNumber: nil,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

// An empty CiString is a valid value (sections 7.15 to 7.19 and errata
// v4.0 items 3.58 to 3.62), so the message accepts it.
func TestReq_EmptyModelAccepted(t *testing.T) {
	t.Parallel()

	_, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       vendorABC,
		ChargePointModel:        "",
		ChargePointSerialNumber: nil,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_VendorTooLong(t *testing.T) {
	t.Parallel()

	_, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       longString21,
		ChargePointModel:        modelXYZ,
		ChargePointSerialNumber: nil,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "vendor too long")
	}

	if !strings.Contains(err.Error(), errVendor) {
		t.Errorf(testutil.ErrorWantContains, err, errVendor)
	}
}

func TestReq_ModelTooLong(t *testing.T) {
	t.Parallel()

	_, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       vendorABC,
		ChargePointModel:        longString21,
		ChargePointSerialNumber: nil,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "model too long")
	}

	if !strings.Contains(err.Error(), errModel) {
		t.Errorf(testutil.ErrorWantContains, err, errModel)
	}
}

func TestReq_SerialNumberTooLong(t *testing.T) {
	t.Parallel()

	serial := longString26

	_, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       vendorABC,
		ChargePointModel:        modelXYZ,
		ChargePointSerialNumber: &serial,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "serial number too long")
	}

	if !strings.Contains(err.Error(), errSerial) {
		t.Errorf(testutil.ErrorWantContains, err, errSerial)
	}
}

func TestReq_FirmwareVersionTooLong(t *testing.T) {
	t.Parallel()

	firmware := longString51

	_, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       vendorABC,
		ChargePointModel:        modelXYZ,
		ChargePointSerialNumber: nil,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         &firmware,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "firmware version too long")
	}

	if !strings.Contains(err.Error(), errFirmware) {
		t.Errorf(testutil.ErrorWantContains, err, errFirmware)
	}
}

func TestReq_IccidTooLong(t *testing.T) {
	t.Parallel()

	iccid := longString21

	_, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       vendorABC,
		ChargePointModel:        modelXYZ,
		ChargePointSerialNumber: nil,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   &iccid,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "iccid too long")
	}

	if !strings.Contains(err.Error(), errIccid) {
		t.Errorf(testutil.ErrorWantContains, err, errIccid)
	}
}

func TestReq_MultipleErrors(t *testing.T) {
	t.Parallel()

	serial := longString26
	iccid := longString21

	_, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       testutil.NonPrintable,
		ChargePointModel:        testutil.NonPrintable,
		ChargePointSerialNumber: &serial,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   &iccid,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err == nil {
		t.Error("Req() error = nil, want multiple errors")
	}

	errStr := err.Error()

	if !strings.Contains(errStr, errVendor) {
		t.Errorf(testutil.ErrorWantContains, err, errVendor)
	}

	if !strings.Contains(errStr, errModel) {
		t.Errorf(testutil.ErrorWantContains, err, errModel)
	}

	if !strings.Contains(errStr, errSerial) {
		t.Errorf(testutil.ErrorWantContains, err, errSerial)
	}

	if !strings.Contains(errStr, errIccid) {
		t.Errorf(testutil.ErrorWantContains, err, errIccid)
	}
}

func TestReq_InvalidCharacters(t *testing.T) {
	t.Parallel()

	_, err := bn.Req(bn.ReqInput{
		ChargePointVendor:       "Vendor\x00ABC",
		ChargePointModel:        modelXYZ,
		ChargePointSerialNumber: nil,
		ChargeBoxSerialNumber:   nil,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterType:               nil,
		MeterSerialNumber:       nil,
	})
	if err == nil {
		t.Errorf(testutil.ErrorWantNil, "invalid characters in vendor")
	}

	if !strings.Contains(err.Error(), errVendor) {
		t.Errorf(testutil.ErrorWantContains, err, errVendor)
	}
}
