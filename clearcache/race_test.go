//go:build !functional && !integration

package clearcache_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

// TestRace_ClearCacheReq builds ClearCache.req from many goroutines at once.
func TestRace_ClearCacheReq(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_ = clearcache.NewReq()

		return nil
	})
}
