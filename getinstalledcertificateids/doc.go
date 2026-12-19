// Package getinstalledcertificateids implements the GetInstalledCertificateIds
// messages of the OCPP 1.6 Security Whitepaper, "Improved security for OCPP
// 1.6-J", Edition 4.
//
// # Use case
//
// GetInstalledCertificateIds.req asks the Charge Point for the installed
// certificates of one certificateType. The Charge Point answers with
// GetInstalledCertificateIds.conf, with the CertificateHashDataType of each
// matching certificate.
//
// The message belongs to use case M03 (Retrieve list of available certificates
// from a Charge Point) of the Security Whitepaper, section 2. Rules there
// include:
//
//   - M03.FR.02: If no certificate matching certificateType was found, the
//     Charge Point SHALL indicate this by setting status in the
//     GetInstalledCertificateIds.conf to NotFound.
//   - M03.FR.04: If a certificate was found, the Charge Point SHALL include the
//     hash data for each matching installed certificate in the
//     GetInstalledCertificateIds.conf.
//
// Those rules link status and certificateHashData, but section 5.8 states no
// rule between the two fields, so this package does not check them.
//
// # Messages
//
// Each message is an immutable value: its fields are unexported, and each field
// has an accessor with the spec name. An optional field is a pointer, and nil
// means that the message does not have the field. The constructors copy
// pointers and slices, and the accessors return copies.
//
// Build GetInstalledCertificateIds.req with [NewReq] and [ReqFields]. NewReq
// returns an error if certificateType is not a value of CertificateUseEnumType
// (section 6.4). Build GetInstalledCertificateIds.conf with [NewConf] and
// [ConfFields]. NewConf returns an error if status is not a value of
// GetInstalledCertificateStatusEnumType (section 6.11), or if an item of
// certificateHashData breaks a rule of CertificateHashDataType (section 6.1).
//
// Errors cite the whitepaper: their Section starts with "Security", such as
// "Security 5.1", and Error prints it as "OCPP 1.6 Security section 5.1".
package getinstalledcertificateids
