//go:build !functional && !integration

package authorize_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/authorize"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds an Authorize.conf message that accepts the idTag
// until the given expiry date.
func ExampleNewConf() {
	expiryDate, err := types.NewDateTime("2025-12-31T23:59:59Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	idTagInfo, err := types.NewIdTagInfo(types.IdTagInfoFields{
		Status:      types.AuthorizationStatusAccepted,
		ExpiryDate:  &expiryDate,
		ParentIdTag: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	conf, err := authorize.NewConf(authorize.ConfFields{IdTagInfo: idTagInfo})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", conf.IdTagInfo().Status())
	fmt.Println("expiryDate:", conf.IdTagInfo().ExpiryDate())
	// Output:
	// status: Accepted
	// expiryDate: 2025-12-31T23:59:59Z
}

// ExampleNewConf_zeroValue shows that NewConf rejects an IdTagInfo that
// [types.NewIdTagInfo] did not build. The Field of the error is the path of
// the field in the message.
func ExampleNewConf_zeroValue() {
	_, err := authorize.NewConf(authorize.ConfFields{
		IdTagInfo: types.IdTagInfo{},
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field)
	}
	// Output:
	// idTagInfo.status
}
