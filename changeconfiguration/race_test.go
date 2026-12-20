//go:build !functional && !integration

package changeconfiguration_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

// TestRace_ChangeConfigurationReq builds ChangeConfiguration.req from many
// goroutines at once.
func TestRace_ChangeConfigurationReq(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = changeconfiguration.NewReq(changeconfiguration.ReqFields{
			Key:   testutil.CiString50(testKey),
			Value: testutil.CiString500(testValue),
		})

		return nil
	})
}
