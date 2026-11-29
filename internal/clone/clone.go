// Package clone holds the helpers that the message packages use to keep a
// message immutable: a message never shares memory with the fields the
// caller passed in, or with a value that an accessor returns.
//
// It is internal, so it is not part of the public API.
package clone

// Pointer returns a pointer to a copy of *value, or nil when value is nil.
func Pointer[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}

// Slice returns a copy of values, or nil when values is nil.
func Slice[T any](values []T) []T {
	if values == nil {
		return nil
	}

	copied := make([]T, len(values))
	copy(copied, values)

	return copied
}
