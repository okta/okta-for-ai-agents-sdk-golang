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

// checks if the ClientAuthSettingsAdditionalRequestParametersV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsAdditionalRequestParametersV2{}

// ClientAuthSettingsAdditionalRequestParametersV2 Custom parameters appended to OAuth requests made by Okta on behalf of this connection. Only allowed for API server and MCP server resources. Each top-level key corresponds to an OAuth endpoint, and each nested key corresponds to a grant type. The values are key-value pairs sent as additional parameters in the request.
type ClientAuthSettingsAdditionalRequestParametersV2 struct {
	Authorize            *ClientAuthSettingsAdditionalRequestParametersV2Authorize `json:"authorize,omitempty"`
	Token                *ClientAuthSettingsAdditionalRequestParametersV2Token     `json:"token,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ClientAuthSettingsAdditionalRequestParametersV2 ClientAuthSettingsAdditionalRequestParametersV2

// NewClientAuthSettingsAdditionalRequestParametersV2 instantiates a new ClientAuthSettingsAdditionalRequestParametersV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsAdditionalRequestParametersV2() *ClientAuthSettingsAdditionalRequestParametersV2 {
	this := ClientAuthSettingsAdditionalRequestParametersV2{}
	return &this
}

// NewClientAuthSettingsAdditionalRequestParametersV2WithDefaults instantiates a new ClientAuthSettingsAdditionalRequestParametersV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsAdditionalRequestParametersV2WithDefaults() *ClientAuthSettingsAdditionalRequestParametersV2 {
	this := ClientAuthSettingsAdditionalRequestParametersV2{}
	return &this
}

// GetAuthorize returns the Authorize field value if set, zero value otherwise.
func (o *ClientAuthSettingsAdditionalRequestParametersV2) GetAuthorize() ClientAuthSettingsAdditionalRequestParametersV2Authorize {
	if o == nil || IsNil(o.Authorize) {
		var ret ClientAuthSettingsAdditionalRequestParametersV2Authorize
		return ret
	}
	return *o.Authorize
}

// GetAuthorizeOk returns a tuple with the Authorize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsAdditionalRequestParametersV2) GetAuthorizeOk() (*ClientAuthSettingsAdditionalRequestParametersV2Authorize, bool) {
	if o == nil || IsNil(o.Authorize) {
		return nil, false
	}
	return o.Authorize, true
}

// HasAuthorize returns a boolean if a field has been set.
func (o *ClientAuthSettingsAdditionalRequestParametersV2) HasAuthorize() bool {
	if o != nil && !IsNil(o.Authorize) {
		return true
	}

	return false
}

// SetAuthorize gets a reference to the given ClientAuthSettingsAdditionalRequestParametersV2Authorize and assigns it to the Authorize field.
func (o *ClientAuthSettingsAdditionalRequestParametersV2) SetAuthorize(v ClientAuthSettingsAdditionalRequestParametersV2Authorize) {
	o.Authorize = &v
}

// GetToken returns the Token field value if set, zero value otherwise.
func (o *ClientAuthSettingsAdditionalRequestParametersV2) GetToken() ClientAuthSettingsAdditionalRequestParametersV2Token {
	if o == nil || IsNil(o.Token) {
		var ret ClientAuthSettingsAdditionalRequestParametersV2Token
		return ret
	}
	return *o.Token
}

// GetTokenOk returns a tuple with the Token field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsAdditionalRequestParametersV2) GetTokenOk() (*ClientAuthSettingsAdditionalRequestParametersV2Token, bool) {
	if o == nil || IsNil(o.Token) {
		return nil, false
	}
	return o.Token, true
}

// HasToken returns a boolean if a field has been set.
func (o *ClientAuthSettingsAdditionalRequestParametersV2) HasToken() bool {
	if o != nil && !IsNil(o.Token) {
		return true
	}

	return false
}

// SetToken gets a reference to the given ClientAuthSettingsAdditionalRequestParametersV2Token and assigns it to the Token field.
func (o *ClientAuthSettingsAdditionalRequestParametersV2) SetToken(v ClientAuthSettingsAdditionalRequestParametersV2Token) {
	o.Token = &v
}

func (o ClientAuthSettingsAdditionalRequestParametersV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsAdditionalRequestParametersV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Authorize) {
		toSerialize["authorize"] = o.Authorize
	}
	if !IsNil(o.Token) {
		toSerialize["token"] = o.Token
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsAdditionalRequestParametersV2) UnmarshalJSON(data []byte) (err error) {
	varClientAuthSettingsAdditionalRequestParametersV2 := _ClientAuthSettingsAdditionalRequestParametersV2{}

	err = json.Unmarshal(data, &varClientAuthSettingsAdditionalRequestParametersV2)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsAdditionalRequestParametersV2(varClientAuthSettingsAdditionalRequestParametersV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorize")
		delete(additionalProperties, "token")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsAdditionalRequestParametersV2 struct {
	value *ClientAuthSettingsAdditionalRequestParametersV2
	isSet bool
}

func (v NullableClientAuthSettingsAdditionalRequestParametersV2) Get() *ClientAuthSettingsAdditionalRequestParametersV2 {
	return v.value
}

func (v *NullableClientAuthSettingsAdditionalRequestParametersV2) Set(val *ClientAuthSettingsAdditionalRequestParametersV2) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsAdditionalRequestParametersV2) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsAdditionalRequestParametersV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsAdditionalRequestParametersV2(val *ClientAuthSettingsAdditionalRequestParametersV2) *NullableClientAuthSettingsAdditionalRequestParametersV2 {
	return &NullableClientAuthSettingsAdditionalRequestParametersV2{value: val, isSet: true}
}

func (v NullableClientAuthSettingsAdditionalRequestParametersV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsAdditionalRequestParametersV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
