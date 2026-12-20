//go:build !functional && !integration

package getdiagnostics_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

const (
	testFileName    = "diagnostics.zip"
	testChangedName = "other.zip"
)

func TestNewConf(t *testing.T) {
	t.Parallel()

	fileName := testutil.CiString255(testFileName)
	fields := getdiagnostics.ConfFields{FileName: &fileName}

	conf := getdiagnostics.NewConf(fields)

	*fields.FileName = testutil.CiString255(testChangedName)

	if got := conf.FileName().String(); got != testFileName {
		t.Errorf(testutil.ErrorMismatch, testFileName, got)
	}
}

// Section 6.26: "This field is not present when no diagnostic information is
// available."
func TestNewConf_NoFileName(t *testing.T) {
	t.Parallel()

	conf := getdiagnostics.NewConf(getdiagnostics.ConfFields{FileName: nil})

	if conf.FileName() != nil {
		t.Errorf("FileName() = %v, want nil", conf.FileName())
	}
}
