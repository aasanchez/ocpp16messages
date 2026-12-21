//go:build !functional && !integration

package deletecertificate_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

// TestRace_DeleteCertificateReq builds DeleteCertificate.req from many
// goroutines at once.
func TestRace_DeleteCertificateReq(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := deletecertificate.NewReq(deletecertificate.ReqFields{
			CertificateHashData: testutil.CertificateHashData(),
		})
		if err != nil {
			return fmt.Errorf("deletecertificate.NewReq: %w", err)
		}

		return nil
	})
}
