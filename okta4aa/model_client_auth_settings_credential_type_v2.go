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

// ClientAuthSettingsCredentialTypeV2 The type of client credential
type ClientAuthSettingsCredentialTypeV2 string

// List of ClientAuthSettingsCredentialTypeV2
const (
	CLIENTAUTHSETTINGSCREDENTIALTYPEV2_CLIENT_SECRET ClientAuthSettingsCredentialTypeV2 = "CLIENT_SECRET"
)

// All allowed values of ClientAuthSettingsCredentialTypeV2 enum
var AllowedClientAuthSettingsCredentialTypeV2EnumValues = []ClientAuthSettingsCredentialTypeV2{
	"CLIENT_SECRET",
}

func (v *ClientAuthSettingsCredentialTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ClientAuthSettingsCredentialTypeV2(value)
	for _, existing := range AllowedClientAuthSettingsCredentialTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ClientAuthSettingsCredentialTypeV2", value)
}

// NewClientAuthSettingsCredentialTypeV2FromValue returns a pointer to a valid ClientAuthSettingsCredentialTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewClientAuthSettingsCredentialTypeV2FromValue(v string) (*ClientAuthSettingsCredentialTypeV2, error) {
	ev := ClientAuthSettingsCredentialTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ClientAuthSettingsCredentialTypeV2: valid values are %v", v, AllowedClientAuthSettingsCredentialTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ClientAuthSettingsCredentialTypeV2) IsValid() bool {
	for _, existing := range AllowedClientAuthSettingsCredentialTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ClientAuthSettingsCredentialTypeV2 value
func (v ClientAuthSettingsCredentialTypeV2) Ptr() *ClientAuthSettingsCredentialTypeV2 {
	return &v
}

type NullableClientAuthSettingsCredentialTypeV2 struct {
	value *ClientAuthSettingsCredentialTypeV2
	isSet bool
}

func (v NullableClientAuthSettingsCredentialTypeV2) Get() *ClientAuthSettingsCredentialTypeV2 {
	return v.value
}

func (v *NullableClientAuthSettingsCredentialTypeV2) Set(val *ClientAuthSettingsCredentialTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsCredentialTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsCredentialTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsCredentialTypeV2(val *ClientAuthSettingsCredentialTypeV2) *NullableClientAuthSettingsCredentialTypeV2 {
	return &NullableClientAuthSettingsCredentialTypeV2{value: val, isSet: true}
}

func (v NullableClientAuthSettingsCredentialTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsCredentialTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
