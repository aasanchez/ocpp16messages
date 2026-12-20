//go:build !functional && !integration

package certificatesigned_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
)

// raceCertificateChain is the certificateChain that the test builds.
const raceCertificateChain = "-----BEGIN CERTIFICATE-----"

// TestRace_CertificateSignedReq builds CertificateSigned.req from many
// goroutines at once.
func TestRace_CertificateSignedReq(t *testing.T) {
	t.Parallel()

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := certificatesigned.NewReq(certificatesigned.ReqFields{
			CertificateChain: raceCertificateChain,
		})
		if err != nil {
			return fmt.Errorf("certificatesigned.NewReq: %w", err)
		}

		return nil
	})
}
