// Package deletecertificate implements the DeleteCertificate messages of the
// OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.
//
// # Use case
//
// DeleteCertificate.req asks the Charge Point to delete an installed
// certificate. The certificate is named by its CertificateHashDataType: the
// hash algorithm, the issuer name hash, the issuer key hash and the serial
// number. The Charge Point answers with DeleteCertificate.conf.
//
// The message belongs to use case M04 (Delete a specific certificate from a
// Charge Point) of the Security Whitepaper, section 2. Rules there include:
//
//   - M04.FR.04: If the requested certificate was not found, the Charge Point
//     SHALL indicate failure by setting 'status' to 'NotFound' in the
//     DeleteCertificate.conf.
//   - M04.FR.05: Deletion of the Charge Point Certificate SHALL NOT be possible
//     via a DeleteCertificate.req.
//   - M04.FR.07: The Central System SHALL use the same hashAlgorithm as the
//     Charge Point uses to report the certificateHashData for the certificate
//     in the GetInstalledCertificateIds.conf.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build DeleteCertificate.req with [NewReq] and [ReqFields]. NewReq returns an
// error if certificateHashData breaks a rule of CertificateHashDataType
// (section 6.1), as the zero value does. Build DeleteCertificate.conf with
// [NewConf] and [ConfFields]. NewConf returns an error if status is not a value
// of DeleteCertificateStatusEnumType (section 6.7).
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package deletecertificate
