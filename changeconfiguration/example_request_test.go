//go:build !functional && !integration

package changeconfiguration_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a ChangeConfiguration.req message. Build key and
// value with the constructors of ocpp16types: they check the rules of
// chapter 7, such as the 50-character limit of CiString50Type.
func ExampleNewReq() {
	key, err := types.NewCiString50Type("HeartbeatInterval")
	if err != nil {
		fmt.Println(err)

		return
	}

	value, err := types.NewCiString500Type("300")
	if err != nil {
		fmt.Println(err)

		return
	}

	req := changeconfiguration.NewReq(changeconfiguration.ReqFields{
		Key:   key,
		Value: value,
	})

	fmt.Println("key:", req.Key())
	fmt.Println("value:", req.Value())
	// Output:
	// key: HeartbeatInterval
	// value: 300
}
