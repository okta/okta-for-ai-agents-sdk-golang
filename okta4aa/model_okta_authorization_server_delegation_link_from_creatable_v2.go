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
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the OktaAuthorizationServerDelegationLinkFromCreatableV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &OktaAuthorizationServerDelegationLinkFromCreatableV2{}

// OktaAuthorizationServerDelegationLinkFromCreatableV2 Create a delegation link from an Okta authorization server
type OktaAuthorizationServerDelegationLinkFromCreatableV2 struct {
	// The [Okta Resource Name (ORN)](/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the OAuth 2.0 client whose tokens are accepted
	ClientOrn string                    `json:"clientOrn"`
	TokenType DelegationLinkTokenTypeV2 `json:"tokenType"`
	// The type of token source
	Type string `json:"type"`
}

type _OktaAuthorizationServerDelegationLinkFromCreatableV2 OktaAuthorizationServerDelegationLinkFromCreatableV2

// NewOktaAuthorizationServerDelegationLinkFromCreatableV2 instantiates a new OktaAuthorizationServerDelegationLinkFromCreatableV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOktaAuthorizationServerDelegationLinkFromCreatableV2(clientOrn string, tokenType DelegationLinkTokenTypeV2, type_ string) *OktaAuthorizationServerDelegationLinkFromCreatableV2 {
	this := OktaAuthorizationServerDelegationLinkFromCreatableV2{}
	this.ClientOrn = clientOrn
	this.TokenType = tokenType
	this.Type = type_
	return &this
}

// NewOktaAuthorizationServerDelegationLinkFromCreatableV2WithDefaults instantiates a new OktaAuthorizationServerDelegationLinkFromCreatableV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOktaAuthorizationServerDelegationLinkFromCreatableV2WithDefaults() *OktaAuthorizationServerDelegationLinkFromCreatableV2 {
	this := OktaAuthorizationServerDelegationLinkFromCreatableV2{}
	return &this
}

// GetClientOrn returns the ClientOrn field value
func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetClientOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ClientOrn
}

// GetClientOrnOk returns a tuple with the ClientOrn field value
// and a boolean to check if the value has been set.
func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetClientOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClientOrn, true
}

// SetClientOrn sets field value
func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) SetClientOrn(v string) {
	o.ClientOrn = v
}

// GetTokenType returns the TokenType field value
func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetTokenType() DelegationLinkTokenTypeV2 {
	if o == nil {
		var ret DelegationLinkTokenTypeV2
		return ret
	}

	return o.TokenType
}

// GetTokenTypeOk returns a tuple with the TokenType field value
// and a boolean to check if the value has been set.
func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetTokenTypeOk() (*DelegationLinkTokenTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TokenType, true
}

// SetTokenType sets field value
func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) SetTokenType(v DelegationLinkTokenTypeV2) {
	o.TokenType = v
}

// GetType returns the Type field value
func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) SetType(v string) {
	o.Type = v
}

func (o OktaAuthorizationServerDelegationLinkFromCreatableV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o OktaAuthorizationServerDelegationLinkFromCreatableV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["clientOrn"] = o.ClientOrn
	if !IsZero(o.TokenType) {
		toSerialize["tokenType"] = o.TokenType
	}
	toSerialize["type"] = o.Type
	return toSerialize, nil
}

func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"clientOrn",
		"tokenType",
		"type",
	}

	allProperties := make(map[string]interface{})

	err = json.Unmarshal(data, &allProperties)

	if err != nil {
		return err
	}

	for _, requiredProperty := range requiredProperties {
		if _, exists := allProperties[requiredProperty]; !exists {
			return fmt.Errorf("no value given for required property %v", requiredProperty)
		}
	}

	varOktaAuthorizationServerDelegationLinkFromCreatableV2 := _OktaAuthorizationServerDelegationLinkFromCreatableV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varOktaAuthorizationServerDelegationLinkFromCreatableV2)

	if err != nil {
		return err
	}

	*o = OktaAuthorizationServerDelegationLinkFromCreatableV2(varOktaAuthorizationServerDelegationLinkFromCreatableV2)

	return err
}

type NullableOktaAuthorizationServerDelegationLinkFromCreatableV2 struct {
	value *OktaAuthorizationServerDelegationLinkFromCreatableV2
	isSet bool
}

func (v NullableOktaAuthorizationServerDelegationLinkFromCreatableV2) Get() *OktaAuthorizationServerDelegationLinkFromCreatableV2 {
	return v.value
}

func (v *NullableOktaAuthorizationServerDelegationLinkFromCreatableV2) Set(val *OktaAuthorizationServerDelegationLinkFromCreatableV2) {
	v.value = val
	v.isSet = true
}

func (v NullableOktaAuthorizationServerDelegationLinkFromCreatableV2) IsSet() bool {
	return v.isSet
}

func (v *NullableOktaAuthorizationServerDelegationLinkFromCreatableV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOktaAuthorizationServerDelegationLinkFromCreatableV2(val *OktaAuthorizationServerDelegationLinkFromCreatableV2) *NullableOktaAuthorizationServerDelegationLinkFromCreatableV2 {
	return &NullableOktaAuthorizationServerDelegationLinkFromCreatableV2{value: val, isSet: true}
}

func (v NullableOktaAuthorizationServerDelegationLinkFromCreatableV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOktaAuthorizationServerDelegationLinkFromCreatableV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
