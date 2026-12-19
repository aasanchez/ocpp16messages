// Package certificatesigned implements the CertificateSigned messages of the
// OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.
//
// # Use case
//
// CertificateSigned.req returns a signed Charge Point certificate to the Charge
// Point. The Central System sends it after the Certificate Authority signed the
// Certificate Signing Request (CSR) that the Charge Point sent in
// SignCertificate.req. The Charge Point answers with CertificateSigned.conf.
//
// The message belongs to the use cases A02 (Update Charge Point Certificate by
// request of Central System) and A03 (Update Charge Point Certificate initiated
// by the Charge Point) of the Security Whitepaper, section 2. Rules for the
// Charge Point there include:
//
//   - A02.FR.06: The Charge Point SHALL verify the validity of the signed
//     certificate in the CertificateSigned.req message.
//   - A02.FR.07: If the certificate is not valid, the Charge Point SHALL
//     respond to the CertificateSigned.conf with status Rejected, discard the
//     certificate and trigger an InvalidChargePointCertificate security event.
//   - A02.FR.08: If the certificate is valid, the Charge Point SHALL respond to
//     the CertificateSigned.req with status Accepted and switch to the new
//     certificate by reconnecting the websocket and TLS connection.
//
// This package checks only the field rules of section 5: the maximum length of
// certificateChain and the status enumeration. The configuration key
// CertificateSignedMaxChainSize can limit certificateChain further; checking it
// belongs to the Charge Point.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build CertificateSigned.req with [NewReq] and [ReqFields]. NewReq returns an
// error if certificateChain has more than 10000 characters (string[0..10000],
// section 5.1). Build CertificateSigned.conf with [NewConf] and [ConfFields].
// NewConf returns an error if status is not a value of
// CertificateSignedStatusEnumType (section 6.2).
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package certificatesigned
