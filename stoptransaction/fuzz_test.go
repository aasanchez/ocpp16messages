//go:build !functional && !integration

package stoptransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	fuzzTimestamp = "2025-01-02T15:00:00Z"
)

func FuzzStopTransactionReq(f *testing.F) {
	f.Add(true, "Local")
	f.Add(true, "")
	f.Add(false, "")
	f.Add(true, "local")

	f.Fuzz(func(t *testing.T, hasReason bool, reason string) {
		var reasonPtr *types.Reason

		if hasReason {
			value := types.Reason(reason)
			reasonPtr = &value
		}

		_, err := stoptransaction.NewReq(stoptransaction.ReqFields{
			IdTag:           nil,
			MeterStop:       types.Integer{},
			Timestamp:       testutil.DateTime(fuzzTimestamp),
			TransactionId:   types.Integer{},
			Reason:          reasonPtr,
			TransactionData: nil,
		})

		testutil.WantEnumErr(
			t, err, reason, !hasReason || types.Reason(reason).IsValid(),
		)
	})
}
