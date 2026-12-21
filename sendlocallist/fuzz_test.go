//go:build !functional && !integration

package sendlocallist_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// seedZero and seedOne are seed values of the integer arguments.
	seedNegative = -1
	seedZero     = 0
	seedOne      = 1
	// noListVersion and emptyListVersion are the listVersion values that
	// SendLocalList.req cannot carry (errata v4.0 item 3.52).
	noListVersion    = -1
	emptyListVersion = 0
	// firstEntry and secondEntry index the two list entries of a target.
	firstEntry  = 0
	secondEntry = 1
)

// integerOrSkip returns the Integer for value, or skips the input when
// value is outside the range of the OCPP integer type.
func integerOrSkip(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Skip()
	}

	return integer
}

// FuzzSendLocalListReq fuzzes the listVersion rule of errata v4.0, item 3.52
// and the case-insensitive uniqueness of the idTags (section 6.41).
func FuzzSendLocalListReq(f *testing.F) {
	f.Add(seedOne, "TAG-A", "TAG-B")
	f.Add(seedZero, "TAG-A", "tag-a")
	f.Add(seedNegative, "", "")

	f.Fuzz(func(t *testing.T, listVersion int, first, second string) {
		entries, err := testutil.BuildAuthorizationDataList(
			[]testutil.AuthorizationDataInput{
				{IdTag: first, IdTagInfo: nil},
				{IdTag: second, IdTagInfo: nil},
			},
		)
		if err != nil {
			t.Skip()
		}

		_, err = sendlocallist.NewReq(sendlocallist.ReqFields{
			ListVersion:            integerOrSkip(t, listVersion),
			LocalAuthorizationList: entries,
			UpdateType:             types.UpdateTypeDifferential,
		})

		firstIdTag := entries[firstEntry].IdTag()
		unique := !firstIdTag.Equal(entries[secondEntry].IdTag())
		valid := listVersion != noListVersion &&
			listVersion != emptyListVersion && unique

		if (err == nil) != valid {
			t.Fatalf(
				"listVersion %d, idTags %q %q: error = %v",
				listVersion, first, second, err,
			)
		}
	})
}

// FuzzSendLocalListConf fuzzes status of SendLocalList.conf: the
// constructor accepts exactly the values of UpdateStatus.
func FuzzSendLocalListConf(f *testing.F) {
	f.Add(string(types.UpdateStatusAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := sendlocallist.NewConf(sendlocallist.ConfFields{
			Status: types.UpdateStatus(value),
		})

		valid := types.UpdateStatus(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}
