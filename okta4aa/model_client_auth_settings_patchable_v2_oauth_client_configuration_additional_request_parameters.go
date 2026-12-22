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

// checks if the ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters{}

// ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters Custom parameters appended to OAuth requests made by Okta on behalf of this connection. Only allowed for API server and MCP server resources. Set to `null` to remove all additional request parameters.
type ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters struct {
	Authorize            NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize `json:"authorize,omitempty"`
	Token                NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken     `json:"token,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters

// NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters {
	this := ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters{}
	return &this
}

// NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersWithDefaults instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersWithDefaults() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters {
	this := ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters{}
	return &this
}

// GetAuthorize returns the Authorize field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) GetAuthorize() ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize {
	if o == nil || IsNil(o.Authorize.Get()) {
		var ret ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize
		return ret
	}
	return *o.Authorize.Get()
}

// GetAuthorizeOk returns a tuple with the Authorize field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) GetAuthorizeOk() (*ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize, bool) {
	if o == nil {
		return nil, false
	}
	return o.Authorize.Get(), o.Authorize.IsSet()
}

// HasAuthorize returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) HasAuthorize() bool {
	if o != nil && o.Authorize.IsSet() {
		return true
	}

	return false
}

// SetAuthorize gets a reference to the given NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize and assigns it to the Authorize field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) SetAuthorize(v ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) {
	o.Authorize.Set(&v)
}

// SetAuthorizeNil sets the value for Authorize to be an explicit nil
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) SetAuthorizeNil() {
	o.Authorize.Set(nil)
}

// UnsetAuthorize ensures that no value is present for Authorize, not even an explicit nil
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) UnsetAuthorize() {
	o.Authorize.Unset()
}

// GetToken returns the Token field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) GetToken() ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken {
	if o == nil || IsNil(o.Token.Get()) {
		var ret ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken
		return ret
	}
	return *o.Token.Get()
}

// GetTokenOk returns a tuple with the Token field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) GetTokenOk() (*ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken, bool) {
	if o == nil {
		return nil, false
	}
	return o.Token.Get(), o.Token.IsSet()
}

// HasToken returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) HasToken() bool {
	if o != nil && o.Token.IsSet() {
		return true
	}

	return false
}

// SetToken gets a reference to the given NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken and assigns it to the Token field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) SetToken(v ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) {
	o.Token.Set(&v)
}

// SetTokenNil sets the value for Token to be an explicit nil
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) SetTokenNil() {
	o.Token.Set(nil)
}

// UnsetToken ensures that no value is present for Token, not even an explicit nil
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) UnsetToken() {
	o.Token.Unset()
}

func (o ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if o.Authorize.IsSet() {
		toSerialize["authorize"] = o.Authorize.Get()
	}
	if o.Token.IsSet() {
		toSerialize["token"] = o.Token.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) UnmarshalJSON(data []byte) (err error) {
	varClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters := _ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters{}

	err = json.Unmarshal(data, &varClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters(varClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorize")
		delete(additionalProperties, "token")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters struct {
	value *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters
	isSet bool
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) Get() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters {
	return v.value
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) Set(val *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters(val *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters {
	return &NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters{value: val, isSet: true}
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
