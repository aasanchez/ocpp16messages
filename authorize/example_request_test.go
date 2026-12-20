//go:build !functional && !integration

package authorize_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/authorize"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds an Authorize.req message. Build the idTag with the
// constructors of ocpp16types: they check the rules of chapter 7, such as
// the 20-character limit of CiString20Type.
func ExampleNewReq() {
	idTag, err := types.NewCiString20Type("RFID-TAG-12345")
	if err != nil {
		fmt.Println(err)

		return
	}

	req := authorize.NewReq(authorize.ReqFields{
		IdTag: types.NewIdToken(idTag),
	})

	fmt.Println("idTag:", req.IdTag())
	// Output:
	// idTag: RFID-TAG-12345
}
