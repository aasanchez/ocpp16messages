//go:build !functional && !integration

package installcertificate_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// raceCertificate is the certificate that the test builds.
const raceCertificate = "-----BEGIN CERTIFICATE-----"

// TestRace_InstallCertificateReq builds InstallCertificate.req from many
// goroutines at once.
func TestRace_InstallCertificateReq(t *testing.T) {
	t.Parallel()

	rootCertificate := types.CertificateUseEnumTypeCentralSystemRootCertificate

	testutil.RunConcurrent(t, func(_, _ int) error {
		_, err := installcertificate.NewReq(installcertificate.ReqFields{
			CertificateType: rootCertificate,
			Certificate:     raceCertificate,
		})
		if err != nil {
			return fmt.Errorf("installcertificate.NewReq: %w", err)
		}

		return nil
	})
}
