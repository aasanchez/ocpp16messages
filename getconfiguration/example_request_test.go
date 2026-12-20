//go:build !functional && !integration

package getconfiguration_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getconfiguration"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a GetConfiguration.req message that asks for one key.
func ExampleNewReq() {
	key, err := types.NewCiString50Type("HeartbeatInterval")
	if err != nil {
		fmt.Println(err)

		return
	}

	req := getconfiguration.NewReq(getconfiguration.ReqFields{
		Key: []types.CiString50Type{key},
	})

	fmt.Println("key:", req.Key())
	// Output:
	// key: [HeartbeatInterval]
}

// ExampleNewReq_allKeys builds a GetConfiguration.req message without key.
// Section 5.8: "If the list of keys in the request PDU is empty or missing
// (it is optional), the Charge Point SHALL return a list of all
// configuration settings in GetConfiguration.conf."
func ExampleNewReq_allKeys() {
	req := getconfiguration.NewReq(getconfiguration.ReqFields{Key: nil})

	fmt.Println("key:", req.Key())
	// Output:
	// key: []
}
