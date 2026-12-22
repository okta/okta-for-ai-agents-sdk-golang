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

// checks if the ClientAuthSettingsPatchableV2AuthorizationServerConfiguration type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsPatchableV2AuthorizationServerConfiguration{}

// ClientAuthSettingsPatchableV2AuthorizationServerConfiguration Custom authorization server endpoint overrides for this connection. Only allowed for certain app resources (for example, Workday and Databricks). Set to `null` to remove the configuration.
type ClientAuthSettingsPatchableV2AuthorizationServerConfiguration struct {
	// The custom `/authorize` endpoint URL for the authorization server.
	AuthorizeEndpoint *string `json:"authorizeEndpoint,omitempty"`
	// The custom `/token` endpoint URL for the authorization server.
	TokenEndpoint        *string `json:"tokenEndpoint,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ClientAuthSettingsPatchableV2AuthorizationServerConfiguration ClientAuthSettingsPatchableV2AuthorizationServerConfiguration

// NewClientAuthSettingsPatchableV2AuthorizationServerConfiguration instantiates a new ClientAuthSettingsPatchableV2AuthorizationServerConfiguration object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsPatchableV2AuthorizationServerConfiguration() *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration {
	this := ClientAuthSettingsPatchableV2AuthorizationServerConfiguration{}
	return &this
}

// NewClientAuthSettingsPatchableV2AuthorizationServerConfigurationWithDefaults instantiates a new ClientAuthSettingsPatchableV2AuthorizationServerConfiguration object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsPatchableV2AuthorizationServerConfigurationWithDefaults() *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration {
	this := ClientAuthSettingsPatchableV2AuthorizationServerConfiguration{}
	return &this
}

// GetAuthorizeEndpoint returns the AuthorizeEndpoint field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) GetAuthorizeEndpoint() string {
	if o == nil || IsNil(o.AuthorizeEndpoint) {
		var ret string
		return ret
	}
	return *o.AuthorizeEndpoint
}

// GetAuthorizeEndpointOk returns a tuple with the AuthorizeEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) GetAuthorizeEndpointOk() (*string, bool) {
	if o == nil || IsNil(o.AuthorizeEndpoint) {
		return nil, false
	}
	return o.AuthorizeEndpoint, true
}

// HasAuthorizeEndpoint returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) HasAuthorizeEndpoint() bool {
	if o != nil && !IsNil(o.AuthorizeEndpoint) {
		return true
	}

	return false
}

// SetAuthorizeEndpoint gets a reference to the given string and assigns it to the AuthorizeEndpoint field.
func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) SetAuthorizeEndpoint(v string) {
	o.AuthorizeEndpoint = &v
}

// GetTokenEndpoint returns the TokenEndpoint field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) GetTokenEndpoint() string {
	if o == nil || IsNil(o.TokenEndpoint) {
		var ret string
		return ret
	}
	return *o.TokenEndpoint
}

// GetTokenEndpointOk returns a tuple with the TokenEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) GetTokenEndpointOk() (*string, bool) {
	if o == nil || IsNil(o.TokenEndpoint) {
		return nil, false
	}
	return o.TokenEndpoint, true
}

// HasTokenEndpoint returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) HasTokenEndpoint() bool {
	if o != nil && !IsNil(o.TokenEndpoint) {
		return true
	}

	return false
}

// SetTokenEndpoint gets a reference to the given string and assigns it to the TokenEndpoint field.
func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) SetTokenEndpoint(v string) {
	o.TokenEndpoint = &v
}

func (o ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AuthorizeEndpoint) {
		toSerialize["authorizeEndpoint"] = o.AuthorizeEndpoint
	}
	if !IsNil(o.TokenEndpoint) {
		toSerialize["tokenEndpoint"] = o.TokenEndpoint
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) UnmarshalJSON(data []byte) (err error) {
	varClientAuthSettingsPatchableV2AuthorizationServerConfiguration := _ClientAuthSettingsPatchableV2AuthorizationServerConfiguration{}

	err = json.Unmarshal(data, &varClientAuthSettingsPatchableV2AuthorizationServerConfiguration)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsPatchableV2AuthorizationServerConfiguration(varClientAuthSettingsPatchableV2AuthorizationServerConfiguration)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorizeEndpoint")
		delete(additionalProperties, "tokenEndpoint")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration struct {
	value *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration
	isSet bool
}

func (v NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration) Get() *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration {
	return v.value
}

func (v *NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration) Set(val *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration(val *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) *NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration {
	return &NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration{value: val, isSet: true}
}

func (v NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
