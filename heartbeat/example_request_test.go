package heartbeat_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/heartbeat"
)

// ExampleNewReq builds a Heartbeat.req message. It has no fields.
func ExampleNewReq() {
	req := heartbeat.NewReq()

	fmt.Printf("%+v\n", req)
	// Output:
	// {}
}
