//go:build !functional && !integration

package getlocallistversion_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	types "github.com/evcorehq/ocpp16types"
)

const exampleListVersion = 5

// ExampleNewConf builds a GetLocalListVersion.conf message with the version
// of the local authorization list.
func ExampleNewConf() {
	listVersion, err := types.NewInteger(exampleListVersion)
	if err != nil {
		fmt.Println(err)

		return
	}

	conf := getlocallistversion.NewConf(getlocallistversion.ConfFields{
		ListVersion: listVersion,
	})

	fmt.Println("listVersion:", conf.ListVersion())
	// Output:
	// listVersion: 5
}
