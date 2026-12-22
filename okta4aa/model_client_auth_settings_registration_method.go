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

// ClientAuthSettingsRegistrationMethod How the OAuth client credentials for this connection are registered. This field is immutable and can't be changed after creation.
type ClientAuthSettingsRegistrationMethod string

// List of ClientAuthSettingsRegistrationMethod
const (
	CLIENTAUTHSETTINGSREGISTRATIONMETHOD_DCR    ClientAuthSettingsRegistrationMethod = "DCR"
	CLIENTAUTHSETTINGSREGISTRATIONMETHOD_STATIC ClientAuthSettingsRegistrationMethod = "STATIC"
)

// All allowed values of ClientAuthSettingsRegistrationMethod enum
var AllowedClientAuthSettingsRegistrationMethodEnumValues = []ClientAuthSettingsRegistrationMethod{
	"DCR",
	"STATIC",
}

func (v *ClientAuthSettingsRegistrationMethod) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ClientAuthSettingsRegistrationMethod(value)
	for _, existing := range AllowedClientAuthSettingsRegistrationMethodEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ClientAuthSettingsRegistrationMethod", value)
}

// NewClientAuthSettingsRegistrationMethodFromValue returns a pointer to a valid ClientAuthSettingsRegistrationMethod
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewClientAuthSettingsRegistrationMethodFromValue(v string) (*ClientAuthSettingsRegistrationMethod, error) {
	ev := ClientAuthSettingsRegistrationMethod(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ClientAuthSettingsRegistrationMethod: valid values are %v", v, AllowedClientAuthSettingsRegistrationMethodEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ClientAuthSettingsRegistrationMethod) IsValid() bool {
	for _, existing := range AllowedClientAuthSettingsRegistrationMethodEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ClientAuthSettingsRegistrationMethod value
func (v ClientAuthSettingsRegistrationMethod) Ptr() *ClientAuthSettingsRegistrationMethod {
	return &v
}

type NullableClientAuthSettingsRegistrationMethod struct {
	value *ClientAuthSettingsRegistrationMethod
	isSet bool
}

func (v NullableClientAuthSettingsRegistrationMethod) Get() *ClientAuthSettingsRegistrationMethod {
	return v.value
}

func (v *NullableClientAuthSettingsRegistrationMethod) Set(val *ClientAuthSettingsRegistrationMethod) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsRegistrationMethod) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsRegistrationMethod) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsRegistrationMethod(val *ClientAuthSettingsRegistrationMethod) *NullableClientAuthSettingsRegistrationMethod {
	return &NullableClientAuthSettingsRegistrationMethod{value: val, isSet: true}
}

func (v NullableClientAuthSettingsRegistrationMethod) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsRegistrationMethod) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
