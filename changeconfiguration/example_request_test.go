package changeconfiguration_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/changeconfiguration"
)

const (
	keyLabel   = "Key:"
	valueLabel = "Value:"
)

// ExampleReq demonstrates creating a valid ChangeConfiguration.req message
// to change the HeartbeatInterval configuration.
func ExampleReq() {
	req, err := changeconfiguration.Req(changeconfiguration.ReqInput{
		Key:   "HeartbeatInterval",
		Value: "900",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(keyLabel, req.Key.Value())
	fmt.Println(valueLabel, req.Value.Value())
	// Output:
	// Key: HeartbeatInterval
	// Value: 900
}

// ExampleReq_keyTooLong demonstrates the error returned when
// the key exceeds 50 characters.
func ExampleReq_keyTooLong() {
	_, err := changeconfiguration.Req(changeconfiguration.ReqInput{
		Key:   "ThisKeyIsWayTooLongAndExceedsTheFiftyCharacterLimit",
		Value: "900",
	})
	if err != nil {
		fmt.Println("Error: key too long")
	}
	// Output:
	// Error: key too long
}
