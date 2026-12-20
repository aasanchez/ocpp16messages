//go:build !functional && !integration

package clearcache_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/clearcache"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a ClearCache.conf message with status Accepted.
func ExampleNewConf() {
	conf, err := clearcache.NewConf(clearcache.ConfFields{
		Status: types.ClearCacheStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", conf.Status())
	// Output:
	// status: Accepted
}

// ExampleNewConf_invalidStatus shows the error for a status that is not a
// value of ClearCacheStatus. Use [types.ParseClearCacheStatus] to turn text
// into a ClearCacheStatus.
func ExampleNewConf_invalidStatus() {
	_, err := clearcache.NewConf(clearcache.ConfFields{
		Status: "Unknown",
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.20
}
