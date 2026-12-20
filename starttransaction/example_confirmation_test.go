//go:build !functional && !integration

package starttransaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/starttransaction"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a StartTransaction.conf message that accepts the
// transaction and gives it the id 42.
func ExampleNewConf() {
	idTagInfo, err := types.NewIdTagInfo(types.IdTagInfoFields{
		Status:      types.AuthorizationStatusAccepted,
		ExpiryDate:  nil,
		ParentIdTag: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	const id = 42

	transactionId, err := types.NewInteger(id)
	if err != nil {
		fmt.Println(err)

		return
	}

	conf, err := starttransaction.NewConf(starttransaction.ConfFields{
		IdTagInfo:     idTagInfo,
		TransactionId: transactionId,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", conf.IdTagInfo().Status())
	fmt.Println("transactionId:", conf.TransactionId())
	// Output:
	// status: Accepted
	// transactionId: 42
}
