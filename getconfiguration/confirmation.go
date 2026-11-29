package getconfiguration

import (
	"errors"
	"fmt"

	types "github.com/aasanchez/ocpp16types"
)

// ConfInput represents the raw input data for creating a GetConfiguration.conf
// message. The constructor Conf validates all fields automatically.
type ConfInput struct {
	// Optional: List of known configuration keys with their values. Build
	// each entry with types.NewKeyValue.
	ConfigurationKey []types.KeyValue
	// Optional: List of requested keys that are unknown to the Charge Point
	UnknownKey []string
}

// ConfMessage represents an OCPP 1.6 GetConfiguration.conf message.
type ConfMessage struct {
	ConfigurationKey []types.KeyValue
	UnknownKey       []types.CiString50Type
}

// Conf creates a GetConfiguration.conf message from the given input.
// It validates all fields and accumulates all errors, returning them together.
// Returns an error if:
//   - Any UnknownKey exceeds 50 characters or contains characters that are
//     not printable ASCII
func Conf(input ConfInput) (ConfMessage, error) {
	configKeys := copyConfigurationKeys(input.ConfigurationKey)

	unknownKeys, errs := confValidateUnknownKeys(input.UnknownKey)

	if len(errs) > errCountZero {
		return ConfMessage{}, errors.Join(errs...)
	}

	return ConfMessage{
		ConfigurationKey: configKeys,
		UnknownKey:       unknownKeys,
	}, nil
}

// copyConfigurationKeys returns a copy of the optional configuration keys
// list, so a later change to the input slice does not change the message.
func copyConfigurationKeys(keys []types.KeyValue) []types.KeyValue {
	if len(keys) == errCountZero {
		return nil
	}

	return append([]types.KeyValue(nil), keys...)
}

// confValidateUnknownKeys validates the optional unknown keys list.
func confValidateUnknownKeys(keys []string) ([]types.CiString50Type, []error) {
	if len(keys) == errCountZero {
		return nil, nil
	}

	var errs []error

	var validKeys []types.CiString50Type

	for i, keyStr := range keys {
		key, err := types.NewCiString50Type(keyStr)
		if err != nil {
			errs = append(errs, fmt.Errorf("unknownKey[%d]: %w", i, err))
		} else {
			validKeys = append(validKeys, key)
		}
	}

	return validKeys, errs
}
