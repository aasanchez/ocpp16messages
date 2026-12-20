//go:build !functional && !integration

package stoptransaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a StopTransaction.conf message with an idTagInfo.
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

	conf, err := stoptransaction.NewConf(stoptransaction.ConfFields{
		IdTagInfo: &idTagInfo,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", conf.IdTagInfo().Status())
	// Output:
	// status: Accepted
}

// ExampleNewConf_withoutIdTagInfo builds a StopTransaction.conf message
// without idTagInfo: a transaction may have been stopped without an
// identifier (section 6.50).
func ExampleNewConf_withoutIdTagInfo() {
	conf, err := stoptransaction.NewConf(stoptransaction.ConfFields{
		IdTagInfo: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("idTagInfo:", conf.IdTagInfo())
	// Output:
	// idTagInfo: <nil>
}
