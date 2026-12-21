//go:build !functional && !integration

package benchmark

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

const (
	benchmarkTimestamp = "2025-01-02T15:00:00Z"

	scaleOne         = 1
	scaleTwentyFive  = 25
	scaleOneHundred  = 100
	scaleTwoHundred  = 250
	scaleFiveHundred = 500
	scaleOneThousand = 1000

	maxUint16 = 65535

	// minInteger is the lowest value the primitive validator accepts.
	minInteger = 0
	// asciiFirstPrintable and asciiLastPrintable bound the printable ASCII
	// characters of a CiString (section 2.2).
	asciiFirstPrintable = 32
	asciiLastPrintable  = 126
	// utcOffset is the zone offset of a UTC timestamp, in seconds.
	utcOffset = 0
	// listVersionReserved is a listVersion that SendLocalList.req cannot
	// carry (errata v4.0 item 3.52).
	listVersionReserved = 0
	// configurationKeyVariants is how many distinct keys
	// makeConfigurationKeys builds.
	configurationKeyVariants = 10
)

var (
	errPrimitiveEmpty        = errors.New("parentIdTag cannot be empty")
	errPrimitiveTooLong      = errors.New("parentIdTag exceeds max length")
	errPrimitiveBadASCII     = errors.New("parentIdTag contains invalid ASCII")
	errPrimitiveInvalidRange = errors.New("value out of uint16 range")
	errPrimitiveDuplicate    = errors.New("idTag is not unique")
)

type primitiveStartTransactionReq struct {
	ConnectorId   int
	IdTag         string
	MeterStart    int
	Timestamp     string
	ReservationId *int
}

type primitiveAuthorizationDataInput struct {
	IdTag string
}

type primitiveSendLocalListReq struct {
	ListVersion            int
	LocalAuthorizationList []primitiveAuthorizationDataInput
	UpdateType             string
}

type primitiveGetConfigurationReq struct {
	Key []string
}

func makePrimitiveAuthorizationInputs(
	size int,
) []primitiveAuthorizationDataInput {
	entries := make([]primitiveAuthorizationDataInput, size)

	for index := range size {
		entries[index] = primitiveAuthorizationDataInput{
			IdTag: "TAG-" + strconv.Itoa(index),
		}
	}

	return entries
}

func makeConfigurationKeys(size int) []string {
	keys := make([]string, size)

	for index := range size {
		keys[index] = "HeartbeatInterval" +
			strconv.Itoa(index%configurationKeyVariants)
	}

	return keys
}

func validatePrimitiveIntegerRange(value int) error {
	if value < minInteger || value > maxUint16 {
		return errPrimitiveInvalidRange
	}

	return nil
}

func validatePrimitiveCiString20(value string) error {
	if value == "" {
		return errPrimitiveEmpty
	}

	if len(value) > testutil.CiString20Max {
		return errPrimitiveTooLong
	}

	for index := range len(value) {
		char := value[index]
		if char < asciiFirstPrintable || char > asciiLastPrintable {
			return errPrimitiveBadASCII
		}
	}

	return nil
}

func validatePrimitiveCiString50(value string) error {
	if value == "" {
		return errPrimitiveEmpty
	}

	if len(value) > testutil.CiString50Max {
		return errPrimitiveTooLong
	}

	for index := range len(value) {
		char := value[index]
		if char < asciiFirstPrintable || char > asciiLastPrintable {
			return errPrimitiveBadASCII
		}
	}

	return nil
}

func validatePrimitiveTimestampUTC(value string) error {
	if value == "" {
		return errPrimitiveEmpty
	}

	timestamp, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return fmt.Errorf("%w: %w", types.ErrInvalidValue, err)
	}

	_, offset := timestamp.Zone()
	if offset != utcOffset {
		return fmt.Errorf(
			"%w: expected UTC offset, got %s",
			types.ErrInvalidValue,
			timestamp.Format("Z07:00"),
		)
	}

	return nil
}

func validatePrimitiveStartTransactionReq(
	input primitiveStartTransactionReq,
) error {
	err := validatePrimitiveIntegerRange(input.ConnectorId)
	if err != nil {
		return fmt.Errorf("connectorId: %w", err)
	}

	err = validatePrimitiveCiString20(input.IdTag)
	if err != nil {
		return fmt.Errorf("idTag: %w", err)
	}

	err = validatePrimitiveIntegerRange(input.MeterStart)
	if err != nil {
		return fmt.Errorf("meterStart: %w", err)
	}

	err = validatePrimitiveTimestampUTC(input.Timestamp)
	if err != nil {
		return fmt.Errorf("timestamp: %w", err)
	}

	if input.ReservationId == nil {
		return nil
	}

	err = validatePrimitiveIntegerRange(*input.ReservationId)
	if err != nil {
		return fmt.Errorf("reservationId: %w", err)
	}

	return nil
}

func validatePrimitiveSendLocalListReq(input primitiveSendLocalListReq) error {
	err := validatePrimitiveIntegerRange(input.ListVersion)
	if err != nil {
		return fmt.Errorf("listVersion: %w", err)
	}

	if input.UpdateType != types.UpdateTypeFull.String() &&
		input.UpdateType != types.UpdateTypeDifferential.String() {
		return fmt.Errorf("updateType: %w", types.ErrInvalidValue)
	}

	if input.ListVersion == listVersionReserved {
		return fmt.Errorf("listVersion: %w", types.ErrInvalidValue)
	}

	return validatePrimitiveIdTags(input.LocalAuthorizationList)
}

// validatePrimitiveIdTags checks each idTag and that no two idTags are the
// same without case.
func validatePrimitiveIdTags(list []primitiveAuthorizationDataInput) error {
	seen := make(map[string]struct{}, len(list))

	for index, entry := range list {
		err := validatePrimitiveCiString20(entry.IdTag)
		if err != nil {
			return fmt.Errorf("localAuthorizationList[%d]: %w", index, err)
		}

		key := strings.ToLower(entry.IdTag)
		if _, ok := seen[key]; ok {
			return fmt.Errorf(
				"localAuthorizationList[%d]: %w", index, errPrimitiveDuplicate,
			)
		}

		seen[key] = struct{}{}
	}

	return nil
}

func validatePrimitiveGetConfigurationReq(
	input primitiveGetConfigurationReq,
) error {
	for index, key := range input.Key {
		err := validatePrimitiveCiString50(key)
		if err != nil {
			return fmt.Errorf("key[%d]: %w", index, err)
		}
	}

	return nil
}

// keep returns value. It is not inlined, so a benchmark that calls it inside
// b.Loop copies value on every iteration, as storing a message does, and the
// copy is not removed by the compiler.
//
//nolint:ireturn // T is the concrete type of the benchmark input.
//go:noinline
func keep[T any](value T) T {
	return value
}
