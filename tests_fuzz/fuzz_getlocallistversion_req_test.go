//go:build fuzz

package fuzz

import (
	"testing"

	"github.com/aasanchez/ocpp16messages/v2/getlocallistversion"
)

func FuzzGetLocalListVersionReq(f *testing.F) {
	f.Add(uint8(0))

	f.Fuzz(func(t *testing.T, _ uint8) {
		_, err := getlocallistversion.Req(getlocallistversion.ReqInput{})
		if err != nil {
			t.Fatalf("error = %v, want nil", err)
		}
	})
}
