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

// checks if the ClientAuthSettingsCreatableV2OauthClientConfiguration type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsCreatableV2OauthClientConfiguration{}

// ClientAuthSettingsCreatableV2OauthClientConfiguration OAuth protocol configuration for the connection. This is required for integrations that need OAuth settings beyond client credentials, such as scopes. Omit for integrations that don't require additional protocol configuration.
type ClientAuthSettingsCreatableV2OauthClientConfiguration struct {
	RegistrationMethod *ClientAuthSettingsRegistrationMethod       `json:"registrationMethod,omitempty"`
	ClientCredentials  *ClientAuthSettingsClientCredentialsWriteV2 `json:"clientCredentials,omitempty"`
	// The OAuth 2.0 grant types used for this connection. Currently constrained to a single value.  **Valid grant types by purpose:** * `AGENT_IMPORT`: `authorization_code` or `client_credentials` * `STS`: `authorization_code` only (brokered consent requires user involvement) * `XAA`: `urn:ietf:params:oauth:grant-type:jwt-bearer` only
	GrantTypes []ClientAuthSettingsGrantTypeV2 `json:"grantTypes"`
	// OAuth scopes to request when obtaining tokens. If provided, the array must contain at least one scope. Set to `null` to clear scopes (only valid for integrations that don't require scopes).
	Scopes                      []string                                         `json:"scopes,omitempty"`
	AdditionalRequestParameters *ClientAuthSettingsAdditionalRequestParametersV2 `json:"additionalRequestParameters,omitempty"`
	AdditionalProperties        map[string]interface{}
}

type _ClientAuthSettingsCreatableV2OauthClientConfiguration ClientAuthSettingsCreatableV2OauthClientConfiguration

// NewClientAuthSettingsCreatableV2OauthClientConfiguration instantiates a new ClientAuthSettingsCreatableV2OauthClientConfiguration object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsCreatableV2OauthClientConfiguration(grantTypes []ClientAuthSettingsGrantTypeV2) *ClientAuthSettingsCreatableV2OauthClientConfiguration {
	this := ClientAuthSettingsCreatableV2OauthClientConfiguration{}
	this.GrantTypes = grantTypes
	var registrationMethod ClientAuthSettingsRegistrationMethod = CLIENTAUTHSETTINGSREGISTRATIONMETHOD_STATIC
	this.RegistrationMethod = &registrationMethod
	return &this
}

// NewClientAuthSettingsCreatableV2OauthClientConfigurationWithDefaults instantiates a new ClientAuthSettingsCreatableV2OauthClientConfiguration object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsCreatableV2OauthClientConfigurationWithDefaults() *ClientAuthSettingsCreatableV2OauthClientConfiguration {
	this := ClientAuthSettingsCreatableV2OauthClientConfiguration{}
	var registrationMethod ClientAuthSettingsRegistrationMethod = CLIENTAUTHSETTINGSREGISTRATIONMETHOD_STATIC
	this.RegistrationMethod = &registrationMethod
	return &this
}

// GetRegistrationMethod returns the RegistrationMethod field value if set, zero value otherwise.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetRegistrationMethod() ClientAuthSettingsRegistrationMethod {
	if o == nil || IsNil(o.RegistrationMethod) {
		var ret ClientAuthSettingsRegistrationMethod
		return ret
	}
	return *o.RegistrationMethod
}

// GetRegistrationMethodOk returns a tuple with the RegistrationMethod field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetRegistrationMethodOk() (*ClientAuthSettingsRegistrationMethod, bool) {
	if o == nil || IsNil(o.RegistrationMethod) {
		return nil, false
	}
	return o.RegistrationMethod, true
}

// HasRegistrationMethod returns a boolean if a field has been set.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) HasRegistrationMethod() bool {
	if o != nil && !IsNil(o.RegistrationMethod) {
		return true
	}

	return false
}

// SetRegistrationMethod gets a reference to the given ClientAuthSettingsRegistrationMethod and assigns it to the RegistrationMethod field.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetRegistrationMethod(v ClientAuthSettingsRegistrationMethod) {
	o.RegistrationMethod = &v
}

// GetClientCredentials returns the ClientCredentials field value if set, zero value otherwise.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetClientCredentials() ClientAuthSettingsClientCredentialsWriteV2 {
	if o == nil || IsNil(o.ClientCredentials) {
		var ret ClientAuthSettingsClientCredentialsWriteV2
		return ret
	}
	return *o.ClientCredentials
}

// GetClientCredentialsOk returns a tuple with the ClientCredentials field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetClientCredentialsOk() (*ClientAuthSettingsClientCredentialsWriteV2, bool) {
	if o == nil || IsNil(o.ClientCredentials) {
		return nil, false
	}
	return o.ClientCredentials, true
}

// HasClientCredentials returns a boolean if a field has been set.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) HasClientCredentials() bool {
	if o != nil && !IsNil(o.ClientCredentials) {
		return true
	}

	return false
}

// SetClientCredentials gets a reference to the given ClientAuthSettingsClientCredentialsWriteV2 and assigns it to the ClientCredentials field.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetClientCredentials(v ClientAuthSettingsClientCredentialsWriteV2) {
	o.ClientCredentials = &v
}

// GetGrantTypes returns the GrantTypes field value
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetGrantTypes() []ClientAuthSettingsGrantTypeV2 {
	if o == nil {
		var ret []ClientAuthSettingsGrantTypeV2
		return ret
	}

	return o.GrantTypes
}

// GetGrantTypesOk returns a tuple with the GrantTypes field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetGrantTypesOk() ([]ClientAuthSettingsGrantTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.GrantTypes, true
}

// SetGrantTypes sets field value
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetGrantTypes(v []ClientAuthSettingsGrantTypeV2) {
	o.GrantTypes = v
}

// GetScopes returns the Scopes field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetScopes() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Scopes
}

// GetScopesOk returns a tuple with the Scopes field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetScopesOk() ([]string, bool) {
	if o == nil || IsNil(o.Scopes) {
		return nil, false
	}
	return o.Scopes, true
}

// HasScopes returns a boolean if a field has been set.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) HasScopes() bool {
	if o != nil && !IsNil(o.Scopes) {
		return true
	}

	return false
}

// SetScopes gets a reference to the given []string and assigns it to the Scopes field.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetScopes(v []string) {
	o.Scopes = v
}

// GetAdditionalRequestParameters returns the AdditionalRequestParameters field value if set, zero value otherwise.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetAdditionalRequestParameters() ClientAuthSettingsAdditionalRequestParametersV2 {
	if o == nil || IsNil(o.AdditionalRequestParameters) {
		var ret ClientAuthSettingsAdditionalRequestParametersV2
		return ret
	}
	return *o.AdditionalRequestParameters
}

// GetAdditionalRequestParametersOk returns a tuple with the AdditionalRequestParameters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetAdditionalRequestParametersOk() (*ClientAuthSettingsAdditionalRequestParametersV2, bool) {
	if o == nil || IsNil(o.AdditionalRequestParameters) {
		return nil, false
	}
	return o.AdditionalRequestParameters, true
}

// HasAdditionalRequestParameters returns a boolean if a field has been set.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) HasAdditionalRequestParameters() bool {
	if o != nil && !IsNil(o.AdditionalRequestParameters) {
		return true
	}

	return false
}

// SetAdditionalRequestParameters gets a reference to the given ClientAuthSettingsAdditionalRequestParametersV2 and assigns it to the AdditionalRequestParameters field.
func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetAdditionalRequestParameters(v ClientAuthSettingsAdditionalRequestParametersV2) {
	o.AdditionalRequestParameters = &v
}

func (o ClientAuthSettingsCreatableV2OauthClientConfiguration) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsCreatableV2OauthClientConfiguration) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.RegistrationMethod) {
		toSerialize["registrationMethod"] = o.RegistrationMethod
	}
	if !IsNil(o.ClientCredentials) {
		toSerialize["clientCredentials"] = o.ClientCredentials
	}
	toSerialize["grantTypes"] = o.GrantTypes
	if o.Scopes != nil {
		toSerialize["scopes"] = o.Scopes
	}
	if !IsNil(o.AdditionalRequestParameters) {
		toSerialize["additionalRequestParameters"] = o.AdditionalRequestParameters
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"grantTypes",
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

	varClientAuthSettingsCreatableV2OauthClientConfiguration := _ClientAuthSettingsCreatableV2OauthClientConfiguration{}

	err = json.Unmarshal(data, &varClientAuthSettingsCreatableV2OauthClientConfiguration)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsCreatableV2OauthClientConfiguration(varClientAuthSettingsCreatableV2OauthClientConfiguration)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "registrationMethod")
		delete(additionalProperties, "clientCredentials")
		delete(additionalProperties, "grantTypes")
		delete(additionalProperties, "scopes")
		delete(additionalProperties, "additionalRequestParameters")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsCreatableV2OauthClientConfiguration struct {
	value *ClientAuthSettingsCreatableV2OauthClientConfiguration
	isSet bool
}

func (v NullableClientAuthSettingsCreatableV2OauthClientConfiguration) Get() *ClientAuthSettingsCreatableV2OauthClientConfiguration {
	return v.value
}

func (v *NullableClientAuthSettingsCreatableV2OauthClientConfiguration) Set(val *ClientAuthSettingsCreatableV2OauthClientConfiguration) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsCreatableV2OauthClientConfiguration) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsCreatableV2OauthClientConfiguration) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsCreatableV2OauthClientConfiguration(val *ClientAuthSettingsCreatableV2OauthClientConfiguration) *NullableClientAuthSettingsCreatableV2OauthClientConfiguration {
	return &NullableClientAuthSettingsCreatableV2OauthClientConfiguration{value: val, isSet: true}
}

func (v NullableClientAuthSettingsCreatableV2OauthClientConfiguration) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsCreatableV2OauthClientConfiguration) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
