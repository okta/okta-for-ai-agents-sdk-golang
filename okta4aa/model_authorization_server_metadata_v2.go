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

// checks if the AuthorizationServerMetadataV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AuthorizationServerMetadataV2{}

// AuthorizationServerMetadataV2 Metadata about the authorization server. Depending on the authorization server `type`, these properties are auto-detected from the `.well-known/oauth-authorization-server` endpoint (`DISCOVERABLE`), resolved by Okta (`OKTA` and `OIN`), or supplied by an admin (`MANUAL`). Properties marked read-only are always populated by Okta.
type AuthorizationServerMetadataV2 struct {
	// URL of the authorization endpoint
	AuthorizationEndpoint *string `json:"authorizationEndpoint,omitempty"`
	// OAuth 2.0 grant types supported by this authorization server
	GrantTypesSupported []string `json:"grantTypesSupported,omitempty"`
	// Token types supported for identity chaining requested tokens. Only present when Okta detects the metadata.
	IdentityChainingRequestedTokenTypesSupported []string `json:"identityChainingRequestedTokenTypesSupported,omitempty"`
	// The mechanism(s) this authorization server supports for obtaining tokens for resource servers — some combination of `STS` and `IDENTITY_ASSERTION`.
	ProtocolSupported []AuthorizationServerProtocolV2 `json:"protocolSupported,omitempty"`
	// URL of the OAuth 2.0 Dynamic Client Registration endpoint
	RegistrationEndpoint *string `json:"registrationEndpoint,omitempty"`
	// URL of the token endpoint
	TokenEndpoint *string `json:"tokenEndpoint,omitempty"`
	// The client authentication method used when presenting tokens to the authorization server's token endpoint. Valid values are `client_secret_post` and `client_secret_basic`. Defaults to `client_secret_basic`.
	TokenEndpointAuthMethod *string `json:"tokenEndpointAuthMethod,omitempty"`
	// Client authentication methods supported by the token endpoint. Only present when Okta detects the metadata.
	TokenEndpointAuthMethodsSupported []string `json:"tokenEndpointAuthMethodsSupported,omitempty"`
	AdditionalProperties              map[string]interface{}
}

type _AuthorizationServerMetadataV2 AuthorizationServerMetadataV2

// NewAuthorizationServerMetadataV2 instantiates a new AuthorizationServerMetadataV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAuthorizationServerMetadataV2() *AuthorizationServerMetadataV2 {
	this := AuthorizationServerMetadataV2{}
	var tokenEndpointAuthMethod string = "client_secret_basic"
	this.TokenEndpointAuthMethod = &tokenEndpointAuthMethod
	return &this
}

// NewAuthorizationServerMetadataV2WithDefaults instantiates a new AuthorizationServerMetadataV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAuthorizationServerMetadataV2WithDefaults() *AuthorizationServerMetadataV2 {
	this := AuthorizationServerMetadataV2{}
	var tokenEndpointAuthMethod string = "client_secret_basic"
	this.TokenEndpointAuthMethod = &tokenEndpointAuthMethod
	return &this
}

// GetAuthorizationEndpoint returns the AuthorizationEndpoint field value if set, zero value otherwise.
func (o *AuthorizationServerMetadataV2) GetAuthorizationEndpoint() string {
	if o == nil || IsNil(o.AuthorizationEndpoint) {
		var ret string
		return ret
	}
	return *o.AuthorizationEndpoint
}

// GetAuthorizationEndpointOk returns a tuple with the AuthorizationEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AuthorizationServerMetadataV2) GetAuthorizationEndpointOk() (*string, bool) {
	if o == nil || IsNil(o.AuthorizationEndpoint) {
		return nil, false
	}
	return o.AuthorizationEndpoint, true
}

// HasAuthorizationEndpoint returns a boolean if a field has been set.
func (o *AuthorizationServerMetadataV2) HasAuthorizationEndpoint() bool {
	if o != nil && !IsNil(o.AuthorizationEndpoint) {
		return true
	}

	return false
}

// SetAuthorizationEndpoint gets a reference to the given string and assigns it to the AuthorizationEndpoint field.
func (o *AuthorizationServerMetadataV2) SetAuthorizationEndpoint(v string) {
	o.AuthorizationEndpoint = &v
}

// GetGrantTypesSupported returns the GrantTypesSupported field value if set, zero value otherwise.
func (o *AuthorizationServerMetadataV2) GetGrantTypesSupported() []string {
	if o == nil || IsNil(o.GrantTypesSupported) {
		var ret []string
		return ret
	}
	return o.GrantTypesSupported
}

// GetGrantTypesSupportedOk returns a tuple with the GrantTypesSupported field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AuthorizationServerMetadataV2) GetGrantTypesSupportedOk() ([]string, bool) {
	if o == nil || IsNil(o.GrantTypesSupported) {
		return nil, false
	}
	return o.GrantTypesSupported, true
}

// HasGrantTypesSupported returns a boolean if a field has been set.
func (o *AuthorizationServerMetadataV2) HasGrantTypesSupported() bool {
	if o != nil && !IsNil(o.GrantTypesSupported) {
		return true
	}

	return false
}

// SetGrantTypesSupported gets a reference to the given []string and assigns it to the GrantTypesSupported field.
func (o *AuthorizationServerMetadataV2) SetGrantTypesSupported(v []string) {
	o.GrantTypesSupported = v
}

// GetIdentityChainingRequestedTokenTypesSupported returns the IdentityChainingRequestedTokenTypesSupported field value if set, zero value otherwise.
func (o *AuthorizationServerMetadataV2) GetIdentityChainingRequestedTokenTypesSupported() []string {
	if o == nil || IsNil(o.IdentityChainingRequestedTokenTypesSupported) {
		var ret []string
		return ret
	}
	return o.IdentityChainingRequestedTokenTypesSupported
}

// GetIdentityChainingRequestedTokenTypesSupportedOk returns a tuple with the IdentityChainingRequestedTokenTypesSupported field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AuthorizationServerMetadataV2) GetIdentityChainingRequestedTokenTypesSupportedOk() ([]string, bool) {
	if o == nil || IsNil(o.IdentityChainingRequestedTokenTypesSupported) {
		return nil, false
	}
	return o.IdentityChainingRequestedTokenTypesSupported, true
}

// HasIdentityChainingRequestedTokenTypesSupported returns a boolean if a field has been set.
func (o *AuthorizationServerMetadataV2) HasIdentityChainingRequestedTokenTypesSupported() bool {
	if o != nil && !IsNil(o.IdentityChainingRequestedTokenTypesSupported) {
		return true
	}

	return false
}

// SetIdentityChainingRequestedTokenTypesSupported gets a reference to the given []string and assigns it to the IdentityChainingRequestedTokenTypesSupported field.
func (o *AuthorizationServerMetadataV2) SetIdentityChainingRequestedTokenTypesSupported(v []string) {
	o.IdentityChainingRequestedTokenTypesSupported = v
}

// GetProtocolSupported returns the ProtocolSupported field value if set, zero value otherwise.
func (o *AuthorizationServerMetadataV2) GetProtocolSupported() []AuthorizationServerProtocolV2 {
	if o == nil || IsNil(o.ProtocolSupported) {
		var ret []AuthorizationServerProtocolV2
		return ret
	}
	return o.ProtocolSupported
}

// GetProtocolSupportedOk returns a tuple with the ProtocolSupported field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AuthorizationServerMetadataV2) GetProtocolSupportedOk() ([]AuthorizationServerProtocolV2, bool) {
	if o == nil || IsNil(o.ProtocolSupported) {
		return nil, false
	}
	return o.ProtocolSupported, true
}

// HasProtocolSupported returns a boolean if a field has been set.
func (o *AuthorizationServerMetadataV2) HasProtocolSupported() bool {
	if o != nil && !IsNil(o.ProtocolSupported) {
		return true
	}

	return false
}

// SetProtocolSupported gets a reference to the given []AuthorizationServerProtocolV2 and assigns it to the ProtocolSupported field.
func (o *AuthorizationServerMetadataV2) SetProtocolSupported(v []AuthorizationServerProtocolV2) {
	o.ProtocolSupported = v
}

// GetRegistrationEndpoint returns the RegistrationEndpoint field value if set, zero value otherwise.
func (o *AuthorizationServerMetadataV2) GetRegistrationEndpoint() string {
	if o == nil || IsNil(o.RegistrationEndpoint) {
		var ret string
		return ret
	}
	return *o.RegistrationEndpoint
}

// GetRegistrationEndpointOk returns a tuple with the RegistrationEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AuthorizationServerMetadataV2) GetRegistrationEndpointOk() (*string, bool) {
	if o == nil || IsNil(o.RegistrationEndpoint) {
		return nil, false
	}
	return o.RegistrationEndpoint, true
}

// HasRegistrationEndpoint returns a boolean if a field has been set.
func (o *AuthorizationServerMetadataV2) HasRegistrationEndpoint() bool {
	if o != nil && !IsNil(o.RegistrationEndpoint) {
		return true
	}

	return false
}

// SetRegistrationEndpoint gets a reference to the given string and assigns it to the RegistrationEndpoint field.
func (o *AuthorizationServerMetadataV2) SetRegistrationEndpoint(v string) {
	o.RegistrationEndpoint = &v
}

// GetTokenEndpoint returns the TokenEndpoint field value if set, zero value otherwise.
func (o *AuthorizationServerMetadataV2) GetTokenEndpoint() string {
	if o == nil || IsNil(o.TokenEndpoint) {
		var ret string
		return ret
	}
	return *o.TokenEndpoint
}

// GetTokenEndpointOk returns a tuple with the TokenEndpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AuthorizationServerMetadataV2) GetTokenEndpointOk() (*string, bool) {
	if o == nil || IsNil(o.TokenEndpoint) {
		return nil, false
	}
	return o.TokenEndpoint, true
}

// HasTokenEndpoint returns a boolean if a field has been set.
func (o *AuthorizationServerMetadataV2) HasTokenEndpoint() bool {
	if o != nil && !IsNil(o.TokenEndpoint) {
		return true
	}

	return false
}

// SetTokenEndpoint gets a reference to the given string and assigns it to the TokenEndpoint field.
func (o *AuthorizationServerMetadataV2) SetTokenEndpoint(v string) {
	o.TokenEndpoint = &v
}

// GetTokenEndpointAuthMethod returns the TokenEndpointAuthMethod field value if set, zero value otherwise.
func (o *AuthorizationServerMetadataV2) GetTokenEndpointAuthMethod() string {
	if o == nil || IsNil(o.TokenEndpointAuthMethod) {
		var ret string
		return ret
	}
	return *o.TokenEndpointAuthMethod
}

// GetTokenEndpointAuthMethodOk returns a tuple with the TokenEndpointAuthMethod field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AuthorizationServerMetadataV2) GetTokenEndpointAuthMethodOk() (*string, bool) {
	if o == nil || IsNil(o.TokenEndpointAuthMethod) {
		return nil, false
	}
	return o.TokenEndpointAuthMethod, true
}

// HasTokenEndpointAuthMethod returns a boolean if a field has been set.
func (o *AuthorizationServerMetadataV2) HasTokenEndpointAuthMethod() bool {
	if o != nil && !IsNil(o.TokenEndpointAuthMethod) {
		return true
	}

	return false
}

// SetTokenEndpointAuthMethod gets a reference to the given string and assigns it to the TokenEndpointAuthMethod field.
func (o *AuthorizationServerMetadataV2) SetTokenEndpointAuthMethod(v string) {
	o.TokenEndpointAuthMethod = &v
}

// GetTokenEndpointAuthMethodsSupported returns the TokenEndpointAuthMethodsSupported field value if set, zero value otherwise.
func (o *AuthorizationServerMetadataV2) GetTokenEndpointAuthMethodsSupported() []string {
	if o == nil || IsNil(o.TokenEndpointAuthMethodsSupported) {
		var ret []string
		return ret
	}
	return o.TokenEndpointAuthMethodsSupported
}

// GetTokenEndpointAuthMethodsSupportedOk returns a tuple with the TokenEndpointAuthMethodsSupported field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AuthorizationServerMetadataV2) GetTokenEndpointAuthMethodsSupportedOk() ([]string, bool) {
	if o == nil || IsNil(o.TokenEndpointAuthMethodsSupported) {
		return nil, false
	}
	return o.TokenEndpointAuthMethodsSupported, true
}

// HasTokenEndpointAuthMethodsSupported returns a boolean if a field has been set.
func (o *AuthorizationServerMetadataV2) HasTokenEndpointAuthMethodsSupported() bool {
	if o != nil && !IsNil(o.TokenEndpointAuthMethodsSupported) {
		return true
	}

	return false
}

// SetTokenEndpointAuthMethodsSupported gets a reference to the given []string and assigns it to the TokenEndpointAuthMethodsSupported field.
func (o *AuthorizationServerMetadataV2) SetTokenEndpointAuthMethodsSupported(v []string) {
	o.TokenEndpointAuthMethodsSupported = v
}

func (o AuthorizationServerMetadataV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AuthorizationServerMetadataV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AuthorizationEndpoint) {
		toSerialize["authorizationEndpoint"] = o.AuthorizationEndpoint
	}
	if !IsNil(o.GrantTypesSupported) {
		toSerialize["grantTypesSupported"] = o.GrantTypesSupported
	}
	if !IsNil(o.IdentityChainingRequestedTokenTypesSupported) {
		toSerialize["identityChainingRequestedTokenTypesSupported"] = o.IdentityChainingRequestedTokenTypesSupported
	}
	if !IsNil(o.ProtocolSupported) {
		toSerialize["protocolSupported"] = o.ProtocolSupported
	}
	if !IsNil(o.RegistrationEndpoint) {
		toSerialize["registrationEndpoint"] = o.RegistrationEndpoint
	}
	if !IsNil(o.TokenEndpoint) {
		toSerialize["tokenEndpoint"] = o.TokenEndpoint
	}
	if !IsNil(o.TokenEndpointAuthMethod) {
		toSerialize["tokenEndpointAuthMethod"] = o.TokenEndpointAuthMethod
	}
	if !IsNil(o.TokenEndpointAuthMethodsSupported) {
		toSerialize["tokenEndpointAuthMethodsSupported"] = o.TokenEndpointAuthMethodsSupported
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AuthorizationServerMetadataV2) UnmarshalJSON(data []byte) (err error) {
	varAuthorizationServerMetadataV2 := _AuthorizationServerMetadataV2{}

	err = json.Unmarshal(data, &varAuthorizationServerMetadataV2)

	if err != nil {
		return err
	}

	*o = AuthorizationServerMetadataV2(varAuthorizationServerMetadataV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorizationEndpoint")
		delete(additionalProperties, "grantTypesSupported")
		delete(additionalProperties, "identityChainingRequestedTokenTypesSupported")
		delete(additionalProperties, "protocolSupported")
		delete(additionalProperties, "registrationEndpoint")
		delete(additionalProperties, "tokenEndpoint")
		delete(additionalProperties, "tokenEndpointAuthMethod")
		delete(additionalProperties, "tokenEndpointAuthMethodsSupported")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAuthorizationServerMetadataV2 struct {
	value *AuthorizationServerMetadataV2
	isSet bool
}

func (v NullableAuthorizationServerMetadataV2) Get() *AuthorizationServerMetadataV2 {
	return v.value
}

func (v *NullableAuthorizationServerMetadataV2) Set(val *AuthorizationServerMetadataV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAuthorizationServerMetadataV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAuthorizationServerMetadataV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAuthorizationServerMetadataV2(val *AuthorizationServerMetadataV2) *NullableAuthorizationServerMetadataV2 {
	return &NullableAuthorizationServerMetadataV2{value: val, isSet: true}
}

func (v NullableAuthorizationServerMetadataV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAuthorizationServerMetadataV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
