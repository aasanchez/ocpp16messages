package remotestoptransaction

import (
	"fmt"

	types "github.com/aasanchez/ocpp16types"
)

// ReqInput represents the raw input data for creating a
// RemoteStopTransaction.req message.
// The constructor Req validates all fields automatically.
type ReqInput struct {
	// Required: The identifier of the transaction to stop.
	TransactionId int
}

// ReqMessage represents an OCPP 1.6 RemoteStopTransaction.req message.
type ReqMessage struct {
	TransactionId types.Integer
}

// Req creates a RemoteStopTransaction.req message from the given input.
// It validates all fields and returns an error if:
//   - TransactionId is outside the signed 32-bit range
func Req(input ReqInput) (ReqMessage, error) {
	transactionId, err := types.NewInteger(input.TransactionId)
	if err != nil {
		return ReqMessage{}, fmt.Errorf("transactionId: %w", err)
	}

	return ReqMessage{
		TransactionId: transactionId,
	}, nil
}
