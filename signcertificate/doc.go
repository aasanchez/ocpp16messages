// Package signcertificate implements the SignCertificate messages of the OCPP
// 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.
//
// # Use case
//
// SignCertificate.req carries the Certificate Signing Request (CSR) of the
// Charge Point to the Central System, which forwards it to the Certificate
// Authority. The Central System answers with SignCertificate.conf, and later
// returns the signed certificate in CertificateSigned.req.
//
// The message belongs to the use cases A02 and A03 of the Security Whitepaper,
// section 2. Rules there include:
//
//   - A02.FR.03: The Charge Point SHALL send the public key in form of a
//     Certificate Signing Request (CSR) as described in RFC 2986 and then PEM
//     encoded, using the SignCertificate.req message.
//   - A02.FR.11: Upon receipt of a SignCertificate.req, if it is able to
//     process the request, the Central System SHALL set status to Accepted in
//     the SignCertificate.conf.
//   - A02.FR.12: If it is not able to process the request, the Central System
//     SHALL set status to Rejected in the SignCertificate.conf.
//
// This package does not check that csr is a PEM encoded CSR: section 5.17 gives
// csr the field type string[0..5500], and that is the rule it checks.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build SignCertificate.req with [NewReq] and [ReqFields]. NewReq returns an
// error if csr has more than 5500 characters (string[0..5500], section 5.17).
// Build SignCertificate.conf with [NewConf] and [ConfFields]. NewConf returns
// an error if status is not a value of GenericStatusEnumType (section 6.10).
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package signcertificate
