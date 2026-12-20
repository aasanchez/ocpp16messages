//go:build !functional && !integration

package reset_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/reset"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a Reset.req message with type Hard.
func ExampleNewReq() {
	req, err := reset.NewReq(reset.ReqFields{
		Type: types.ResetTypeHard,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("type:", req.Type())
	// Output:
	// type: Hard
}

// ExampleNewReq_invalidType shows the error for a type that is not a value of
// ResetType. Use [types.ParseResetType] to turn text into a ResetType.
func ExampleNewReq_invalidType() {
	_, err := reset.NewReq(reset.ReqFields{
		Type: unknown,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// type 7.42
}
