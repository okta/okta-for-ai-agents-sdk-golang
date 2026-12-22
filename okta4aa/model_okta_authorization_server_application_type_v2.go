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

// OktaAuthorizationServerApplicationTypeV2 The type of an OAuth 2.0 / OpenID Connect client application
type OktaAuthorizationServerApplicationTypeV2 string

// List of OktaAuthorizationServerApplicationTypeV2
const (
	OKTAAUTHORIZATIONSERVERAPPLICATIONTYPEV2_NATIVE  OktaAuthorizationServerApplicationTypeV2 = "native"
	OKTAAUTHORIZATIONSERVERAPPLICATIONTYPEV2_SERVICE OktaAuthorizationServerApplicationTypeV2 = "service"
	OKTAAUTHORIZATIONSERVERAPPLICATIONTYPEV2_SPA     OktaAuthorizationServerApplicationTypeV2 = "spa"
	OKTAAUTHORIZATIONSERVERAPPLICATIONTYPEV2_WEB     OktaAuthorizationServerApplicationTypeV2 = "web"
)

// All allowed values of OktaAuthorizationServerApplicationTypeV2 enum
var AllowedOktaAuthorizationServerApplicationTypeV2EnumValues = []OktaAuthorizationServerApplicationTypeV2{
	"native",
	"service",
	"spa",
	"web",
}

func (v *OktaAuthorizationServerApplicationTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := OktaAuthorizationServerApplicationTypeV2(value)
	for _, existing := range AllowedOktaAuthorizationServerApplicationTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid OktaAuthorizationServerApplicationTypeV2", value)
}

// NewOktaAuthorizationServerApplicationTypeV2FromValue returns a pointer to a valid OktaAuthorizationServerApplicationTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewOktaAuthorizationServerApplicationTypeV2FromValue(v string) (*OktaAuthorizationServerApplicationTypeV2, error) {
	ev := OktaAuthorizationServerApplicationTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for OktaAuthorizationServerApplicationTypeV2: valid values are %v", v, AllowedOktaAuthorizationServerApplicationTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v OktaAuthorizationServerApplicationTypeV2) IsValid() bool {
	for _, existing := range AllowedOktaAuthorizationServerApplicationTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to OktaAuthorizationServerApplicationTypeV2 value
func (v OktaAuthorizationServerApplicationTypeV2) Ptr() *OktaAuthorizationServerApplicationTypeV2 {
	return &v
}

type NullableOktaAuthorizationServerApplicationTypeV2 struct {
	value *OktaAuthorizationServerApplicationTypeV2
	isSet bool
}

func (v NullableOktaAuthorizationServerApplicationTypeV2) Get() *OktaAuthorizationServerApplicationTypeV2 {
	return v.value
}

func (v *NullableOktaAuthorizationServerApplicationTypeV2) Set(val *OktaAuthorizationServerApplicationTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableOktaAuthorizationServerApplicationTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableOktaAuthorizationServerApplicationTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOktaAuthorizationServerApplicationTypeV2(val *OktaAuthorizationServerApplicationTypeV2) *NullableOktaAuthorizationServerApplicationTypeV2 {
	return &NullableOktaAuthorizationServerApplicationTypeV2{value: val, isSet: true}
}

func (v NullableOktaAuthorizationServerApplicationTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOktaAuthorizationServerApplicationTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
