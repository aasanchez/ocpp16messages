//go:build !functional && !integration

package sendlocallist_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/sendlocallist"
	types "github.com/evcorehq/ocpp16types"
)

const (
	exampleListVersion        = 2
	exampleInvalidListVersion = 0
	exampleFirstItem          = 0
)

// exampleEntry builds an AuthorizationData that accepts idTag.
func exampleEntry(idTag string) (types.AuthorizationData, error) {
	value, err := types.NewCiString20Type(idTag)
	if err != nil {
		return types.AuthorizationData{}, err
	}

	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		Status:      types.AuthorizationStatusAccepted,
		ExpiryDate:  nil,
		ParentIdTag: nil,
	})
	if err != nil {
		return types.AuthorizationData{}, err
	}

	return types.NewAuthorizationData(types.AuthorizationDataFields{
		IdTag:     types.NewIdToken(value),
		IdTagInfo: &info,
	})
}

// ExampleNewReq builds a SendLocalList.req message with a full list of one
// idTag. In a full update every entry needs an idTagInfo (section 7.1).
func ExampleNewReq() {
	listVersion, err := types.NewInteger(exampleListVersion)
	if err != nil {
		fmt.Println(err)

		return
	}

	entry, err := exampleEntry("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	req, err := sendlocallist.NewReq(sendlocallist.ReqFields{
		ListVersion:            listVersion,
		LocalAuthorizationList: []types.AuthorizationData{entry},
		UpdateType:             types.UpdateTypeFull,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("listVersion:", req.ListVersion())
	fmt.Println("updateType:", req.UpdateType())
	authorizationData := req.LocalAuthorizationList()[exampleFirstItem]
	fmt.Println("idTag:", authorizationData.IdTag())
	// Output:
	// listVersion: 2
	// updateType: Full
	// idTag: RFID-ABC123
}

// ExampleNewReq_errors shows the rules of SendLocalList.req: listVersion
// SHALL NOT be -1 or 0 (errata v4.0, item 3.52), the idTags MUST be unique
// (section 6.41), and in a full update every entry needs an idTagInfo
// (section 7.1).
func ExampleNewReq_errors() {
	listVersion, err := types.NewInteger(exampleInvalidListVersion)
	if err != nil {
		fmt.Println(err)

		return
	}

	entry, err := exampleEntry("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	withoutInfo, err := types.NewAuthorizationData(
		types.AuthorizationDataFields{IdTag: entry.IdTag(), IdTagInfo: nil},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = sendlocallist.NewReq(sendlocallist.ReqFields{
		ListVersion:            listVersion,
		LocalAuthorizationList: []types.AuthorizationData{entry, withoutInfo},
		UpdateType:             types.UpdateTypeFull,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field)
	}
	// Output:
	// listVersion
	// localAuthorizationList[1].idTag
	// localAuthorizationList[1].idTagInfo
}
