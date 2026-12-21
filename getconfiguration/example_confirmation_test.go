//go:build !functional && !integration

package getconfiguration_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getconfiguration"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a GetConfiguration.conf message with one known key
// and one unknown key.
func ExampleNewConf() {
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

	unknownKey, err := types.NewCiString50Type("VendorKey")
	if err != nil {
		fmt.Println(err)

		return
	}

	conf := getconfiguration.NewConf(getconfiguration.ConfFields{
		ConfigurationKey: []types.KeyValue{
			types.NewKeyValue(types.KeyValueFields{
				Key:      key,
				Readonly: false,
				Value:    &value,
			}),
		},
		UnknownKey: []types.CiString50Type{unknownKey},
	})

	for _, keyValue := range conf.ConfigurationKey() {
		fmt.Println("configurationKey:", keyValue.Key(), *keyValue.Value())
	}

	fmt.Println("unknownKey:", conf.UnknownKey())
	// Output:
	// configurationKey: HeartbeatInterval 300
	// unknownKey: [VendorKey]
}
