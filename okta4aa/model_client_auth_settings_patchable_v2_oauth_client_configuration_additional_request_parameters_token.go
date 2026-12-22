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

// checks if the ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken{}

// ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken Additional parameters for the `/token` endpoint, keyed by grant type. Set to `null` to clear the stored `/token` parameters. If omitted, the stored value is unchanged.
type ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken struct {
	// Additional parameters sent with `grant_type=authorization_code` requests to the `/token` endpoint.
	AuthorizationCode *map[string]string `json:"authorization_code,omitempty"`
	// Additional parameters sent with `grant_type=refresh_token` requests to the `/token` endpoint.
	RefreshToken *map[string]string `json:"refresh_token,omitempty"`
	// Additional parameters sent with `grant_type=client_credentials` requests to the `/token` endpoint.
	ClientCredentials *map[string]string `json:"client_credentials,omitempty"`
	// Additional parameters sent with JWT Bearer assertion grant requests to the `/token` endpoint.
	UrnIetfParamsOauthGrantTypeJwtBearer *map[string]string `json:"urn:ietf:params:oauth:grant-type:jwt-bearer,omitempty"`
	AdditionalProperties                 map[string]interface{}
}

type _ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken

// NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken {
	this := ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken{}
	return &this
}

// NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersTokenWithDefaults instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersTokenWithDefaults() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken {
	this := ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken{}
	return &this
}

// GetAuthorizationCode returns the AuthorizationCode field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetAuthorizationCode() map[string]string {
	if o == nil || IsNil(o.AuthorizationCode) {
		var ret map[string]string
		return ret
	}
	return *o.AuthorizationCode
}

// GetAuthorizationCodeOk returns a tuple with the AuthorizationCode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetAuthorizationCodeOk() (*map[string]string, bool) {
	if o == nil || IsNil(o.AuthorizationCode) {
		return nil, false
	}
	return o.AuthorizationCode, true
}

// HasAuthorizationCode returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) HasAuthorizationCode() bool {
	if o != nil && !IsNil(o.AuthorizationCode) {
		return true
	}

	return false
}

// SetAuthorizationCode gets a reference to the given map[string]string and assigns it to the AuthorizationCode field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) SetAuthorizationCode(v map[string]string) {
	o.AuthorizationCode = &v
}

// GetRefreshToken returns the RefreshToken field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetRefreshToken() map[string]string {
	if o == nil || IsNil(o.RefreshToken) {
		var ret map[string]string
		return ret
	}
	return *o.RefreshToken
}

// GetRefreshTokenOk returns a tuple with the RefreshToken field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetRefreshTokenOk() (*map[string]string, bool) {
	if o == nil || IsNil(o.RefreshToken) {
		return nil, false
	}
	return o.RefreshToken, true
}

// HasRefreshToken returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) HasRefreshToken() bool {
	if o != nil && !IsNil(o.RefreshToken) {
		return true
	}

	return false
}

// SetRefreshToken gets a reference to the given map[string]string and assigns it to the RefreshToken field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) SetRefreshToken(v map[string]string) {
	o.RefreshToken = &v
}

// GetClientCredentials returns the ClientCredentials field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetClientCredentials() map[string]string {
	if o == nil || IsNil(o.ClientCredentials) {
		var ret map[string]string
		return ret
	}
	return *o.ClientCredentials
}

// GetClientCredentialsOk returns a tuple with the ClientCredentials field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetClientCredentialsOk() (*map[string]string, bool) {
	if o == nil || IsNil(o.ClientCredentials) {
		return nil, false
	}
	return o.ClientCredentials, true
}

// HasClientCredentials returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) HasClientCredentials() bool {
	if o != nil && !IsNil(o.ClientCredentials) {
		return true
	}

	return false
}

// SetClientCredentials gets a reference to the given map[string]string and assigns it to the ClientCredentials field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) SetClientCredentials(v map[string]string) {
	o.ClientCredentials = &v
}

// GetUrnIetfParamsOauthGrantTypeJwtBearer returns the UrnIetfParamsOauthGrantTypeJwtBearer field value if set, zero value otherwise.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetUrnIetfParamsOauthGrantTypeJwtBearer() map[string]string {
	if o == nil || IsNil(o.UrnIetfParamsOauthGrantTypeJwtBearer) {
		var ret map[string]string
		return ret
	}
	return *o.UrnIetfParamsOauthGrantTypeJwtBearer
}

// GetUrnIetfParamsOauthGrantTypeJwtBearerOk returns a tuple with the UrnIetfParamsOauthGrantTypeJwtBearer field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetUrnIetfParamsOauthGrantTypeJwtBearerOk() (*map[string]string, bool) {
	if o == nil || IsNil(o.UrnIetfParamsOauthGrantTypeJwtBearer) {
		return nil, false
	}
	return o.UrnIetfParamsOauthGrantTypeJwtBearer, true
}

// HasUrnIetfParamsOauthGrantTypeJwtBearer returns a boolean if a field has been set.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) HasUrnIetfParamsOauthGrantTypeJwtBearer() bool {
	if o != nil && !IsNil(o.UrnIetfParamsOauthGrantTypeJwtBearer) {
		return true
	}

	return false
}

// SetUrnIetfParamsOauthGrantTypeJwtBearer gets a reference to the given map[string]string and assigns it to the UrnIetfParamsOauthGrantTypeJwtBearer field.
func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) SetUrnIetfParamsOauthGrantTypeJwtBearer(v map[string]string) {
	o.UrnIetfParamsOauthGrantTypeJwtBearer = &v
}

func (o ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AuthorizationCode) {
		toSerialize["authorization_code"] = o.AuthorizationCode
	}
	if !IsNil(o.RefreshToken) {
		toSerialize["refresh_token"] = o.RefreshToken
	}
	if !IsNil(o.ClientCredentials) {
		toSerialize["client_credentials"] = o.ClientCredentials
	}
	if !IsNil(o.UrnIetfParamsOauthGrantTypeJwtBearer) {
		toSerialize["urn:ietf:params:oauth:grant-type:jwt-bearer"] = o.UrnIetfParamsOauthGrantTypeJwtBearer
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) UnmarshalJSON(data []byte) (err error) {
	varClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken := _ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken{}

	err = json.Unmarshal(data, &varClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken(varClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorization_code")
		delete(additionalProperties, "refresh_token")
		delete(additionalProperties, "client_credentials")
		delete(additionalProperties, "urn:ietf:params:oauth:grant-type:jwt-bearer")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken struct {
	value *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken
	isSet bool
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) Get() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken {
	return v.value
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) Set(val *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken(val *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken {
	return &NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken{value: val, isSet: true}
}

func (v NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
