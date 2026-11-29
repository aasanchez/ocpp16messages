package sendlocallist

import (
	"testing"

	types "github.com/aasanchez/ocpp16types"
)

func Test_copyAuthorizationList_EmptySlice(t *testing.T) {
	t.Parallel()

	const expectedLenZero = 0

	copied := copyAuthorizationList([]types.AuthorizationData{})

	if copied == nil {
		t.Fatal("copied list = nil, want empty slice")
	}

	if len(copied) != expectedLenZero {
		t.Fatalf("len(copied) = %d, want %d", len(copied), expectedLenZero)
	}
}

func Test_copyAuthorizationList_DoesNotShareArray(t *testing.T) {
	t.Parallel()

	const first = 0

	original := []types.AuthorizationData{{}}

	copied := copyAuthorizationList(original)

	if &copied[first] == &original[first] {
		t.Fatal("copied list shares its backing array with the input")
	}
}
