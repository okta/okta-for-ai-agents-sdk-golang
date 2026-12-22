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

// checks if the ClientAuthSettingsClientCredentialsV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsClientCredentialsV2{}

// ClientAuthSettingsClientCredentialsV2 OAuth client credentials (the credential value is never returned)
type ClientAuthSettingsClientCredentialsV2 struct {
	// OAuth client ID
	ClientId             string                             `json:"clientId"`
	CredentialType       ClientAuthSettingsCredentialTypeV2 `json:"credentialType"`
	AdditionalProperties map[string]interface{}
}

type _ClientAuthSettingsClientCredentialsV2 ClientAuthSettingsClientCredentialsV2

// NewClientAuthSettingsClientCredentialsV2 instantiates a new ClientAuthSettingsClientCredentialsV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsClientCredentialsV2(clientId string, credentialType ClientAuthSettingsCredentialTypeV2) *ClientAuthSettingsClientCredentialsV2 {
	this := ClientAuthSettingsClientCredentialsV2{}
	this.ClientId = clientId
	this.CredentialType = credentialType
	return &this
}

// NewClientAuthSettingsClientCredentialsV2WithDefaults instantiates a new ClientAuthSettingsClientCredentialsV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsClientCredentialsV2WithDefaults() *ClientAuthSettingsClientCredentialsV2 {
	this := ClientAuthSettingsClientCredentialsV2{}
	return &this
}

// GetClientId returns the ClientId field value
func (o *ClientAuthSettingsClientCredentialsV2) GetClientId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ClientId
}

// GetClientIdOk returns a tuple with the ClientId field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsClientCredentialsV2) GetClientIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClientId, true
}

// SetClientId sets field value
func (o *ClientAuthSettingsClientCredentialsV2) SetClientId(v string) {
	o.ClientId = v
}

// GetCredentialType returns the CredentialType field value
func (o *ClientAuthSettingsClientCredentialsV2) GetCredentialType() ClientAuthSettingsCredentialTypeV2 {
	if o == nil {
		var ret ClientAuthSettingsCredentialTypeV2
		return ret
	}

	return o.CredentialType
}

// GetCredentialTypeOk returns a tuple with the CredentialType field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsClientCredentialsV2) GetCredentialTypeOk() (*ClientAuthSettingsCredentialTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CredentialType, true
}

// SetCredentialType sets field value
func (o *ClientAuthSettingsClientCredentialsV2) SetCredentialType(v ClientAuthSettingsCredentialTypeV2) {
	o.CredentialType = v
}

func (o ClientAuthSettingsClientCredentialsV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsClientCredentialsV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["clientId"] = o.ClientId
	if !IsZero(o.CredentialType) {
		toSerialize["credentialType"] = o.CredentialType
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsClientCredentialsV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"clientId",
		"credentialType",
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

	varClientAuthSettingsClientCredentialsV2 := _ClientAuthSettingsClientCredentialsV2{}

	err = json.Unmarshal(data, &varClientAuthSettingsClientCredentialsV2)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsClientCredentialsV2(varClientAuthSettingsClientCredentialsV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "clientId")
		delete(additionalProperties, "credentialType")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsClientCredentialsV2 struct {
	value *ClientAuthSettingsClientCredentialsV2
	isSet bool
}

func (v NullableClientAuthSettingsClientCredentialsV2) Get() *ClientAuthSettingsClientCredentialsV2 {
	return v.value
}

func (v *NullableClientAuthSettingsClientCredentialsV2) Set(val *ClientAuthSettingsClientCredentialsV2) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsClientCredentialsV2) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsClientCredentialsV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsClientCredentialsV2(val *ClientAuthSettingsClientCredentialsV2) *NullableClientAuthSettingsClientCredentialsV2 {
	return &NullableClientAuthSettingsClientCredentialsV2{value: val, isSet: true}
}

func (v NullableClientAuthSettingsClientCredentialsV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsClientCredentialsV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
