//go:build fuzz

package fuzz

import (
	"errors"
	"math"
	"testing"

	"github.com/aasanchez/ocpp16messages/v2/unlockconnector"
	types "github.com/aasanchez/ocpp16types"
)

func FuzzUnlockConnectorReq(f *testing.F) {
	f.Add(1)
	f.Add(0)
	f.Add(-1)
	f.Add(math.MaxInt32 + 1)

	f.Fuzz(func(t *testing.T, connectorId int) {
		req, err := unlockconnector.Req(unlockconnector.ReqInput{
			ConnectorId: connectorId,
		})
		if err != nil {
			if !errors.Is(err, types.ErrInvalidValue) {
				t.Fatalf("error = %v, want wrapping ErrInvalidValue", err)
			}

			return
		}

		if connectorId <= 0 || connectorId > math.MaxInt32 {
			t.Fatalf("Req succeeded with connectorId=%d", connectorId)
		}

		if got := req.ConnectorId.Value(); got != uint32(connectorId) {
			t.Fatalf("ConnectorId = %d, want %d", got, connectorId)
		}
	})
}
