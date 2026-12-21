//go:build !functional && !integration

package signcertificate_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/signcertificate"
	types "github.com/evcorehq/ocpp16types"
)

// TestRace_SignCertificateConf builds SignCertificate.conf from many goroutines
// at once.
func TestRace_SignCertificateConf(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := signcertificate.NewConf(signcertificate.ConfFields{
			Status: types.GenericStatusEnumTypeAccepted,
		})
		if err != nil {
			return fmt.Errorf("signcertificate.NewConf: %w", err)
		}

		return nil
	})
}
