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

// AuthorizationServerTypeV2 How the authorization server's metadata is sourced
type AuthorizationServerTypeV2 string

// List of AuthorizationServerTypeV2
const (
	AUTHORIZATIONSERVERTYPEV2_DISCOVERABLE AuthorizationServerTypeV2 = "DISCOVERABLE"
	AUTHORIZATIONSERVERTYPEV2_MANUAL       AuthorizationServerTypeV2 = "MANUAL"
	AUTHORIZATIONSERVERTYPEV2_OIN          AuthorizationServerTypeV2 = "OIN"
	AUTHORIZATIONSERVERTYPEV2_OKTA         AuthorizationServerTypeV2 = "OKTA"
	AUTHORIZATIONSERVERTYPEV2_OKTA_ORG     AuthorizationServerTypeV2 = "OKTA_ORG"
)

// All allowed values of AuthorizationServerTypeV2 enum
var AllowedAuthorizationServerTypeV2EnumValues = []AuthorizationServerTypeV2{
	"DISCOVERABLE",
	"MANUAL",
	"OIN",
	"OKTA",
	"OKTA_ORG",
}

func (v *AuthorizationServerTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := AuthorizationServerTypeV2(value)
	for _, existing := range AllowedAuthorizationServerTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid AuthorizationServerTypeV2", value)
}

// NewAuthorizationServerTypeV2FromValue returns a pointer to a valid AuthorizationServerTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewAuthorizationServerTypeV2FromValue(v string) (*AuthorizationServerTypeV2, error) {
	ev := AuthorizationServerTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for AuthorizationServerTypeV2: valid values are %v", v, AllowedAuthorizationServerTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v AuthorizationServerTypeV2) IsValid() bool {
	for _, existing := range AllowedAuthorizationServerTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AuthorizationServerTypeV2 value
func (v AuthorizationServerTypeV2) Ptr() *AuthorizationServerTypeV2 {
	return &v
}

type NullableAuthorizationServerTypeV2 struct {
	value *AuthorizationServerTypeV2
	isSet bool
}

func (v NullableAuthorizationServerTypeV2) Get() *AuthorizationServerTypeV2 {
	return v.value
}

func (v *NullableAuthorizationServerTypeV2) Set(val *AuthorizationServerTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAuthorizationServerTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAuthorizationServerTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAuthorizationServerTypeV2(val *AuthorizationServerTypeV2) *NullableAuthorizationServerTypeV2 {
	return &NullableAuthorizationServerTypeV2{value: val, isSet: true}
}

func (v NullableAuthorizationServerTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAuthorizationServerTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
