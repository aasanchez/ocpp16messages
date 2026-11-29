package getconfiguration_test

import (
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16messages/getconfiguration"
	"github.com/aasanchez/ocpp16messages/internal/testutil"
)

const (
	testValidKey          = "HeartbeatInterval"
	testValidKeyTwo       = "ConnectionTimeOut"
	testValidKeyThree     = "MeterValueSampleInterval"
	errFieldKey           = "key"
	errExceedsMaxLength   = "maximum length of"
	keyMaxLength          = 50
	keyMaxLengthPlusOne   = 51
	expectedKeyCountOne   = 1
	expectedKeyCountThree = 3
	errIndexKeyZero       = "key[0]"
	errIndexKeyOne        = "key[1]"
)

func TestReq_Valid_NilKeys(t *testing.T) {
	t.Parallel()

	req, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: nil,
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Key != nil {
		t.Errorf("Req() Key = %v, want nil", req.Key)
	}
}

func TestReq_Valid_EmptyKeys(t *testing.T) {
	t.Parallel()

	req, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: []string{},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Key != nil {
		t.Errorf("Req() Key = %v, want nil", req.Key)
	}
}

func TestReq_Valid_SingleKey(t *testing.T) {
	t.Parallel()

	req, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: []string{testValidKey},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if len(req.Key) != expectedKeyCountOne {
		t.Errorf(
			"Req() Key length = %d, want %d",
			len(req.Key),
			expectedKeyCountOne,
		)
	}

	if req.Key[0].Value() != testValidKey {
		t.Errorf(testutil.ErrorMismatch, testValidKey, req.Key[0].Value())
	}
}

func TestReq_Valid_MultipleKeys(t *testing.T) {
	t.Parallel()

	req, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: []string{testValidKey, testValidKeyTwo, testValidKeyThree},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if len(req.Key) != expectedKeyCountThree {
		t.Errorf(
			"Req() Key len = %d, want %d",
			len(req.Key),
			expectedKeyCountThree,
		)
	}

	if req.Key[0].Value() != testValidKey {
		t.Errorf(testutil.ErrorMismatch, testValidKey, req.Key[0].Value())
	}

	if req.Key[1].Value() != testValidKeyTwo {
		t.Errorf(testutil.ErrorMismatch, testValidKeyTwo, req.Key[1].Value())
	}

	if req.Key[2].Value() != testValidKeyThree {
		t.Errorf(testutil.ErrorMismatch, testValidKeyThree, req.Key[2].Value())
	}
}

func TestReq_Valid_MaxLengthKey(t *testing.T) {
	t.Parallel()

	maxKey := strings.Repeat("k", keyMaxLength)

	req, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: []string{maxKey},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	if req.Key[0].Value() != maxKey {
		t.Errorf(testutil.ErrorMismatch, maxKey, req.Key[0].Value())
	}
}

// An empty CiString is a valid value (sections 7.15 to 7.19 and errata
// v4.0 items 3.58 to 3.62), so the message accepts it.
func TestReq_EmptyKeyInListAccepted(t *testing.T) {
	t.Parallel()

	_, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: []string{testValidKey, ""},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}

func TestReq_KeyTooLong(t *testing.T) {
	t.Parallel()

	longKey := strings.Repeat("k", keyMaxLengthPlusOne)

	_, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: []string{longKey},
	})
	if err == nil {
		t.Error("Req() error = nil, want error for key too long")
	}

	if !strings.Contains(err.Error(), errFieldKey) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldKey)
	}

	if !strings.Contains(err.Error(), errExceedsMaxLength) {
		t.Errorf(testutil.ErrorWantContains, err, errExceedsMaxLength)
	}
}

func TestReq_KeyInvalidChars(t *testing.T) {
	t.Parallel()

	_, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: []string{"Invalid\x00Key"},
	})
	if err == nil {
		t.Error("Req() error = nil, want error for invalid chars in key")
	}

	if !strings.Contains(err.Error(), errFieldKey) {
		t.Errorf(testutil.ErrorWantContains, err, errFieldKey)
	}
}

func TestReq_MultipleInvalidKeys(t *testing.T) {
	t.Parallel()

	_, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: []string{testutil.NonPrintable, "Invalid\x00Key"},
	})
	if err == nil {
		t.Error("Req() error = nil, want error for multiple invalid keys")
	}

	errStr := err.Error()

	if !strings.Contains(errStr, errIndexKeyZero) {
		t.Errorf(testutil.ErrorWantContains, err, errIndexKeyZero)
	}

	if !strings.Contains(errStr, errIndexKeyOne) {
		t.Errorf(testutil.ErrorWantContains, err, errIndexKeyOne)
	}
}

// An empty CiString is a valid value (sections 7.15 to 7.19 and errata
// v4.0 items 3.58 to 3.62), so the message accepts it.
func TestReq_FirstKeyEmptyRestValidAccepted(t *testing.T) {
	t.Parallel()

	_, err := getconfiguration.Req(getconfiguration.ReqInput{
		Key: []string{"", testValidKey},
	})
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}
}
