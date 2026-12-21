//go:build !functional && !integration

package heartbeat_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/heartbeat"
)

// ExampleNewReq builds a Heartbeat.req message. It has no fields.
func ExampleNewReq() {
	req := heartbeat.NewReq()

	fmt.Printf("%+v\n", req)
	// Output:
	// {}
}
