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

// checks if the ClientAuthSettingsPatchableV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsPatchableV2{}

// ClientAuthSettingsPatchableV2 Partial update for client authentication settings. Mutable fields include the name and the OAuth client configuration.
type ClientAuthSettingsPatchableV2 struct {
	AuthorizationServerConfiguration NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration `json:"authorizationServerConfiguration,omitempty"`
	// A human-readable name for this client authentication settings connection. Once set, the name cannot be cleared or set to null. This is required for MCP server and API server resources.
	Name                     *string                                                       `json:"name,omitempty"`
	OauthClientConfiguration NullableClientAuthSettingsPatchableV2OauthClientConfiguration `json:"oauthClientConfiguration,omitempty"`
	AdditionalProperties     map[string]interface{}
}

type _ClientAuthSettingsPatchableV2 ClientAuthSettingsPatchableV2

// NewClientAuthSettingsPatchableV2 instantiates a new ClientAuthSettingsPatchableV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsPatchableV2() *ClientAuthSettingsPatchableV2 {
	this := ClientAuthSettingsPatchableV2{}
	return &this
}

// NewClientAuthSettingsPatchableV2WithDefaults instantiates a new ClientAuthSettingsPatchableV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsPatchableV2WithDefaults() *ClientAuthSettingsPatchableV2 {
	this := ClientAuthSettingsPatchableV2{}
	return &this
}

// GetAuthorizationServerConfiguration returns the AuthorizationServerConfiguration field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClientAuthSettingsPatchableV2) GetAuthorizationServerConfiguration() ClientAuthSettingsPatchableV2AuthorizationServerConfiguration {
	if o == nil || IsNil(o.AuthorizationServerConfiguration.Get()) {
		var ret ClientAuthSettingsPatchableV2AuthorizationServerConfiguration
		return ret
	}
	return *o.AuthorizationServerConfiguration.Get()
}

// GetAuthorizationServerConfigurationOk returns a tuple with the AuthorizationServerConfiguration field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ClientAuthSettingsPatchableV2) GetAuthorizationServerConfigurationOk() (*ClientAuthSettingsPatchableV2AuthorizationServerConfiguration, bool) {
	if o == nil {
		return nil, false
	}
	return o.AuthorizationServerConfiguration.Get(), o.AuthorizationServerConfiguration.IsSet()
}

// HasAuthorizationServerConfiguration returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2) HasAuthorizationServerConfiguration() bool {
	if o != nil && o.AuthorizationServerConfiguration.IsSet() {
		return true
	}

	return false
}

// SetAuthorizationServerConfiguration gets a reference to the given NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration and assigns it to the AuthorizationServerConfiguration field.
func (o *ClientAuthSettingsPatchableV2) SetAuthorizationServerConfiguration(v ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) {
	o.AuthorizationServerConfiguration.Set(&v)
}

// SetAuthorizationServerConfigurationNil sets the value for AuthorizationServerConfiguration to be an explicit nil
func (o *ClientAuthSettingsPatchableV2) SetAuthorizationServerConfigurationNil() {
	o.AuthorizationServerConfiguration.Set(nil)
}

// UnsetAuthorizationServerConfiguration ensures that no value is present for AuthorizationServerConfiguration, not even an explicit nil
func (o *ClientAuthSettingsPatchableV2) UnsetAuthorizationServerConfiguration() {
	o.AuthorizationServerConfiguration.Unset()
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ClientAuthSettingsPatchableV2) SetName(v string) {
	o.Name = &v
}

// GetOauthClientConfiguration returns the OauthClientConfiguration field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClientAuthSettingsPatchableV2) GetOauthClientConfiguration() ClientAuthSettingsPatchableV2OauthClientConfiguration {
	if o == nil || IsNil(o.OauthClientConfiguration.Get()) {
		var ret ClientAuthSettingsPatchableV2OauthClientConfiguration
		return ret
	}
	return *o.OauthClientConfiguration.Get()
}

// GetOauthClientConfigurationOk returns a tuple with the OauthClientConfiguration field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ClientAuthSettingsPatchableV2) GetOauthClientConfigurationOk() (*ClientAuthSettingsPatchableV2OauthClientConfiguration, bool) {
	if o == nil {
		return nil, false
	}
	return o.OauthClientConfiguration.Get(), o.OauthClientConfiguration.IsSet()
}

// HasOauthClientConfiguration returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2) HasOauthClientConfiguration() bool {
	if o != nil && o.OauthClientConfiguration.IsSet() {
		return true
	}

	return false
}

// SetOauthClientConfiguration gets a reference to the given NullableClientAuthSettingsPatchableV2OauthClientConfiguration and assigns it to the OauthClientConfiguration field.
func (o *ClientAuthSettingsPatchableV2) SetOauthClientConfiguration(v ClientAuthSettingsPatchableV2OauthClientConfiguration) {
	o.OauthClientConfiguration.Set(&v)
}

// SetOauthClientConfigurationNil sets the value for OauthClientConfiguration to be an explicit nil
func (o *ClientAuthSettingsPatchableV2) SetOauthClientConfigurationNil() {
	o.OauthClientConfiguration.Set(nil)
}

// UnsetOauthClientConfiguration ensures that no value is present for OauthClientConfiguration, not even an explicit nil
func (o *ClientAuthSettingsPatchableV2) UnsetOauthClientConfiguration() {
	o.OauthClientConfiguration.Unset()
}

func (o ClientAuthSettingsPatchableV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsPatchableV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if o.AuthorizationServerConfiguration.IsSet() {
		toSerialize["authorizationServerConfiguration"] = o.AuthorizationServerConfiguration.Get()
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if o.OauthClientConfiguration.IsSet() {
		toSerialize["oauthClientConfiguration"] = o.OauthClientConfiguration.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsPatchableV2) UnmarshalJSON(data []byte) (err error) {
	varClientAuthSettingsPatchableV2 := _ClientAuthSettingsPatchableV2{}

	err = json.Unmarshal(data, &varClientAuthSettingsPatchableV2)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsPatchableV2(varClientAuthSettingsPatchableV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorizationServerConfiguration")
		delete(additionalProperties, "name")
		delete(additionalProperties, "oauthClientConfiguration")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsPatchableV2 struct {
	value *ClientAuthSettingsPatchableV2
	isSet bool
}

func (v NullableClientAuthSettingsPatchableV2) Get() *ClientAuthSettingsPatchableV2 {
	return v.value
}

func (v *NullableClientAuthSettingsPatchableV2) Set(val *ClientAuthSettingsPatchableV2) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsPatchableV2) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsPatchableV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsPatchableV2(val *ClientAuthSettingsPatchableV2) *NullableClientAuthSettingsPatchableV2 {
	return &NullableClientAuthSettingsPatchableV2{value: val, isSet: true}
}

func (v NullableClientAuthSettingsPatchableV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsPatchableV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
