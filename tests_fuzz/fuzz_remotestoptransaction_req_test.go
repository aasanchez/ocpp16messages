//go:build fuzz

package fuzz

import (
	"errors"
	"math"
	"testing"

	"github.com/aasanchez/ocpp16messages/remotestoptransaction"
	types "github.com/aasanchez/ocpp16types"
)

func FuzzRemoteStopTransactionReq(f *testing.F) {
	f.Add(1)
	f.Add(0)
	f.Add(-1)
	f.Add(math.MaxInt32 + 1)

	f.Fuzz(func(t *testing.T, transactionId int) {
		req, err := remotestoptransaction.Req(remotestoptransaction.ReqInput{
			TransactionId: transactionId,
		})
		if err != nil {
			if !errors.Is(err, types.ErrInvalidValue) {
				t.Fatalf("error = %v, want wrapping ErrInvalidValue", err)
			}

			return
		}

		if transactionId < math.MinInt32 || transactionId > math.MaxInt32 {
			t.Fatalf("Req succeeded with transactionId=%d", transactionId)
		}

		if got := req.TransactionId.Value(); got != int32(transactionId) {
			t.Fatalf("TransactionId = %d, want %d", got, transactionId)
		}
	})
}
