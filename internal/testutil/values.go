package testutil

const (
	// Int32Overflow is one more than the largest signed 32-bit value. It is
	// outside the range of the OCPP 1.6 integer type, so every integer field
	// rejects it.
	Int32Overflow = 2147483648
	// NonPrintable holds a control character. A CiString holds only
	// printable ASCII (section 2.2), so every CiString field rejects it.
	NonPrintable = "bad\x01value"
)
