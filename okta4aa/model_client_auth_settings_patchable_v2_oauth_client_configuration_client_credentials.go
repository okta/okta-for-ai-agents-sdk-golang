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

// checks if the ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials{}

// ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials Client credentials for updating the client secret.
type ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials struct {
	CredentialType *ClientAuthSettingsCredentialTypeV2 `json:"credentialType,omitempty"`
	// The new OAuth client secret. This property is write-only and is never returned in responses.
	ClientSecret         string `json:"clientSecret"`
	AdditionalProperties map[string]interface{}
}

type _ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials

// NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials(clientSecret string) *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials {
	this := ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials{}
	this.ClientSecret = clientSecret
	return &this
}

// NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentialsWithDefaults instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentialsWithDefaults() *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials {
	this := ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials{}
	return &this
}

// GetCredentialType returns the CredentialType field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) GetCredentialType() ClientAuthSettingsCredentialTypeV2 {
	if o == nil || IsNil(o.CredentialType) {
		var ret ClientAuthSettingsCredentialTypeV2
		return ret
	}
	return *o.CredentialType
}

// GetCredentialTypeOk returns a tuple with the CredentialType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) GetCredentialTypeOk() (*ClientAuthSettingsCredentialTypeV2, bool) {
	if o == nil || IsNil(o.CredentialType) {
		return nil, false
	}
	return o.CredentialType, true
}

// HasCredentialType returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) HasCredentialType() bool {
	if o != nil && !IsNil(o.CredentialType) {
		return true
	}

	return false
}

// SetCredentialType gets a reference to the given ClientAuthSettingsCredentialTypeV2 and assigns it to the CredentialType field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) SetCredentialType(v ClientAuthSettingsCredentialTypeV2) {
	o.CredentialType = &v
}

// GetClientSecret returns the ClientSecret field value
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) GetClientSecret() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ClientSecret
}

// GetClientSecretOk returns a tuple with the ClientSecret field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) GetClientSecretOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClientSecret, true
}

// SetClientSecret sets field value
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) SetClientSecret(v string) {
	o.ClientSecret = v
}

func (o ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.CredentialType) {
		toSerialize["credentialType"] = o.CredentialType
	}
	toSerialize["clientSecret"] = o.ClientSecret

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"clientSecret",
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

	varClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials := _ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials{}

	err = json.Unmarshal(data, &varClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials(varClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "credentialType")
		delete(additionalProperties, "clientSecret")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials struct {
	value *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials
	isSet bool
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) Get() *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials {
	return v.value
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) Set(val *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials(val *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) *NullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials {
	return &NullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials{value: val, isSet: true}
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
