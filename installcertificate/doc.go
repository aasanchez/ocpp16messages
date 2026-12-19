// Package installcertificate implements the InstallCertificate messages of the
// OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.
//
// # Use case
//
// InstallCertificate.req asks the Charge Point to install a new root
// certificate: a Central System root certificate or a Manufacturer root
// certificate. The Charge Point answers with InstallCertificate.conf.
//
// The message belongs to use case M05 (Install CA certificate in a Charge
// Point) of the Security Whitepaper, section 2. Rules there include:
//
//   - M05.FR.01: After receiving an InstallCertificate.req, the Charge Point
//     SHALL attempt to install the certificate and respond with an
//     InstallCertificate.conf.
//   - M05.FR.03: If the current amount of installed certificates is at least
//     CertificateStoreMaxLength, the Charge Point SHALL indicate failure by
//     setting 'status' to 'Rejected'.
//
// Section 5.12 gives status the type CertificateStatusEnumType. The JSON schema
// of InstallCertificate.conf names the same values
// InstallCertificateStatusEnumType. The spec text wins, so this package uses
// CertificateStatusEnumType.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build InstallCertificate.req with [NewReq] and [ReqFields]. NewReq returns an
// error if certificateType is not a value of CertificateUseEnumType (section
// 6.4), or if certificate has more than 5500 characters (string[0..5500],
// section 5.11). Build InstallCertificate.conf with [NewConf] and [ConfFields].
// NewConf returns an error if status is not a value of
// CertificateStatusEnumType (section 6.3).
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package installcertificate
