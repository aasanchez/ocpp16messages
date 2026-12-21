//go:build !functional && !integration

package bootnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	fuzzTimestamp = "2025-01-02T15:00:00Z"
)

func FuzzBootNotificationConf(f *testing.F) {
	f.Add("Accepted")
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, status string) {
		conf, err := bootnotification.NewConf(bootnotification.ConfFields{
			CurrentTime: testutil.DateTime(fuzzTimestamp),
			Interval:    types.Integer{},
			Status:      types.RegistrationStatus(status),
		})

		valid := types.RegistrationStatus(status).IsValid()
		testutil.WantEnumErr(t, err, status, valid)

		if valid && string(conf.Status()) != status {
			t.Fatalf("Status() = %q, want %q", conf.Status(), status)
		}
	})
}
