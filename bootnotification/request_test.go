//go:build !functional && !integration

package bootnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

const (
	testVendor  = "VendorX"
	testModel   = "ModelY"
	testSerial  = "SN-1"
	testFw      = "1.2.3"
	testIccid   = "ICCID-1"
	testImsi    = "IMSI-1"
	testChanged = "changed"
)

func fullReqFields() bootnotification.ReqFields {
	boxSerial := testutil.CiString25(testSerial)
	pointSerial := testutil.CiString25(testSerial)
	firmware := testutil.CiString50(testFw)
	iccid := testutil.CiString20(testIccid)
	imsi := testutil.CiString20(testImsi)
	meterSerial := testutil.CiString25(testSerial)
	meterType := testutil.CiString25(testSerial)

	return bootnotification.ReqFields{
		ChargeBoxSerialNumber:   &boxSerial,
		ChargePointModel:        testutil.CiString20(testModel),
		ChargePointSerialNumber: &pointSerial,
		ChargePointVendor:       testutil.CiString20(testVendor),
		FirmwareVersion:         &firmware,
		Iccid:                   &iccid,
		Imsi:                    &imsi,
		MeterSerialNumber:       &meterSerial,
		MeterType:               &meterType,
	}
}

func TestNewReq(t *testing.T) {
	t.Parallel()

	req := bootnotification.NewReq(fullReqFields())

	got := map[string]string{
		"chargeBoxSerialNumber":   req.ChargeBoxSerialNumber().String(),
		"chargePointModel":        req.ChargePointModel().String(),
		"chargePointSerialNumber": req.ChargePointSerialNumber().String(),
		"chargePointVendor":       req.ChargePointVendor().String(),
		"firmwareVersion":         req.FirmwareVersion().String(),
		"iccid":                   req.Iccid().String(),
		"imsi":                    req.Imsi().String(),
		"meterSerialNumber":       req.MeterSerialNumber().String(),
		"meterType":               req.MeterType().String(),
	}
	want := map[string]string{
		"chargeBoxSerialNumber":   testSerial,
		"chargePointModel":        testModel,
		"chargePointSerialNumber": testSerial,
		"chargePointVendor":       testVendor,
		"firmwareVersion":         testFw,
		"iccid":                   testIccid,
		"imsi":                    testImsi,
		"meterSerialNumber":       testSerial,
		"meterType":               testSerial,
	}

	for field, value := range want {
		if got[field] != value {
			t.Errorf("%s = %q, want %q", field, got[field], value)
		}
	}
}

func TestNewReq_RequiredOnly(t *testing.T) {
	t.Parallel()

	req := bootnotification.NewReq(bootnotification.ReqFields{
		ChargeBoxSerialNumber:   nil,
		ChargePointModel:        testutil.CiString20(testModel),
		ChargePointSerialNumber: nil,
		ChargePointVendor:       testutil.CiString20(testVendor),
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterSerialNumber:       nil,
		MeterType:               nil,
	})

	if req.ChargeBoxSerialNumber() != nil ||
		req.ChargePointSerialNumber() != nil ||
		req.FirmwareVersion() != nil || req.Iccid() != nil ||
		req.Imsi() != nil || req.MeterSerialNumber() != nil ||
		req.MeterType() != nil {
		t.Errorf("optional field set, want nil: %+v", req)
	}
}

// A change to a field the caller passed in, or to a value an accessor
// returned, does not change the message.
func TestNewReq_Immutable(t *testing.T) {
	t.Parallel()

	fields := fullReqFields()
	req := bootnotification.NewReq(fields)

	*fields.FirmwareVersion = testutil.CiString50(testChanged)
	*req.Iccid() = testutil.CiString20(testChanged)

	if got := req.FirmwareVersion().String(); got != testFw {
		t.Errorf(testutil.ErrorMismatch, testFw, got)
	}

	if got := req.Iccid().String(); got != testIccid {
		t.Errorf(testutil.ErrorMismatch, testIccid, got)
	}
}
