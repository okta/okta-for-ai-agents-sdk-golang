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

// checks if the ClientAuthSettingsClientCredentialsWriteV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsClientCredentialsWriteV2{}

// ClientAuthSettingsClientCredentialsWriteV2 OAuth client credentials. Required for `STATIC` registration. When present, `credentialType`, `clientId`, and `clientSecret` must be supplied.
type ClientAuthSettingsClientCredentialsWriteV2 struct {
	// OAuth client ID
	ClientId string `json:"clientId"`
	// OAuth client secret (write-only, never returned in responses)
	ClientSecret         string                             `json:"clientSecret"`
	CredentialType       ClientAuthSettingsCredentialTypeV2 `json:"credentialType"`
	AdditionalProperties map[string]interface{}
}

type _ClientAuthSettingsClientCredentialsWriteV2 ClientAuthSettingsClientCredentialsWriteV2

// NewClientAuthSettingsClientCredentialsWriteV2 instantiates a new ClientAuthSettingsClientCredentialsWriteV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsClientCredentialsWriteV2(clientId string, clientSecret string, credentialType ClientAuthSettingsCredentialTypeV2) *ClientAuthSettingsClientCredentialsWriteV2 {
	this := ClientAuthSettingsClientCredentialsWriteV2{}
	this.ClientId = clientId
	this.ClientSecret = clientSecret
	this.CredentialType = credentialType
	return &this
}

// NewClientAuthSettingsClientCredentialsWriteV2WithDefaults instantiates a new ClientAuthSettingsClientCredentialsWriteV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsClientCredentialsWriteV2WithDefaults() *ClientAuthSettingsClientCredentialsWriteV2 {
	this := ClientAuthSettingsClientCredentialsWriteV2{}
	return &this
}

// GetClientId returns the ClientId field value
func (o *ClientAuthSettingsClientCredentialsWriteV2) GetClientId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ClientId
}

// GetClientIdOk returns a tuple with the ClientId field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsClientCredentialsWriteV2) GetClientIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClientId, true
}

// SetClientId sets field value
func (o *ClientAuthSettingsClientCredentialsWriteV2) SetClientId(v string) {
	o.ClientId = v
}

// GetClientSecret returns the ClientSecret field value
func (o *ClientAuthSettingsClientCredentialsWriteV2) GetClientSecret() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ClientSecret
}

// GetClientSecretOk returns a tuple with the ClientSecret field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsClientCredentialsWriteV2) GetClientSecretOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClientSecret, true
}

// SetClientSecret sets field value
func (o *ClientAuthSettingsClientCredentialsWriteV2) SetClientSecret(v string) {
	o.ClientSecret = v
}

// GetCredentialType returns the CredentialType field value
func (o *ClientAuthSettingsClientCredentialsWriteV2) GetCredentialType() ClientAuthSettingsCredentialTypeV2 {
	if o == nil {
		var ret ClientAuthSettingsCredentialTypeV2
		return ret
	}

	return o.CredentialType
}

// GetCredentialTypeOk returns a tuple with the CredentialType field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsClientCredentialsWriteV2) GetCredentialTypeOk() (*ClientAuthSettingsCredentialTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CredentialType, true
}

// SetCredentialType sets field value
func (o *ClientAuthSettingsClientCredentialsWriteV2) SetCredentialType(v ClientAuthSettingsCredentialTypeV2) {
	o.CredentialType = v
}

func (o ClientAuthSettingsClientCredentialsWriteV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsClientCredentialsWriteV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["clientId"] = o.ClientId
	toSerialize["clientSecret"] = o.ClientSecret
	if !IsZero(o.CredentialType) {
		toSerialize["credentialType"] = o.CredentialType
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsClientCredentialsWriteV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"clientId",
		"clientSecret",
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

	varClientAuthSettingsClientCredentialsWriteV2 := _ClientAuthSettingsClientCredentialsWriteV2{}

	err = json.Unmarshal(data, &varClientAuthSettingsClientCredentialsWriteV2)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsClientCredentialsWriteV2(varClientAuthSettingsClientCredentialsWriteV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "clientId")
		delete(additionalProperties, "clientSecret")
		delete(additionalProperties, "credentialType")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsClientCredentialsWriteV2 struct {
	value *ClientAuthSettingsClientCredentialsWriteV2
	isSet bool
}

func (v NullableClientAuthSettingsClientCredentialsWriteV2) Get() *ClientAuthSettingsClientCredentialsWriteV2 {
	return v.value
}

func (v *NullableClientAuthSettingsClientCredentialsWriteV2) Set(val *ClientAuthSettingsClientCredentialsWriteV2) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsClientCredentialsWriteV2) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsClientCredentialsWriteV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsClientCredentialsWriteV2(val *ClientAuthSettingsClientCredentialsWriteV2) *NullableClientAuthSettingsClientCredentialsWriteV2 {
	return &NullableClientAuthSettingsClientCredentialsWriteV2{value: val, isSet: true}
}

func (v NullableClientAuthSettingsClientCredentialsWriteV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsClientCredentialsWriteV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
