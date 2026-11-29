package testutil

// Format strings for test failure messages.
const (
	// ErrorUnexpectedError formats an error that was not expected.
	// Parameter: the error.
	ErrorUnexpectedError = "Unexpected Error: %v"

	// ErrorWantContains formats an error that does not contain the
	// expected text. Parameters: the error and the expected substring.
	ErrorWantContains = "error = %v, want error containing '%s'"

	// ErrorWantNil formats a nil error where an error was expected.
	// Parameter: the condition that should have caused an error.
	ErrorWantNil = "error = nil, want error for %s"

	// ErrorWantNonNil formats a nil value where a value was expected.
	// Parameter: the name of the value.
	ErrorWantNonNil = "%s = nil, want non-nil"

	// ErrorMismatch formats a mismatch with %q. Parameters: the expected
	// and the actual value.
	ErrorMismatch = "Expected %q, got %q"

	// ErrorMismatchValue formats a mismatch with %v. Parameters: the
	// expected and the actual value.
	ErrorMismatchValue = "Expected %v, got %v"

	// ErrorWrapping formats an error that does not wrap the expected error.
	// Parameters: the outer error and the expected wrapped error.
	ErrorWrapping = "%v, wants wrapping %v"
)
