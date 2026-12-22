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

// checks if the ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize{}

// ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize Additional parameters for the `/authorize` endpoint, keyed by grant type. Set to `null` to clear the stored `/authorize` parameters. If omitted, the stored value is unchanged.
type ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize struct {
	// Additional parameters sent with `grant_type=authorization_code` requests to the `/authorize` endpoint.
	AuthorizationCode    *map[string]string `json:"authorization_code,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize

// NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize {
	this := ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize{}
	return &this
}

// NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorizeWithDefaults instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorizeWithDefaults() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize {
	this := ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize{}
	return &this
}

// GetAuthorizationCode returns the AuthorizationCode field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) GetAuthorizationCode() map[string]string {
	if o == nil || IsNil(o.AuthorizationCode) {
		var ret map[string]string
		return ret
	}
	return *o.AuthorizationCode
}

// GetAuthorizationCodeOk returns a tuple with the AuthorizationCode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) GetAuthorizationCodeOk() (*map[string]string, bool) {
	if o == nil || IsNil(o.AuthorizationCode) {
		return nil, false
	}
	return o.AuthorizationCode, true
}

// HasAuthorizationCode returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) HasAuthorizationCode() bool {
	if o != nil && !IsNil(o.AuthorizationCode) {
		return true
	}

	return false
}

// SetAuthorizationCode gets a reference to the given map[string]string and assigns it to the AuthorizationCode field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) SetAuthorizationCode(v map[string]string) {
	o.AuthorizationCode = &v
}

func (o ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AuthorizationCode) {
		toSerialize["authorization_code"] = o.AuthorizationCode
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) UnmarshalJSON(data []byte) (err error) {
	varClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize := _ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize{}

	err = json.Unmarshal(data, &varClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize(varClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorization_code")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize struct {
	value *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize
	isSet bool
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) Get() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize {
	return v.value
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) Set(val *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize(val *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize {
	return &NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize{value: val, isSet: true}
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
