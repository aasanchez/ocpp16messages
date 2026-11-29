package getconfiguration_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/getconfiguration"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
)

const (
	testValidConfigKey      = "HeartbeatInterval"
	testValidConfigValue    = "300"
	testUnknownKey          = "NonExistentKey"
	testUnknownKeyTwo       = "AnotherUnknown"
	errFieldConfigKey       = "configurationKey"
	errFieldUnknownKey      = "unknownKey"
	valueMaxLength          = 500
	valueMaxLengthPlusOne   = 501
	expectedCountZero       = 0
	expectedCountOne        = 1
	expectedCountTwo        = 2
	errConfigKeyLenFormat   = "Conf() ConfigurationKey length = %d, want %d"
	errUnknownKeyLenFormat  = "Conf() UnknownKey length = %d, want %d"
	errIndexedUnknownKey    = "unknownKey[1]"
	errInvalidCharsConfig   = "Conf() err = nil, want error for invalid chars"
	errInvalidCharsUnknown  = "Conf() err = nil, want error for invalid chars"
	errMultipleInvalidField = "Conf() err = nil, want multiple invalid fields"
)

func TestConf_Valid_Empty(t *testing.T) {
	t.Parallel()

	conf, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: nil,
		UnknownKey:       nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if len(conf.ConfigurationKey) != expectedCountZero {
		t.Errorf(
			errConfigKeyLenFormat,
			len(conf.ConfigurationKey),
			expectedCountZero,
		)
	}

	if len(conf.UnknownKey) != expectedCountZero {
		t.Errorf(
			errUnknownKeyLenFormat,
			len(conf.UnknownKey),
			expectedCountZero,
		)
	}
}

func TestConf_Valid_SingleConfigKey(t *testing.T) {
	t.Parallel()

	value := testValidConfigValue

	conf, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: testutil.KeyValues([]testutil.KeyValueInput{
			{
				Key:      testValidConfigKey,
				Readonly: false,
				Value:    &value,
			},
		}),
		UnknownKey: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if len(conf.ConfigurationKey) != expectedCountOne {
		t.Errorf(
			errConfigKeyLenFormat,
			len(conf.ConfigurationKey),
			expectedCountOne,
		)

		return
	}

	if conf.ConfigurationKey[0].Key().Value() != testValidConfigKey {
		t.Errorf(
			testutil.ErrorMismatch,
			testValidConfigKey,
			conf.ConfigurationKey[0].Key().Value(),
		)
	}

	if conf.ConfigurationKey[0].Value().Value() != testValidConfigValue {
		t.Errorf(
			testutil.ErrorMismatch,
			testValidConfigValue,
			conf.ConfigurationKey[0].Value().Value(),
		)
	}
}

func TestConf_Valid_ReadonlyKey(t *testing.T) {
	t.Parallel()

	value := "Core"

	conf, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: testutil.KeyValues([]testutil.KeyValueInput{
			{
				Key:      "SupportedFeatureProfiles",
				Readonly: true,
				Value:    &value,
			},
		}),
		UnknownKey: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if !conf.ConfigurationKey[0].Readonly() {
		t.Error("Conf() ConfigurationKey[0].Readonly() = false, want true")
	}
}

func TestConf_Valid_KeyWithNoValue(t *testing.T) {
	t.Parallel()

	conf, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: testutil.KeyValues([]testutil.KeyValueInput{
			{
				Key:      "AuthorizationKey",
				Readonly: false,
				Value:    nil,
			},
		}),
		UnknownKey: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if conf.ConfigurationKey[0].Value() != nil {
		t.Error("Conf() ConfigurationKey[0].Value() != nil, want nil")
	}
}

func TestConf_Valid_SingleUnknownKey(t *testing.T) {
	t.Parallel()

	conf, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: nil,
		UnknownKey:       []string{testUnknownKey},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if len(conf.UnknownKey) != expectedCountOne {
		t.Errorf(errUnknownKeyLenFormat, len(conf.UnknownKey), expectedCountOne)

		return
	}

	if conf.UnknownKey[0].Value() != testUnknownKey {
		t.Errorf(
			testutil.ErrorMismatch, testUnknownKey, conf.UnknownKey[0].Value(),
		)
	}
}

func TestConf_Valid_MultipleUnknownKeys(t *testing.T) {
	t.Parallel()

	conf, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: nil,
		UnknownKey:       []string{testUnknownKey, testUnknownKeyTwo},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if len(conf.UnknownKey) != expectedCountTwo {
		t.Errorf(errUnknownKeyLenFormat, len(conf.UnknownKey), expectedCountTwo)
	}
}

func TestConf_Valid_Complete(t *testing.T) {
	t.Parallel()

	value := testValidConfigValue

	conf, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: testutil.KeyValues([]testutil.KeyValueInput{
			{
				Key:      testValidConfigKey,
				Readonly: false,
				Value:    &value,
			},
		}),
		UnknownKey: []string{testUnknownKey},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if len(conf.ConfigurationKey) != expectedCountOne {
		t.Errorf(
			errConfigKeyLenFormat,
			len(conf.ConfigurationKey),
			expectedCountOne,
		)
	}

	if len(conf.UnknownKey) != expectedCountOne {
		t.Errorf(errUnknownKeyLenFormat, len(conf.UnknownKey), expectedCountOne)
	}
}

func TestConf_Valid_MaxLengthValue(t *testing.T) {
	t.Parallel()

	maxValue := strings.Repeat("v", valueMaxLength)

	conf, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: testutil.KeyValues([]testutil.KeyValueInput{
			{
				Key:      testValidConfigKey,
				Readonly: false,
				Value:    &maxValue,
			},
		}),
		UnknownKey: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	configValue := conf.ConfigurationKey[0].Value().Value()
	if configValue != maxValue {
		t.Errorf(testutil.ErrorMismatch, maxValue, configValue)
	}
}

// An empty CiString is a valid value (sections 7.15 to 7.19 and errata
// v4.0 items 3.58 to 3.62), so the message accepts it.
func TestConf_EmptyUnknownKeyAccepted(t *testing.T) {
	t.Parallel()

	_, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: nil,
		UnknownKey:       []string{"ValidKey", ""},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestConf_UnknownKeyTooLong(t *testing.T) {
	t.Parallel()

	longKey := strings.Repeat("k", keyMaxLengthPlusOne)

	_, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: nil,
		UnknownKey:       []string{longKey},
	})
	if err == nil {
		t.Error("Conf() error = nil, want error for unknown key too long")
	}

	if !strings.Contains(err.Error(), errFieldUnknownKey) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldUnknownKey)
	}

	if !strings.Contains(err.Error(), errExceedsMaxLength) {
		t.Errorf(testutil.ErrorWantContains, err, errExceedsMaxLength)
	}
}

func TestConf_UnknownKeyInvalidChars(t *testing.T) {
	t.Parallel()

	_, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: nil,
		UnknownKey:       []string{"Invalid\x00Key"},
	})
	if err == nil {
		t.Error(errInvalidCharsUnknown)
	}

	if !strings.Contains(err.Error(), errFieldUnknownKey) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldUnknownKey)
	}
}

func TestConf_IndexedErrorMessages(t *testing.T) {
	t.Parallel()

	_, err := getconfiguration.Conf(getconfiguration.ConfInput{
		ConfigurationKey: nil,
		UnknownKey:       []string{testUnknownKey, testutil.NonPrintable},
	})
	if err == nil {
		t.Fatal("Conf() error = nil, want error for indexed invalid entries")
	}

	if !strings.Contains(err.Error(), errIndexedUnknownKey) {
		t.Errorf(testutil.ErrorWantContains, err, errIndexedUnknownKey)
	}
}
