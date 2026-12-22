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

// AuthorizationServerProtocolV2 A mechanism that the authorization server can be used with to obtain tokens for calling a resource server. `STS` performs a direct OAuth 2.0 token exchange with the authorization server. `IDENTITY_ASSERTION` mints an Okta-issued ID-JAG token that identity-chains to the authorization server through cross-app access (XAA). Some authorization servers support only some protocols; see `protocolSupported`. The org authorization server (`OKTA_ORG`) supports both.
type AuthorizationServerProtocolV2 string

// List of AuthorizationServerProtocolV2
const (
	AUTHORIZATIONSERVERPROTOCOLV2_IDENTITY_ASSERTION AuthorizationServerProtocolV2 = "IDENTITY_ASSERTION"
	AUTHORIZATIONSERVERPROTOCOLV2_STS                AuthorizationServerProtocolV2 = "STS"
)

// All allowed values of AuthorizationServerProtocolV2 enum
var AllowedAuthorizationServerProtocolV2EnumValues = []AuthorizationServerProtocolV2{
	"IDENTITY_ASSERTION",
	"STS",
}

func (v *AuthorizationServerProtocolV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := AuthorizationServerProtocolV2(value)
	for _, existing := range AllowedAuthorizationServerProtocolV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid AuthorizationServerProtocolV2", value)
}

// NewAuthorizationServerProtocolV2FromValue returns a pointer to a valid AuthorizationServerProtocolV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewAuthorizationServerProtocolV2FromValue(v string) (*AuthorizationServerProtocolV2, error) {
	ev := AuthorizationServerProtocolV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for AuthorizationServerProtocolV2: valid values are %v", v, AllowedAuthorizationServerProtocolV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v AuthorizationServerProtocolV2) IsValid() bool {
	for _, existing := range AllowedAuthorizationServerProtocolV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AuthorizationServerProtocolV2 value
func (v AuthorizationServerProtocolV2) Ptr() *AuthorizationServerProtocolV2 {
	return &v
}

type NullableAuthorizationServerProtocolV2 struct {
	value *AuthorizationServerProtocolV2
	isSet bool
}

func (v NullableAuthorizationServerProtocolV2) Get() *AuthorizationServerProtocolV2 {
	return v.value
}

func (v *NullableAuthorizationServerProtocolV2) Set(val *AuthorizationServerProtocolV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAuthorizationServerProtocolV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAuthorizationServerProtocolV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAuthorizationServerProtocolV2(val *AuthorizationServerProtocolV2) *NullableAuthorizationServerProtocolV2 {
	return &NullableAuthorizationServerProtocolV2{value: val, isSet: true}
}

func (v NullableAuthorizationServerProtocolV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAuthorizationServerProtocolV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
