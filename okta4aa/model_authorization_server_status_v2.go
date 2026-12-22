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

// AuthorizationServerStatusV2 Current status of the authorization server in its lifecycle
type AuthorizationServerStatusV2 string

// List of AuthorizationServerStatusV2
const (
	AUTHORIZATIONSERVERSTATUSV2_ACTIVE   AuthorizationServerStatusV2 = "ACTIVE"
	AUTHORIZATIONSERVERSTATUSV2_INACTIVE AuthorizationServerStatusV2 = "INACTIVE"
	AUTHORIZATIONSERVERSTATUSV2_INVALID  AuthorizationServerStatusV2 = "INVALID"
)

// All allowed values of AuthorizationServerStatusV2 enum
var AllowedAuthorizationServerStatusV2EnumValues = []AuthorizationServerStatusV2{
	"ACTIVE",
	"INACTIVE",
	"INVALID",
}

func (v *AuthorizationServerStatusV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := AuthorizationServerStatusV2(value)
	for _, existing := range AllowedAuthorizationServerStatusV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid AuthorizationServerStatusV2", value)
}

// NewAuthorizationServerStatusV2FromValue returns a pointer to a valid AuthorizationServerStatusV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewAuthorizationServerStatusV2FromValue(v string) (*AuthorizationServerStatusV2, error) {
	ev := AuthorizationServerStatusV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for AuthorizationServerStatusV2: valid values are %v", v, AllowedAuthorizationServerStatusV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v AuthorizationServerStatusV2) IsValid() bool {
	for _, existing := range AllowedAuthorizationServerStatusV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AuthorizationServerStatusV2 value
func (v AuthorizationServerStatusV2) Ptr() *AuthorizationServerStatusV2 {
	return &v
}

type NullableAuthorizationServerStatusV2 struct {
	value *AuthorizationServerStatusV2
	isSet bool
}

func (v NullableAuthorizationServerStatusV2) Get() *AuthorizationServerStatusV2 {
	return v.value
}

func (v *NullableAuthorizationServerStatusV2) Set(val *AuthorizationServerStatusV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAuthorizationServerStatusV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAuthorizationServerStatusV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAuthorizationServerStatusV2(val *AuthorizationServerStatusV2) *NullableAuthorizationServerStatusV2 {
	return &NullableAuthorizationServerStatusV2{value: val, isSet: true}
}

func (v NullableAuthorizationServerStatusV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAuthorizationServerStatusV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
