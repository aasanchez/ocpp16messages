//go:build !functional && !integration

package sendlocallist_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// firstIndex is the index of the first element of a list.
	firstIndex = 0
	// sampleIdTag is the idTag that the tests build.
	sampleIdTag = "TAG-1"
	// acceptedStatus is the Accepted value of the status enumerations.
	acceptedStatus = "Accepted"
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

func TestRace_SendLocalListReq(t *testing.T) {
	t.Parallel()

	info := &testutil.IdTagInfoInput{
		Status:      acceptedStatus,
		ExpiryDate:  nil,
		ParentIdTag: nil,
	}
	fields := sendlocallist.ReqFields{
		ListVersion: testutil.Integer(sampleId),
		LocalAuthorizationList: testutil.AuthorizationDataList(
			[]testutil.AuthorizationDataInput{
				{IdTag: sampleIdTag, IdTagInfo: info},
			},
		),
		UpdateType: types.UpdateTypeFull,
	}

	req, err := sendlocallist.NewReq(fields)
	if err != nil {
		t.Fatalf("sendlocallist.NewReq: %v", err)
	}

	testutil.RunConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			list := fields.LocalAuthorizationList
			list[firstIndex] = types.AuthorizationData{}

			return nil
		}

		got := req.LocalAuthorizationList()[firstIndex].IdTag().String()
		if got != sampleIdTag {
			return fmt.Errorf("%w: IdTag() = %q, want TAG-1", errChanged, got)
		}

		return nil
	})
}

// TestRace_SendLocalListConf builds SendLocalList.conf from many goroutines at
// once.
func TestRace_SendLocalListConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := sendlocallist.NewConf(sendlocallist.ConfFields{
			Status: types.UpdateStatusAccepted,
		})
		if err != nil {
			return fmt.Errorf("sendlocallist.NewConf: %w", err)
		}

		return nil
	})
}
