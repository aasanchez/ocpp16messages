//go:build !functional && !integration

package clearcache_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/clearcache"
)

func TestNewReq(t *testing.T) {
	t.Parallel()

	if got := clearcache.NewReq(); got != (clearcache.Req{}) {
		t.Errorf("NewReq() = %+v, want the zero value", got)
	}
}
