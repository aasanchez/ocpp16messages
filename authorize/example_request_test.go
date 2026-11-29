package authorize_test

import (
	"errors"
	"fmt"

	"github.com/aasanchez/ocpp16messages/authorize"
	types "github.com/aasanchez/ocpp16types"
)

// ExampleReq demonstrates creating a valid Authorize.req message
// with a properly formatted ID tag using the ReqInput struct.
func ExampleReq() {
	req, err := authorize.Req(authorize.ReqInput{IdTag: "RFID-TAG-12345"})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("IdTag:", req.IdTag.String())
	// Output:
	// IdTag: RFID-TAG-12345
}

// ExampleReq_idTagTooLong demonstrates the error returned when
// the ID tag exceeds the maximum length of 20 characters.
func ExampleReq_idTagTooLong() {
	_, err := authorize.Req(authorize.ReqInput{
		IdTag: "RFID-ABC123456789012345",
	}) // 23 chars
	fmt.Println(errors.Is(err, types.ErrInvalidValue))
	// Output:
	// true
}

// ExampleReq_invalidCharacters demonstrates the error returned when
// the ID tag contains non-printable ASCII characters.
func ExampleReq_invalidCharacters() {
	// Contains null byte
	_, err := authorize.Req(authorize.ReqInput{IdTag: "RFID\x00TAG"})
	if err != nil {
		fmt.Println("idTag has non-printable ASCII characters")
	}
	// Output:
	// idTag has non-printable ASCII characters
}

// ExampleReq_shortIdTag demonstrates that short ID tags
// (within the 20 character limit) are valid.
func ExampleReq_shortIdTag() {
	req, err := authorize.Req(authorize.ReqInput{IdTag: "TAG1"})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("IdTag:", req.IdTag.String())
	// Output:
	// IdTag: TAG1
}
