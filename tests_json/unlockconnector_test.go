package testsjson_test

import (
	"testing"

	uc "github.com/aasanchez/ocpp16messages/v2/unlockconnector"
)

func TestUnlockConnectorReq_JSONRoundTrip(t *testing.T) {
	t.Parallel()

	req, err := uc.Req(uc.ReqInput{ConnectorId: 1})
	if err != nil {
		t.Fatalf("unlockconnector.Req: %v", err)
	}

	assertAllFieldsValid(t, req)
	roundTripJSON(t, req)
}

func TestUnlockConnectorConf_JSONRoundTrip(t *testing.T) {
	t.Parallel()

	conf, err := uc.Conf(uc.ConfInput{
		Status: "Unlocked",
	})
	if err != nil {
		t.Fatalf("unlockconnector.Conf: %v", err)
	}

	assertAllFieldsValid(t, conf)
	roundTripJSON(t, conf)
}
