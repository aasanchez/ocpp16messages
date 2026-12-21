//go:build !functional && !integration

package getlocallistversion_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getlocallistversion"
)

func TestNewReq(t *testing.T) {
	t.Parallel()

	if got := getlocallistversion.NewReq(); got != (getlocallistversion.Req{}) {
		t.Errorf("NewReq() = %+v, want the zero value", got)
	}
}
