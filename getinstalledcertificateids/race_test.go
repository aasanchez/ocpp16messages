//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"errors"
	"fmt"
	"testing"

	gici "github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// firstIndex is the index of the first element of a list.
	firstIndex = 0
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

func TestRace_GetInstalledCertificateIdsConf(t *testing.T) {
	t.Parallel()

	fields := gici.ConfFields{
		Status: types.GetInstalledCertificateStatusEnumTypeAccepted,
		CertificateHashData: []types.CertificateHashDataType{
			testutil.CertificateHashData(),
		},
	}
	want := fields.CertificateHashData[firstIndex].SerialNumber().Value()

	conf, err := gici.NewConf(fields)
	if err != nil {
		t.Fatalf("getinstalledcertificateids.NewConf: %v", err)
	}

	testutil.RunConcurrent(t, func(worker, _ int) error {
		if worker == writerWorker {
			hashData := fields.CertificateHashData
			hashData[firstIndex] = types.CertificateHashDataType{}

			return nil
		}

		got := conf.CertificateHashData()[firstIndex].SerialNumber().Value()
		if got != want {
			return fmt.Errorf(
				"%w: SerialNumber() = %q, want %q", errChanged, got, want,
			)
		}

		return nil
	})
}
