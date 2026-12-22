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

// OktaAuthorizationServerGrantTypeV2 An OAuth 2.0 / OpenID Connect grant type supported by a client application. Limited to grant types that are part of the public OAuth 2.0 / OpenID Connect contract; internal-only grant types are excluded.
type OktaAuthorizationServerGrantTypeV2 string

// List of OktaAuthorizationServerGrantTypeV2
const (
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_AUTHORIZATION_CODE                              OktaAuthorizationServerGrantTypeV2 = "authorization_code"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_CLIENT_CREDENTIALS                              OktaAuthorizationServerGrantTypeV2 = "client_credentials"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_IMPLICIT                                        OktaAuthorizationServerGrantTypeV2 = "implicit"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_INTERACTION_CODE                                OktaAuthorizationServerGrantTypeV2 = "interaction_code"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_PASSWORD                                        OktaAuthorizationServerGrantTypeV2 = "password"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_REFRESH_TOKEN                                   OktaAuthorizationServerGrantTypeV2 = "refresh_token"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_URN_IETF_PARAMS_OAUTH_GRANT_TYPE_DEVICE_CODE    OktaAuthorizationServerGrantTypeV2 = "urn:ietf:params:oauth:grant-type:device_code"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_URN_IETF_PARAMS_OAUTH_GRANT_TYPE_JWT_BEARER     OktaAuthorizationServerGrantTypeV2 = "urn:ietf:params:oauth:grant-type:jwt-bearer"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_URN_IETF_PARAMS_OAUTH_GRANT_TYPE_SAML2_BEARER   OktaAuthorizationServerGrantTypeV2 = "urn:ietf:params:oauth:grant-type:saml2-bearer"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_URN_IETF_PARAMS_OAUTH_GRANT_TYPE_TOKEN_EXCHANGE OktaAuthorizationServerGrantTypeV2 = "urn:ietf:params:oauth:grant-type:token-exchange"
	OKTAAUTHORIZATIONSERVERGRANTTYPEV2_URN_OPENID_PARAMS_GRANT_TYPE_CIBA               OktaAuthorizationServerGrantTypeV2 = "urn:openid:params:grant-type:ciba"
)

// All allowed values of OktaAuthorizationServerGrantTypeV2 enum
var AllowedOktaAuthorizationServerGrantTypeV2EnumValues = []OktaAuthorizationServerGrantTypeV2{
	"authorization_code",
	"client_credentials",
	"implicit",
	"interaction_code",
	"password",
	"refresh_token",
	"urn:ietf:params:oauth:grant-type:device_code",
	"urn:ietf:params:oauth:grant-type:jwt-bearer",
	"urn:ietf:params:oauth:grant-type:saml2-bearer",
	"urn:ietf:params:oauth:grant-type:token-exchange",
	"urn:openid:params:grant-type:ciba",
}

func (v *OktaAuthorizationServerGrantTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := OktaAuthorizationServerGrantTypeV2(value)
	for _, existing := range AllowedOktaAuthorizationServerGrantTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid OktaAuthorizationServerGrantTypeV2", value)
}

// NewOktaAuthorizationServerGrantTypeV2FromValue returns a pointer to a valid OktaAuthorizationServerGrantTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewOktaAuthorizationServerGrantTypeV2FromValue(v string) (*OktaAuthorizationServerGrantTypeV2, error) {
	ev := OktaAuthorizationServerGrantTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for OktaAuthorizationServerGrantTypeV2: valid values are %v", v, AllowedOktaAuthorizationServerGrantTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v OktaAuthorizationServerGrantTypeV2) IsValid() bool {
	for _, existing := range AllowedOktaAuthorizationServerGrantTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to OktaAuthorizationServerGrantTypeV2 value
func (v OktaAuthorizationServerGrantTypeV2) Ptr() *OktaAuthorizationServerGrantTypeV2 {
	return &v
}

type NullableOktaAuthorizationServerGrantTypeV2 struct {
	value *OktaAuthorizationServerGrantTypeV2
	isSet bool
}

func (v NullableOktaAuthorizationServerGrantTypeV2) Get() *OktaAuthorizationServerGrantTypeV2 {
	return v.value
}

func (v *NullableOktaAuthorizationServerGrantTypeV2) Set(val *OktaAuthorizationServerGrantTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableOktaAuthorizationServerGrantTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableOktaAuthorizationServerGrantTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOktaAuthorizationServerGrantTypeV2(val *OktaAuthorizationServerGrantTypeV2) *NullableOktaAuthorizationServerGrantTypeV2 {
	return &NullableOktaAuthorizationServerGrantTypeV2{value: val, isSet: true}
}

func (v NullableOktaAuthorizationServerGrantTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOktaAuthorizationServerGrantTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
