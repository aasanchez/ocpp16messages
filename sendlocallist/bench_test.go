//go:build !functional && !integration

package sendlocallist_test

import (
	"strconv"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	types "github.com/evcorehq/ocpp16types"
)

// Sample wire values that the benchmarks share.
const (
	// sampleId is a connectorId, id, listVersion, reservationId,
	// transactionId or chargingProfileId.
	sampleId = 1
)

const manyEntries = 100

func BenchmarkSendLocalListReq_ManyEntries(b *testing.B) {
	b.ReportAllocs()

	entries := make([]testutil.AuthorizationDataInput, manyEntries)
	for index := range entries {
		entries[index] = testutil.AuthorizationDataInput{
			IdTag: "TAG-" + strconv.Itoa(index),
			IdTagInfo: &testutil.IdTagInfoInput{
				Status:      "Accepted",
				ExpiryDate:  nil,
				ParentIdTag: nil,
			},
		}
	}

	fields := sendlocallist.ReqFields{
		ListVersion:            testutil.Integer(sampleId),
		LocalAuthorizationList: testutil.AuthorizationDataList(entries),
		UpdateType:             types.UpdateTypeFull,
	}

	for b.Loop() {
		_, err := sendlocallist.NewReq(fields)
		if err != nil {
			b.Fatal(err)
		}
	}
}
