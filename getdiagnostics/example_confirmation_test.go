//go:build !functional && !integration

package getdiagnostics_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewConf builds a GetDiagnostics.conf message with the name of the
// file that the Charge Point will upload.
func ExampleNewConf() {
	fileName, err := types.NewCiString255Type("diagnostics.zip")
	if err != nil {
		fmt.Println(err)

		return
	}

	conf := getdiagnostics.NewConf(getdiagnostics.ConfFields{
		FileName: &fileName,
	})

	fmt.Println("fileName:", *conf.FileName())
	// Output:
	// fileName: diagnostics.zip
}

// ExampleNewConf_noFileName builds a GetDiagnostics.conf message without
// fileName. Section 6.26: "This field is not present when no diagnostic
// information is available."
func ExampleNewConf_noFileName() {
	conf := getdiagnostics.NewConf(getdiagnostics.ConfFields{FileName: nil})

	fmt.Println("fileName:", conf.FileName())
	// Output:
	// fileName: <nil>
}
