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

// ClientAuthSettingsProtocol The authentication protocol used for this connection. Currently only OAuth 2.0 is supported. This field is immutable and can't be changed after creation.
type ClientAuthSettingsProtocol string

// List of ClientAuthSettingsProtocol
const (
	CLIENTAUTHSETTINGSPROTOCOL_OAUTH2 ClientAuthSettingsProtocol = "OAUTH2"
)

// All allowed values of ClientAuthSettingsProtocol enum
var AllowedClientAuthSettingsProtocolEnumValues = []ClientAuthSettingsProtocol{
	"OAUTH2",
}

func (v *ClientAuthSettingsProtocol) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ClientAuthSettingsProtocol(value)
	for _, existing := range AllowedClientAuthSettingsProtocolEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ClientAuthSettingsProtocol", value)
}

// NewClientAuthSettingsProtocolFromValue returns a pointer to a valid ClientAuthSettingsProtocol
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewClientAuthSettingsProtocolFromValue(v string) (*ClientAuthSettingsProtocol, error) {
	ev := ClientAuthSettingsProtocol(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ClientAuthSettingsProtocol: valid values are %v", v, AllowedClientAuthSettingsProtocolEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ClientAuthSettingsProtocol) IsValid() bool {
	for _, existing := range AllowedClientAuthSettingsProtocolEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ClientAuthSettingsProtocol value
func (v ClientAuthSettingsProtocol) Ptr() *ClientAuthSettingsProtocol {
	return &v
}

type NullableClientAuthSettingsProtocol struct {
	value *ClientAuthSettingsProtocol
	isSet bool
}

func (v NullableClientAuthSettingsProtocol) Get() *ClientAuthSettingsProtocol {
	return v.value
}

func (v *NullableClientAuthSettingsProtocol) Set(val *ClientAuthSettingsProtocol) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsProtocol) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsProtocol) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsProtocol(val *ClientAuthSettingsProtocol) *NullableClientAuthSettingsProtocol {
	return &NullableClientAuthSettingsProtocol{value: val, isSet: true}
}

func (v NullableClientAuthSettingsProtocol) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsProtocol) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
