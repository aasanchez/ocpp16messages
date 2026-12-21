//go:build !functional && !integration

package clearcache_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/clearcache"
)

// ExampleNewReq builds a ClearCache.req message. It has no fields.
func ExampleNewReq() {
	req := clearcache.NewReq()

	fmt.Printf("%+v\n", req)
	// Output:
	// {}
}
