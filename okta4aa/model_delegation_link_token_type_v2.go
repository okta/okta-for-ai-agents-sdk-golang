/*
Okta for AI Agents

APIs for registering, managing, and securing AI agents and their connections to resources in your Okta org.

Copyright 2026 Okta, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

API version: 2025.08.0
Contact: devex-public@okta.com
*/

package okta4aa

import (
	"encoding/json"
	"fmt"
)

// DelegationLinkTokenTypeV2 The type of token accepted by the delegation link
type DelegationLinkTokenTypeV2 string

// List of DelegationLinkTokenTypeV2
const (
	DELEGATIONLINKTOKENTYPEV2_ACCESS_TOKEN   DelegationLinkTokenTypeV2 = "ACCESS_TOKEN"
	DELEGATIONLINKTOKENTYPEV2_ID_TOKEN       DelegationLinkTokenTypeV2 = "ID_TOKEN"
	DELEGATIONLINKTOKENTYPEV2_SAML_ASSERTION DelegationLinkTokenTypeV2 = "SAML_ASSERTION"
)

// All allowed values of DelegationLinkTokenTypeV2 enum
var AllowedDelegationLinkTokenTypeV2EnumValues = []DelegationLinkTokenTypeV2{
	"ACCESS_TOKEN",
	"ID_TOKEN",
	"SAML_ASSERTION",
}

func (v *DelegationLinkTokenTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := DelegationLinkTokenTypeV2(value)
	for _, existing := range AllowedDelegationLinkTokenTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid DelegationLinkTokenTypeV2", value)
}

// NewDelegationLinkTokenTypeV2FromValue returns a pointer to a valid DelegationLinkTokenTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewDelegationLinkTokenTypeV2FromValue(v string) (*DelegationLinkTokenTypeV2, error) {
	ev := DelegationLinkTokenTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for DelegationLinkTokenTypeV2: valid values are %v", v, AllowedDelegationLinkTokenTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v DelegationLinkTokenTypeV2) IsValid() bool {
	for _, existing := range AllowedDelegationLinkTokenTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DelegationLinkTokenTypeV2 value
func (v DelegationLinkTokenTypeV2) Ptr() *DelegationLinkTokenTypeV2 {
	return &v
}

type NullableDelegationLinkTokenTypeV2 struct {
	value *DelegationLinkTokenTypeV2
	isSet bool
}

func (v NullableDelegationLinkTokenTypeV2) Get() *DelegationLinkTokenTypeV2 {
	return v.value
}

func (v *NullableDelegationLinkTokenTypeV2) Set(val *DelegationLinkTokenTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkTokenTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkTokenTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkTokenTypeV2(val *DelegationLinkTokenTypeV2) *NullableDelegationLinkTokenTypeV2 {
	return &NullableDelegationLinkTokenTypeV2{value: val, isSet: true}
}

func (v NullableDelegationLinkTokenTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkTokenTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
