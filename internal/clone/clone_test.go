//go:build !functional && !integration

package clone_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/clone"
)

const (
	original = "original"
	changed  = "changed"
	first    = 0
)

func TestPointer(t *testing.T) {
	t.Parallel()

	if clone.Pointer[string](nil) != nil {
		t.Error("Pointer(nil) != nil")
	}

	value := original
	copied := clone.Pointer(&value)
	*copied = changed

	if value != original {
		t.Errorf("value = %q after a change to the copy, want %q",
			value, original)
	}
}

func TestSlice(t *testing.T) {
	t.Parallel()

	if clone.Slice[string](nil) != nil {
		t.Error("Slice(nil) != nil")
	}

	values := []string{original}
	copied := clone.Slice(values)
	copied[first] = changed

	if values[first] != original {
		t.Errorf(
			"values[0] = %q after a change to the copy, want %q",
			values[first], original,
		)
	}
}
