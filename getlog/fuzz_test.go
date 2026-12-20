//go:build !functional && !integration

package getlog_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/internal/testutil"
	types "github.com/evcorehq/ocpp16types"
)

// FuzzGetLogConf fuzzes status of GetLog.conf: the
// constructor accepts exactly the values of LogStatusEnumType.
func FuzzGetLogConf(f *testing.F) {
	f.Add(string(types.LogStatusEnumTypeAccepted))
	f.Add("")
	f.Add("accepted")

	f.Fuzz(func(t *testing.T, value string) {
		_, err := getlog.NewConf(getlog.ConfFields{
			Status:   types.LogStatusEnumType(value),
			Filename: nil,
		})

		valid := types.LogStatusEnumType(value).IsValid()
		testutil.WantEnumErr(t, err, value, valid)
	})
}

const (
	// fuzzMaxFilename is the length of filename (string[0..255]).
	fuzzMaxFilename = 255
	// fuzzSeedLength is one more than the length of filename.
	fuzzSeedLength = fuzzMaxFilename + 1
)

// FuzzGetLogConf_Filename fuzzes filename: the constructor accepts a value
// of at most 255 characters that is printable ASCII (OCPP 1.6 section
// 2.2).
func FuzzGetLogConf_Filename(f *testing.F) {
	f.Add("")
	f.Add("log.tar.gz")
	f.Add("tab\there")
	f.Add(strings.Repeat("A", fuzzSeedLength))

	f.Fuzz(func(t *testing.T, value string) {
		_, err := getlog.NewConf(getlog.ConfFields{
			Status:   types.LogStatusEnumTypeAccepted,
			Filename: &value,
		})

		count := utf8.RuneCountInString(value)
		printable := testutil.IsText(value, "")

		if (err == nil) != (printable && count <= fuzzMaxFilename) {
			t.Fatalf("filename %q: error = %v", value, err)
		}
	})
}
