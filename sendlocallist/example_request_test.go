package sendlocallist_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16messages/v2/sendlocallist"
	types "github.com/aasanchez/ocpp16types"
)

const (
	fmtListVersion = "ListVersion: %d\n"
	fmtUpdateType  = "UpdateType: %s\n"
)

// ExampleReq demonstrates creating a valid SendLocalList.req message
// with a full list replacement.
func ExampleReq() {
	req, err := sendlocallist.Req(sendlocallist.ReqInput{
		ListVersion: 1,
		LocalAuthorizationList: []types.AuthorizationDataInput{
			{
				IDTag: "RFID12345",
				IDTagInfo: &types.IDTagInfoInput{
					Status:      "Accepted",
					ExpiryDate:  nil,
					ParentIDTag: nil,
				},
			},
		},
		UpdateType: "Full",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf(fmtListVersion, req.ListVersion.Value())
	fmt.Printf(fmtUpdateType, req.UpdateType.String())
	fmt.Printf("Entries: %d\n", len(req.LocalAuthorizationList))
	// Output:
	// ListVersion: 1
	// UpdateType: Full
	// Entries: 1
}

// ExampleReq_differential demonstrates creating a SendLocalList.req message
// with a differential update.
func ExampleReq_differential() {
	req, err := sendlocallist.Req(sendlocallist.ReqInput{
		ListVersion: 2,
		LocalAuthorizationList: []types.AuthorizationDataInput{
			{
				IDTag:     "RFID99999",
				IDTagInfo: nil,
			},
		},
		UpdateType: "Differential",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf(fmtListVersion, req.ListVersion.Value())
	fmt.Printf(fmtUpdateType, req.UpdateType.String())
	// Output:
	// ListVersion: 2
	// UpdateType: Differential
}

// ExampleReq_clearList demonstrates clearing the local authorization list
// by sending an empty list with Full update type.
func ExampleReq_clearList() {
	req, err := sendlocallist.Req(sendlocallist.ReqInput{
		ListVersion:            3,
		LocalAuthorizationList: nil,
		UpdateType:             "Full",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf(fmtListVersion, req.ListVersion.Value())
	fmt.Printf(fmtUpdateType, req.UpdateType.String())
	fmt.Printf("Entries: %d\n", len(req.LocalAuthorizationList))
	// Output:
	// ListVersion: 3
	// UpdateType: Full
	// Entries: 0
}

// ExampleReq_invalidUpdateType demonstrates the error returned when
// an invalid update type is provided.
func ExampleReq_invalidUpdateType() {
	_, err := sendlocallist.Req(sendlocallist.ReqInput{
		ListVersion:            1,
		LocalAuthorizationList: nil,
		UpdateType:             "Invalid",
	})
	if err != nil {
		fmt.Println("Error: invalid update type")
	}
	// Output:
	// Error: invalid update type
}
