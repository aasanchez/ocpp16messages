//go:build !functional && !integration

package remotestoptransaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

const exampleTransactionId = 12345

// ExampleNewReq builds a RemoteStopTransaction.req message for a
// transaction.
func ExampleNewReq() {
	transactionId, err := types.NewInteger(exampleTransactionId)
	if err != nil {
		fmt.Println(err)

		return
	}

	req := remotestoptransaction.NewReq(remotestoptransaction.ReqFields{
		TransactionId: transactionId,
	})

	fmt.Println("transactionId:", req.TransactionId())
	// Output:
	// transactionId: 12345
}
