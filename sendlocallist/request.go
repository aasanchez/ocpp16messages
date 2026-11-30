package sendlocallist

import (
	"errors"

	"github.com/aasanchez/ocpp16messages/internal/check"
	"github.com/aasanchez/ocpp16messages/internal/clone"
	types "github.com/aasanchez/ocpp16types"
)

const (
	// sectionReq is the section of SendLocalList.req in OCPP 1.6.
	sectionReq = "6.41"
	// sectionAuthorizationData is the section of AuthorizationData.
	sectionAuthorizationData = "7.1"
	// idTagMaxLength is the maximum length of a CiString20Type (section
	// 7.15).
	idTagMaxLength = 20
	// fieldList is the spec name of localAuthorizationList.
	fieldList = "localAuthorizationList"
	// ruleListVersion is the rule of listVersion, errata v4.0 item 3.52.
	ruleListVersion = "SHALL NOT be -1 or 0 as these have a special meaning " +
		"in GetLocalListVersion.conf"
	// ruleUnique is the rule of localAuthorizationList (section 6.41).
	ruleUnique = "All idTags in the localAuthorizationList MUST be unique, " +
		"no duplicate values are allowed."
	// ruleIdTagInfo is the rule of AuthorizationData.idTagInfo (section 7.1).
	ruleIdTagInfo = "Required when UpdateType is Full"
	// noList and emptyList are the two values of listVersion that
	// GetLocalListVersion.conf gives a special meaning (errata v4.0, item
	// 3.52).
	noList    = -1
	emptyList = 0
)

// ReqFields holds the fields of a SendLocalList.req message (section 6.41).
// Build each field with its constructor in ocpp16types.
type ReqFields struct {
	// ListVersion is listVersion, integer, 1..1. Spec (errata v4.0, item
	// 3.52): "Required. In case of a full update this is the version number
	// of the full list. In case of a differential update it is the version
	// number of the list after the update has been applied. SHALL NOT be -1
	// or 0 as these have a special meaning in GetLocalListVersion.conf"
	ListVersion types.Integer
	// LocalAuthorizationList is localAuthorizationList, AuthorizationData,
	// 0..*. Spec: "Optional. In case of a full update this contains the list
	// of values that form the new local authorization list. In case of a
	// differential update it contains the changes to be applied to the local
	// authorization list in the Charge Point. Maximum number of
	// AuthorizationData elements is available in the configuration key:
	// SendLocalListMaxLength"
	LocalAuthorizationList []types.AuthorizationData
	// UpdateType is updateType, UpdateType, 1..1. Spec: "Required. This
	// contains the type of update (full or differential) of this request."
	UpdateType types.UpdateType
}

// Req is the OCPP 1.6 SendLocalList.req message, sent by the Central System
// to the Charge Point. Section 6.41: "If no (empty) localAuthorizationList is
// given and the updateType is Full, all identifications are removed from the
// list. Requesting a Differential update without (empty)
// localAuthorizationList will have no effect on the list."
//
// Fields: listVersion ([types.Integer], 1..1), localAuthorizationList
// ([types.AuthorizationData], 0..*) and updateType ([types.UpdateType],
// 1..1).
//
// Spec: OCPP 1.6 Edition 2, section 6.41 SendLocalList.req.
type Req struct {
	listVersion            types.Integer
	localAuthorizationList []types.AuthorizationData
	updateType             types.UpdateType
}

// NewReq returns the SendLocalList.req message with the given fields. It
// returns an error, a join of [*types.ValidationError] values, if:
//   - listVersion is -1 or 0 (errata v4.0, item 3.52: "SHALL NOT be -1 or 0
//     as these have a special meaning in GetLocalListVersion.conf"). The
//     error wraps [types.ErrInvalidValue].
//   - updateType is empty (the error wraps [types.ErrEmptyValue]) or not a
//     value of UpdateType (the error wraps [types.ErrInvalidValue]).
//   - two items of localAuthorizationList have the same idTag, compared
//     case-insensitively as IdToken requires (section 7.28). Section 6.41:
//     "All idTags in the localAuthorizationList MUST be unique". The error
//     is for the later item, such as "localAuthorizationList[2].idTag", and
//     wraps [types.ErrInvalidValue].
//   - updateType is Full and an item of localAuthorizationList has no
//     idTagInfo (section 7.1: "Required when UpdateType is Full"). The error
//     is for the item, such as "localAuthorizationList[0].idTagInfo", and
//     wraps [types.ErrEmptyValue].
func NewReq(fields ReqFields) (Req, error) {
	err := errors.Join(
		checkListVersion(fields.ListVersion),
		check.RequiredEnum(
			"updateType", "UpdateType", fields.UpdateType, sectionReq, "7.48",
		),
		checkUnique(fields.LocalAuthorizationList),
		checkIdTagInfo(fields.UpdateType, fields.LocalAuthorizationList),
	)
	if err != nil {
		return Req{}, err
	}

	return Req{
		listVersion:            fields.ListVersion,
		localAuthorizationList: clone.Slice(fields.LocalAuthorizationList),
		updateType:             fields.UpdateType,
	}, nil
}

// checkListVersion checks the rule of errata v4.0, item 3.52.
func checkListVersion(listVersion types.Integer) error {
	value := listVersion.Value()
	if value != noList && value != emptyList {
		return nil
	}

	return check.Invalid(
		"listVersion", "integer", listVersion.String(), ruleListVersion,
		sectionReq,
	)
}

// checkUnique checks that no two items of list have the same idTag.
func checkUnique(list []types.AuthorizationData) error {
	errs := make([]error, len(list))
	seen := make(map[idTagKey]struct{}, len(list))

	for index, authorizationData := range list {
		idTag := authorizationData.IdTag().String()

		key := foldIdTag(idTag)
		if _, found := seen[key]; !found {
			seen[key] = struct{}{}

			continue
		}

		errs[index] = check.Invalid(
			check.Index(fieldList, index)+".idTag", "IdToken",
			idTag, ruleUnique, sectionReq,
		)
	}

	return errors.Join(errs...)
}

// idTagKey holds an idTag in lower case, padded with zero bytes. An idTag
// is a CiString20Type: at most 20 printable ASCII characters (section 7.15),
// so it never holds a zero byte and two keys are equal only when the idTags
// are equal without case, as IdToken.Equal compares them. A key is an array,
// so building one does not allocate.
type idTagKey [idTagMaxLength]byte

// foldIdTag returns the idTagKey of idTag.
func foldIdTag(idTag string) idTagKey {
	var key idTagKey

	for index := range min(len(idTag), idTagMaxLength) {
		key[index] = toLowerASCII(idTag[index])
	}

	return key
}

// toLowerASCII returns the lower case of an ASCII letter, and any other
// byte as it is.
func toLowerASCII(char byte) byte {
	if 'A' <= char && char <= 'Z' {
		return char + ('a' - 'A')
	}

	return char
}

// checkIdTagInfo checks that each item of list has an idTagInfo when
// updateType is Full.
func checkIdTagInfo(
	updateType types.UpdateType, list []types.AuthorizationData,
) error {
	if updateType != types.UpdateTypeFull {
		return nil
	}

	errs := make([]error, len(list))

	for index, item := range list {
		if item.IdTagInfo() != nil {
			continue
		}

		errs[index] = check.Empty(
			check.Index(fieldList, index)+".idTagInfo", "IdTagInfo",
			ruleIdTagInfo, sectionAuthorizationData,
		)
	}

	return errors.Join(errs...)
}

// ListVersion returns listVersion (section 6.41): "In case of a full update
// this is the version number of the full list. In case of a differential
// update it is the version number of the list after the update has been
// applied."
func (r Req) ListVersion() types.Integer {
	return r.listVersion
}

// LocalAuthorizationList returns a copy of localAuthorizationList (section
// 6.41): "In case of a full update this contains the list of values that form
// the new local authorization list. In case of a differential update it
// contains the changes to be applied to the local authorization list in the
// Charge Point." A change to the returned slice does not change the message.
func (r Req) LocalAuthorizationList() []types.AuthorizationData {
	return clone.Slice(r.localAuthorizationList)
}

// UpdateType returns updateType (section 6.41): "This contains the type of
// update (full or differential) of this request."
func (r Req) UpdateType() types.UpdateType {
	return r.updateType
}
