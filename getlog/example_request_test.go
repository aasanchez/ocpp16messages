//go:build !functional && !integration

package getlog_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/getlog"
	types "github.com/evcorehq/ocpp16types"
)

const (
	// exampleRequestId is the requestId of the examples.
	exampleRequestId = 42
)

// ExampleNewReq builds a GetLog.req message (Security Whitepaper section 5.9)
// with its required fields.
func ExampleNewReq() {
	requestId, err := types.NewInteger(exampleRequestId)
	if err != nil {
		fmt.Println(err)

		return
	}

	logParameters, err := types.NewLogParametersType(
		types.LogParametersTypeFields{
			RemoteLocation:  "ftp://example.com/logs",
			OldestTimestamp: nil,
			LatestTimestamp: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	msg, err := getlog.NewReq(getlog.ReqFields{
		LogType:       types.LogEnumTypeDiagnosticsLog,
		RequestId:     requestId,
		Retries:       nil,
		RetryInterval: nil,
		Log:           logParameters,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("logType:", msg.LogType())
	fmt.Println("requestId:", msg.RequestId())
	fmt.Println("log:", msg.Log())
	// Output:
	// logType: DiagnosticsLog
	// requestId: 42
	// log: LogParametersType{remoteLocation: ftp://example.com/logs}
}
