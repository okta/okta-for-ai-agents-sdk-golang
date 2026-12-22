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

// checks if the SamlApplicationDelegationLinkFromCreatableV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &SamlApplicationDelegationLinkFromCreatableV2{}

// SamlApplicationDelegationLinkFromCreatableV2 Creates a delegation link. It accepts SAML 2.0 assertions issued for the referenced SAML app as subject tokens in the SAML to `refresh_token` step of Cross-App Access.
type SamlApplicationDelegationLinkFromCreatableV2 struct {
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the app instance
	AppInstanceOrn string                    `json:"appInstanceOrn"`
	TokenType      DelegationLinkTokenTypeV2 `json:"tokenType"`
	// The type of token source
	Type string `json:"type"`
}

type _SamlApplicationDelegationLinkFromCreatableV2 SamlApplicationDelegationLinkFromCreatableV2

// NewSamlApplicationDelegationLinkFromCreatableV2 instantiates a new SamlApplicationDelegationLinkFromCreatableV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewSamlApplicationDelegationLinkFromCreatableV2(appInstanceOrn string, tokenType DelegationLinkTokenTypeV2, type_ string) *SamlApplicationDelegationLinkFromCreatableV2 {
	this := SamlApplicationDelegationLinkFromCreatableV2{}
	this.AppInstanceOrn = appInstanceOrn
	this.TokenType = tokenType
	this.Type = type_
	return &this
}

// NewSamlApplicationDelegationLinkFromCreatableV2WithDefaults instantiates a new SamlApplicationDelegationLinkFromCreatableV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewSamlApplicationDelegationLinkFromCreatableV2WithDefaults() *SamlApplicationDelegationLinkFromCreatableV2 {
	this := SamlApplicationDelegationLinkFromCreatableV2{}
	return &this
}

// GetAppInstanceOrn returns the AppInstanceOrn field value
func (o *SamlApplicationDelegationLinkFromCreatableV2) GetAppInstanceOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AppInstanceOrn
}

// GetAppInstanceOrnOk returns a tuple with the AppInstanceOrn field value
// and a boolean to check if the value has been set.
func (o *SamlApplicationDelegationLinkFromCreatableV2) GetAppInstanceOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AppInstanceOrn, true
}

// SetAppInstanceOrn sets field value
func (o *SamlApplicationDelegationLinkFromCreatableV2) SetAppInstanceOrn(v string) {
	o.AppInstanceOrn = v
}

// GetTokenType returns the TokenType field value
func (o *SamlApplicationDelegationLinkFromCreatableV2) GetTokenType() DelegationLinkTokenTypeV2 {
	if o == nil {
		var ret DelegationLinkTokenTypeV2
		return ret
	}

	return o.TokenType
}

// GetTokenTypeOk returns a tuple with the TokenType field value
// and a boolean to check if the value has been set.
func (o *SamlApplicationDelegationLinkFromCreatableV2) GetTokenTypeOk() (*DelegationLinkTokenTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TokenType, true
}

// SetTokenType sets field value
func (o *SamlApplicationDelegationLinkFromCreatableV2) SetTokenType(v DelegationLinkTokenTypeV2) {
	o.TokenType = v
}

// GetType returns the Type field value
func (o *SamlApplicationDelegationLinkFromCreatableV2) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *SamlApplicationDelegationLinkFromCreatableV2) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *SamlApplicationDelegationLinkFromCreatableV2) SetType(v string) {
	o.Type = v
}

func (o SamlApplicationDelegationLinkFromCreatableV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o SamlApplicationDelegationLinkFromCreatableV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["appInstanceOrn"] = o.AppInstanceOrn
	if !IsZero(o.TokenType) {
		toSerialize["tokenType"] = o.TokenType
	}
	toSerialize["type"] = o.Type
	return toSerialize, nil
}

func (o *SamlApplicationDelegationLinkFromCreatableV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"appInstanceOrn",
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

	varSamlApplicationDelegationLinkFromCreatableV2 := _SamlApplicationDelegationLinkFromCreatableV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varSamlApplicationDelegationLinkFromCreatableV2)

	if err != nil {
		return err
	}

	*o = SamlApplicationDelegationLinkFromCreatableV2(varSamlApplicationDelegationLinkFromCreatableV2)

	return err
}

type NullableSamlApplicationDelegationLinkFromCreatableV2 struct {
	value *SamlApplicationDelegationLinkFromCreatableV2
	isSet bool
}

func (v NullableSamlApplicationDelegationLinkFromCreatableV2) Get() *SamlApplicationDelegationLinkFromCreatableV2 {
	return v.value
}

func (v *NullableSamlApplicationDelegationLinkFromCreatableV2) Set(val *SamlApplicationDelegationLinkFromCreatableV2) {
	v.value = val
	v.isSet = true
}

func (v NullableSamlApplicationDelegationLinkFromCreatableV2) IsSet() bool {
	return v.isSet
}

func (v *NullableSamlApplicationDelegationLinkFromCreatableV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableSamlApplicationDelegationLinkFromCreatableV2(val *SamlApplicationDelegationLinkFromCreatableV2) *NullableSamlApplicationDelegationLinkFromCreatableV2 {
	return &NullableSamlApplicationDelegationLinkFromCreatableV2{value: val, isSet: true}
}

func (v NullableSamlApplicationDelegationLinkFromCreatableV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableSamlApplicationDelegationLinkFromCreatableV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
