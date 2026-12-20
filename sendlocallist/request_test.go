//go:build !functional && !integration

package sendlocallist_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testListVersion = 7
	noList          = -1
	emptyList       = 0
	tagOne          = "TAG-ONE"
	tagTwo          = "TAG-TWO"
	accepted        = "Accepted"
	first           = 0
)

// withInfo returns an entry for idTag with an idTagInfo of status Accepted.
func withInfo(idTag string) testutil.AuthorizationDataInput {
	return testutil.AuthorizationDataInput{
		IdTag: idTag,
		IdTagInfo: &testutil.IdTagInfoInput{
			Status:      accepted,
			ExpiryDate:  nil,
			ParentIdTag: nil,
		},
	}
}

// withoutInfo returns an entry for idTag with no idTagInfo.
func withoutInfo(idTag string) testutil.AuthorizationDataInput {
	return testutil.AuthorizationDataInput{IdTag: idTag, IdTagInfo: nil}
}

func list(
	entries ...testutil.AuthorizationDataInput,
) []types.AuthorizationData {
	return testutil.AuthorizationDataList(entries)
}

// A change to the list the caller passed in, or to the list the accessor
// returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	authorizationList := list(withInfo(tagOne), withInfo(tagTwo))

	req, err := sendlocallist.NewReq(sendlocallist.ReqFields{
		ListVersion:            testutil.Integer(testListVersion),
		LocalAuthorizationList: authorizationList,
		UpdateType:             types.UpdateTypeFull,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	changed := list(withoutInfo(tagTwo))[first]
	authorizationList[first] = changed
	req.LocalAuthorizationList()[first] = changed

	got := req.LocalAuthorizationList()[first].IdTag().String()
	if got != tagOne {
		t.Errorf(testutil.ErrorMismatch, tagOne, got)
	}

	if got := req.ListVersion().Value(); got != testListVersion {
		t.Errorf(testutil.ErrorMismatchValue, testListVersion, got)
	}

	if req.UpdateType() != types.UpdateTypeFull {
		t.Errorf(testutil.ErrorMismatch, types.UpdateTypeFull, req.UpdateType())
	}
}

// Section 6.41: "If no (empty) localAuthorizationList is given and the
// updateType is Full, all identifications are removed from the list."
func TestNewReq_FullWithoutList(t *testing.T) {
	t.Parallel()

	req, err := sendlocallist.NewReq(sendlocallist.ReqFields{
		ListVersion:            testutil.Integer(testListVersion),
		LocalAuthorizationList: nil,
		UpdateType:             types.UpdateTypeFull,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if req.LocalAuthorizationList() != nil {
		t.Errorf(
			"LocalAuthorizationList() = %v, want nil",
			req.LocalAuthorizationList(),
		)
	}
}

// In a Differential update, an entry without idTagInfo deletes the idTag
// from the list (section 7.1), so it is valid.
func TestNewReq_DifferentialWithoutIdTagInfo(t *testing.T) {
	t.Parallel()

	_, err := sendlocallist.NewReq(sendlocallist.ReqFields{
		ListVersion:            testutil.Integer(testListVersion),
		LocalAuthorizationList: list(withoutInfo(tagOne)),
		UpdateType:             types.UpdateTypeDifferential,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}
}

// Errata v4.0, item 3.52: listVersion "SHALL NOT be -1 or 0".
func TestNewReq_ListVersion(t *testing.T) {
	t.Parallel()

	for _, version := range []int{noList, emptyList} {
		_, err := sendlocallist.NewReq(sendlocallist.ReqFields{
			ListVersion:            testutil.Integer(version),
			LocalAuthorizationList: nil,
			UpdateType:             types.UpdateTypeDifferential,
		})

		testutil.AssertFields(t, err, types.ErrInvalidValue, "listVersion")
	}
}

// Section 6.41: "All idTags in the localAuthorizationList MUST be unique".
// IdToken is case insensitive (section 7.28), so "tag-one" repeats
// "TAG-ONE".
func TestNewReq_DuplicateIdTag(t *testing.T) {
	t.Parallel()

	_, err := sendlocallist.NewReq(sendlocallist.ReqFields{
		ListVersion: testutil.Integer(testListVersion),
		LocalAuthorizationList: list(
			withInfo(tagOne), withInfo(tagTwo), withInfo("tag-one"),
		),
		UpdateType: types.UpdateTypeFull,
	})

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "localAuthorizationList[2].idTag",
	)
}

// Section 7.1: idTagInfo is "Required when UpdateType is Full".
func TestNewReq_FullWithoutIdTagInfo(t *testing.T) {
	t.Parallel()

	_, err := sendlocallist.NewReq(sendlocallist.ReqFields{
		ListVersion: testutil.Integer(testListVersion),
		LocalAuthorizationList: list(
			withInfo(tagOne), withoutInfo(tagTwo),
		),
		UpdateType: types.UpdateTypeFull,
	})

	testutil.AssertFields(
		t, err, types.ErrEmptyValue, "localAuthorizationList[1].idTagInfo",
	)
}

func TestNewReq_UpdateType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		updateType types.UpdateType
		want       error
	}{
		{updateType: "", want: types.ErrEmptyValue},
		{updateType: "Partial", want: types.ErrInvalidValue},
	}

	for _, test := range tests {
		_, err := sendlocallist.NewReq(sendlocallist.ReqFields{
			ListVersion:            testutil.Integer(testListVersion),
			LocalAuthorizationList: nil,
			UpdateType:             test.updateType,
		})

		testutil.AssertFields(t, err, test.want, "updateType")
	}
}

// An idTag has at most 20 characters (section 7.15). Two idTags of that
// length are the same idTag only when all 20 characters match without case.
func TestNewReq_DuplicateIdTagMaxLength(t *testing.T) {
	t.Parallel()

	const (
		longTag      = "ABCDEFGHIJKLMNOPQRST"
		longTagLower = "abcdefghijklmnopqrst"
		longTagOther = "ABCDEFGHIJKLMNOPQRSU"
	)

	_, err := sendlocallist.NewReq(sendlocallist.ReqFields{
		ListVersion: testutil.Integer(testListVersion),
		LocalAuthorizationList: list(
			withInfo(longTag), withInfo(longTagOther), withInfo(longTagLower),
		),
		UpdateType: types.UpdateTypeFull,
	})

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "localAuthorizationList[2].idTag",
	)
}
