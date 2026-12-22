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

// ClientAuthSettingsGrantTypeV2 the model 'ClientAuthSettingsGrantTypeV2'
type ClientAuthSettingsGrantTypeV2 string

// List of ClientAuthSettingsGrantTypeV2
const (
	CLIENTAUTHSETTINGSGRANTTYPEV2_AUTHORIZATION_CODE                          ClientAuthSettingsGrantTypeV2 = "authorization_code"
	CLIENTAUTHSETTINGSGRANTTYPEV2_CLIENT_CREDENTIALS                          ClientAuthSettingsGrantTypeV2 = "client_credentials"
	CLIENTAUTHSETTINGSGRANTTYPEV2_URN_IETF_PARAMS_OAUTH_GRANT_TYPE_JWT_BEARER ClientAuthSettingsGrantTypeV2 = "urn:ietf:params:oauth:grant-type:jwt-bearer"
)

// All allowed values of ClientAuthSettingsGrantTypeV2 enum
var AllowedClientAuthSettingsGrantTypeV2EnumValues = []ClientAuthSettingsGrantTypeV2{
	"authorization_code",
	"client_credentials",
	"urn:ietf:params:oauth:grant-type:jwt-bearer",
}

func (v *ClientAuthSettingsGrantTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ClientAuthSettingsGrantTypeV2(value)
	for _, existing := range AllowedClientAuthSettingsGrantTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ClientAuthSettingsGrantTypeV2", value)
}

// NewClientAuthSettingsGrantTypeV2FromValue returns a pointer to a valid ClientAuthSettingsGrantTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewClientAuthSettingsGrantTypeV2FromValue(v string) (*ClientAuthSettingsGrantTypeV2, error) {
	ev := ClientAuthSettingsGrantTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ClientAuthSettingsGrantTypeV2: valid values are %v", v, AllowedClientAuthSettingsGrantTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ClientAuthSettingsGrantTypeV2) IsValid() bool {
	for _, existing := range AllowedClientAuthSettingsGrantTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ClientAuthSettingsGrantTypeV2 value
func (v ClientAuthSettingsGrantTypeV2) Ptr() *ClientAuthSettingsGrantTypeV2 {
	return &v
}

type NullableClientAuthSettingsGrantTypeV2 struct {
	value *ClientAuthSettingsGrantTypeV2
	isSet bool
}

func (v NullableClientAuthSettingsGrantTypeV2) Get() *ClientAuthSettingsGrantTypeV2 {
	return v.value
}

func (v *NullableClientAuthSettingsGrantTypeV2) Set(val *ClientAuthSettingsGrantTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsGrantTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsGrantTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsGrantTypeV2(val *ClientAuthSettingsGrantTypeV2) *NullableClientAuthSettingsGrantTypeV2 {
	return &NullableClientAuthSettingsGrantTypeV2{value: val, isSet: true}
}

func (v NullableClientAuthSettingsGrantTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsGrantTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
