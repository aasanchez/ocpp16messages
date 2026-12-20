//go:build !functional && !integration

package heartbeat_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/heartbeat"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a Heartbeat.conf message. NewDateTime accepts an
// offset and stores the time in UTC.
func ExampleNewConf() {
	currentTime, err := types.NewDateTime("2025-01-02T16:00:00+01:00")
	if err != nil {
		fmt.Println(err)

		return
	}

	conf := heartbeat.NewConf(heartbeat.ConfFields{CurrentTime: currentTime})

	fmt.Println("currentTime:", conf.CurrentTime())
	// Output:
	// currentTime: 2025-01-02T15:00:00Z
}
