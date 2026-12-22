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

// ClientAuthSettingsPurposeV2 the model 'ClientAuthSettingsPurposeV2'
type ClientAuthSettingsPurposeV2 string

// List of ClientAuthSettingsPurposeV2
const (
	CLIENTAUTHSETTINGSPURPOSEV2_AGENT_IMPORT ClientAuthSettingsPurposeV2 = "AGENT_IMPORT"
	CLIENTAUTHSETTINGSPURPOSEV2_STS          ClientAuthSettingsPurposeV2 = "STS"
	CLIENTAUTHSETTINGSPURPOSEV2_XAA          ClientAuthSettingsPurposeV2 = "XAA"
)

// All allowed values of ClientAuthSettingsPurposeV2 enum
var AllowedClientAuthSettingsPurposeV2EnumValues = []ClientAuthSettingsPurposeV2{
	"AGENT_IMPORT",
	"STS",
	"XAA",
}

func (v *ClientAuthSettingsPurposeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ClientAuthSettingsPurposeV2(value)
	for _, existing := range AllowedClientAuthSettingsPurposeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ClientAuthSettingsPurposeV2", value)
}

// NewClientAuthSettingsPurposeV2FromValue returns a pointer to a valid ClientAuthSettingsPurposeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewClientAuthSettingsPurposeV2FromValue(v string) (*ClientAuthSettingsPurposeV2, error) {
	ev := ClientAuthSettingsPurposeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ClientAuthSettingsPurposeV2: valid values are %v", v, AllowedClientAuthSettingsPurposeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ClientAuthSettingsPurposeV2) IsValid() bool {
	for _, existing := range AllowedClientAuthSettingsPurposeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ClientAuthSettingsPurposeV2 value
func (v ClientAuthSettingsPurposeV2) Ptr() *ClientAuthSettingsPurposeV2 {
	return &v
}

type NullableClientAuthSettingsPurposeV2 struct {
	value *ClientAuthSettingsPurposeV2
	isSet bool
}

func (v NullableClientAuthSettingsPurposeV2) Get() *ClientAuthSettingsPurposeV2 {
	return v.value
}

func (v *NullableClientAuthSettingsPurposeV2) Set(val *ClientAuthSettingsPurposeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsPurposeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsPurposeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsPurposeV2(val *ClientAuthSettingsPurposeV2) *NullableClientAuthSettingsPurposeV2 {
	return &NullableClientAuthSettingsPurposeV2{value: val, isSet: true}
}

func (v NullableClientAuthSettingsPurposeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsPurposeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
