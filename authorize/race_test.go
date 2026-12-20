//go:build !functional && !integration

package authorize_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// raceIdTag is the idTag that the test builds.
	raceIdTag = "TAG-1"
)

// TestRace_Authorize builds Authorize.req and Authorize.conf from many
// goroutines at once.
func TestRace_Authorize(t *testing.T) {
	t.Parallel()

	info := testutil.IdTagInfo(testutil.IdTagInfoInput{
		Status:      string(types.AuthorizationStatusAccepted),
		ExpiryDate:  nil,
		ParentIdTag: nil,
	})

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = authorize.NewReq(authorize.ReqFields{
			IdTag: testutil.IdToken(raceIdTag),
		})

		_, err := authorize.NewConf(authorize.ConfFields{IdTagInfo: info})
		if err != nil {
			return fmt.Errorf("authorize.NewConf: %w", err)
		}

		return nil
	})
}
