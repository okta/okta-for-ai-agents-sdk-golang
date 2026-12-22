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

// checks if the ClientAuthSettingsAdditionalRequestParametersV2Authorize type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsAdditionalRequestParametersV2Authorize{}

// ClientAuthSettingsAdditionalRequestParametersV2Authorize Additional parameters for the `/authorize` endpoint, keyed by grant type.
type ClientAuthSettingsAdditionalRequestParametersV2Authorize struct {
	// Additional parameters sent with `grant_type=authorization_code` requests to the `/authorize` endpoint.
	AuthorizationCode    *map[string]string `json:"authorization_code,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ClientAuthSettingsAdditionalRequestParametersV2Authorize ClientAuthSettingsAdditionalRequestParametersV2Authorize

// NewClientAuthSettingsAdditionalRequestParametersV2Authorize instantiates a new ClientAuthSettingsAdditionalRequestParametersV2Authorize object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsAdditionalRequestParametersV2Authorize() *ClientAuthSettingsAdditionalRequestParametersV2Authorize {
	this := ClientAuthSettingsAdditionalRequestParametersV2Authorize{}
	return &this
}

// NewClientAuthSettingsAdditionalRequestParametersV2AuthorizeWithDefaults instantiates a new ClientAuthSettingsAdditionalRequestParametersV2Authorize object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsAdditionalRequestParametersV2AuthorizeWithDefaults() *ClientAuthSettingsAdditionalRequestParametersV2Authorize {
	this := ClientAuthSettingsAdditionalRequestParametersV2Authorize{}
	return &this
}

// GetAuthorizationCode returns the AuthorizationCode field value if set, zero value otherwise.
func (o *ClientAuthSettingsAdditionalRequestParametersV2Authorize) GetAuthorizationCode() map[string]string {
	if o == nil || IsNil(o.AuthorizationCode) {
		var ret map[string]string
		return ret
	}
	return *o.AuthorizationCode
}

// GetAuthorizationCodeOk returns a tuple with the AuthorizationCode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsAdditionalRequestParametersV2Authorize) GetAuthorizationCodeOk() (*map[string]string, bool) {
	if o == nil || IsNil(o.AuthorizationCode) {
		return nil, false
	}
	return o.AuthorizationCode, true
}

// HasAuthorizationCode returns a boolean if a field has been set.
func (o *ClientAuthSettingsAdditionalRequestParametersV2Authorize) HasAuthorizationCode() bool {
	if o != nil && !IsNil(o.AuthorizationCode) {
		return true
	}

	return false
}

// SetAuthorizationCode gets a reference to the given map[string]string and assigns it to the AuthorizationCode field.
func (o *ClientAuthSettingsAdditionalRequestParametersV2Authorize) SetAuthorizationCode(v map[string]string) {
	o.AuthorizationCode = &v
}

func (o ClientAuthSettingsAdditionalRequestParametersV2Authorize) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsAdditionalRequestParametersV2Authorize) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AuthorizationCode) {
		toSerialize["authorization_code"] = o.AuthorizationCode
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsAdditionalRequestParametersV2Authorize) UnmarshalJSON(data []byte) (err error) {
	varClientAuthSettingsAdditionalRequestParametersV2Authorize := _ClientAuthSettingsAdditionalRequestParametersV2Authorize{}

	err = json.Unmarshal(data, &varClientAuthSettingsAdditionalRequestParametersV2Authorize)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsAdditionalRequestParametersV2Authorize(varClientAuthSettingsAdditionalRequestParametersV2Authorize)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorization_code")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsAdditionalRequestParametersV2Authorize struct {
	value *ClientAuthSettingsAdditionalRequestParametersV2Authorize
	isSet bool
}

func (v NullableClientAuthSettingsAdditionalRequestParametersV2Authorize) Get() *ClientAuthSettingsAdditionalRequestParametersV2Authorize {
	return v.value
}

func (v *NullableClientAuthSettingsAdditionalRequestParametersV2Authorize) Set(val *ClientAuthSettingsAdditionalRequestParametersV2Authorize) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsAdditionalRequestParametersV2Authorize) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsAdditionalRequestParametersV2Authorize) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsAdditionalRequestParametersV2Authorize(val *ClientAuthSettingsAdditionalRequestParametersV2Authorize) *NullableClientAuthSettingsAdditionalRequestParametersV2Authorize {
	return &NullableClientAuthSettingsAdditionalRequestParametersV2Authorize{value: val, isSet: true}
}

func (v NullableClientAuthSettingsAdditionalRequestParametersV2Authorize) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsAdditionalRequestParametersV2Authorize) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
