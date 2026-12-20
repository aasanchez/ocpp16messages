//go:build !functional && !integration

package getlocallistversion_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getlocallistversion"
)

// ExampleNewReq builds a GetLocalListVersion.req message. It has no fields.
func ExampleNewReq() {
	req := getlocallistversion.NewReq()

	fmt.Printf("%+v\n", req)
	// Output:
	// {}
}
