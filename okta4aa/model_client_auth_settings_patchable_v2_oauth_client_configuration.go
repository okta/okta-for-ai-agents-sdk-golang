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
)

// checks if the ClientAuthSettingsPatchableV2OauthClientConfiguration type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsPatchableV2OauthClientConfiguration{}

// ClientAuthSettingsPatchableV2OauthClientConfiguration OAuth protocol configuration for the connection. Set to `null` to remove the configuration entirely.
type ClientAuthSettingsPatchableV2OauthClientConfiguration struct {
	ClientCredentials *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials `json:"clientCredentials,omitempty"`
	// OAuth scopes to request when obtaining tokens. If provided, the array must contain at least one scope. Set to `null` to clear scopes (only valid for integrations that don't require scopes).
	Scopes                      []string                                                                                 `json:"scopes,omitempty"`
	AdditionalRequestParameters NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters `json:"additionalRequestParameters,omitempty"`
	AdditionalProperties        map[string]interface{}
}

type _ClientAuthSettingsPatchableV2OauthClientConfiguration ClientAuthSettingsPatchableV2OauthClientConfiguration

// NewClientAuthSettingsPatchableV2OauthClientConfiguration instantiates a new ClientAuthSettingsPatchableV2OauthClientConfiguration object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsPatchableV2OauthClientConfiguration() *ClientAuthSettingsPatchableV2OauthClientConfiguration {
	this := ClientAuthSettingsPatchableV2OauthClientConfiguration{}
	return &this
}

// NewClientAuthSettingsPatchableV2OauthClientConfigurationWithDefaults instantiates a new ClientAuthSettingsPatchableV2OauthClientConfiguration object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsPatchableV2OauthClientConfigurationWithDefaults() *ClientAuthSettingsPatchableV2OauthClientConfiguration {
	this := ClientAuthSettingsPatchableV2OauthClientConfiguration{}
	return &this
}

// GetClientCredentials returns the ClientCredentials field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetClientCredentials() ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials {
	if o == nil || IsNil(o.ClientCredentials) {
		var ret ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials
		return ret
	}
	return *o.ClientCredentials
}

// GetClientCredentialsOk returns a tuple with the ClientCredentials field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetClientCredentialsOk() (*ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials, bool) {
	if o == nil || IsNil(o.ClientCredentials) {
		return nil, false
	}
	return o.ClientCredentials, true
}

// HasClientCredentials returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) HasClientCredentials() bool {
	if o != nil && !IsNil(o.ClientCredentials) {
		return true
	}

	return false
}

// SetClientCredentials gets a reference to the given ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials and assigns it to the ClientCredentials field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) SetClientCredentials(v ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) {
	o.ClientCredentials = &v
}

// GetScopes returns the Scopes field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetScopes() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Scopes
}

// GetScopesOk returns a tuple with the Scopes field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetScopesOk() ([]string, bool) {
	if o == nil || IsNil(o.Scopes) {
		return nil, false
	}
	return o.Scopes, true
}

// HasScopes returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) HasScopes() bool {
	if o != nil && !IsNil(o.Scopes) {
		return true
	}

	return false
}

// SetScopes gets a reference to the given []string and assigns it to the Scopes field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) SetScopes(v []string) {
	o.Scopes = v
}

// GetAdditionalRequestParameters returns the AdditionalRequestParameters field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetAdditionalRequestParameters() ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters {
	if o == nil || IsNil(o.AdditionalRequestParameters.Get()) {
		var ret ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters
		return ret
	}
	return *o.AdditionalRequestParameters.Get()
}

// GetAdditionalRequestParametersOk returns a tuple with the AdditionalRequestParameters field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetAdditionalRequestParametersOk() (*ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters, bool) {
	if o == nil {
		return nil, false
	}
	return o.AdditionalRequestParameters.Get(), o.AdditionalRequestParameters.IsSet()
}

// HasAdditionalRequestParameters returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) HasAdditionalRequestParameters() bool {
	if o != nil && o.AdditionalRequestParameters.IsSet() {
		return true
	}

	return false
}

// SetAdditionalRequestParameters gets a reference to the given NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters and assigns it to the AdditionalRequestParameters field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) SetAdditionalRequestParameters(v ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) {
	o.AdditionalRequestParameters.Set(&v)
}

// SetAdditionalRequestParametersNil sets the value for AdditionalRequestParameters to be an explicit nil
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) SetAdditionalRequestParametersNil() {
	o.AdditionalRequestParameters.Set(nil)
}

// UnsetAdditionalRequestParameters ensures that no value is present for AdditionalRequestParameters, not even an explicit nil
func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) UnsetAdditionalRequestParameters() {
	o.AdditionalRequestParameters.Unset()
}

func (o ClientAuthSettingsPatchableV2OauthClientConfiguration) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsPatchableV2OauthClientConfiguration) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ClientCredentials) {
		toSerialize["clientCredentials"] = o.ClientCredentials
	}
	if o.Scopes != nil {
		toSerialize["scopes"] = o.Scopes
	}
	if o.AdditionalRequestParameters.IsSet() {
		toSerialize["additionalRequestParameters"] = o.AdditionalRequestParameters.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) UnmarshalJSON(data []byte) (err error) {
	varClientAuthSettingsPatchableV2OauthClientConfiguration := _ClientAuthSettingsPatchableV2OauthClientConfiguration{}

	err = json.Unmarshal(data, &varClientAuthSettingsPatchableV2OauthClientConfiguration)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsPatchableV2OauthClientConfiguration(varClientAuthSettingsPatchableV2OauthClientConfiguration)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "clientCredentials")
		delete(additionalProperties, "scopes")
		delete(additionalProperties, "additionalRequestParameters")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsPatchableV2OauthClientConfiguration struct {
	value *ClientAuthSettingsPatchableV2OauthClientConfiguration
	isSet bool
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfiguration) Get() *ClientAuthSettingsPatchableV2OauthClientConfiguration {
	return v.value
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfiguration) Set(val *ClientAuthSettingsPatchableV2OauthClientConfiguration) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfiguration) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfiguration) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsPatchableV2OauthClientConfiguration(val *ClientAuthSettingsPatchableV2OauthClientConfiguration) *NullableClientAuthSettingsPatchableV2OauthClientConfiguration {
	return &NullableClientAuthSettingsPatchableV2OauthClientConfiguration{value: val, isSet: true}
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfiguration) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfiguration) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
