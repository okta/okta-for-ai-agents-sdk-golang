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

// checks if the MCPServerDiscoveryCredentialIdentityAssertionInputV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerDiscoveryCredentialIdentityAssertionInputV2{}

// MCPServerDiscoveryCredentialIdentityAssertionInputV2 XAA credential. Okta obtains an access token from the MCP server's authorization server, and the settings you name supply both the authorization server and the scopes to request. Supply exactly one of `clientAuthSettingsOrn` or `tokenRequestSettingsOrn`.
type MCPServerDiscoveryCredentialIdentityAssertionInputV2 struct {
	// Authentication type discriminator
	AuthType string `json:"authType"`
	// ORN of the `ClientAuthSettings` to use when the MCP server is protected by an external authorization server where Okta holds a client registration. Supply this or `tokenRequestSettingsOrn`, not both.
	ClientAuthSettingsOrn *string `json:"clientAuthSettingsOrn,omitempty"`
	// ORN of the `TokenRequestSettings` to use when the MCP server is protected by an Okta authorization server. Supply this or `clientAuthSettingsOrn`, not both.
	TokenRequestSettingsOrn *string `json:"tokenRequestSettingsOrn,omitempty"`
	AdditionalProperties    map[string]interface{}
}

type _MCPServerDiscoveryCredentialIdentityAssertionInputV2 MCPServerDiscoveryCredentialIdentityAssertionInputV2

// NewMCPServerDiscoveryCredentialIdentityAssertionInputV2 instantiates a new MCPServerDiscoveryCredentialIdentityAssertionInputV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerDiscoveryCredentialIdentityAssertionInputV2(authType string) *MCPServerDiscoveryCredentialIdentityAssertionInputV2 {
	this := MCPServerDiscoveryCredentialIdentityAssertionInputV2{}
	this.AuthType = authType
	return &this
}

// NewMCPServerDiscoveryCredentialIdentityAssertionInputV2WithDefaults instantiates a new MCPServerDiscoveryCredentialIdentityAssertionInputV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerDiscoveryCredentialIdentityAssertionInputV2WithDefaults() *MCPServerDiscoveryCredentialIdentityAssertionInputV2 {
	this := MCPServerDiscoveryCredentialIdentityAssertionInputV2{}
	return &this
}

// GetAuthType returns the AuthType field value
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) GetAuthType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AuthType
}

// GetAuthTypeOk returns a tuple with the AuthType field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) GetAuthTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthType, true
}

// SetAuthType sets field value
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) SetAuthType(v string) {
	o.AuthType = v
}

// GetClientAuthSettingsOrn returns the ClientAuthSettingsOrn field value if set, zero value otherwise.
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) GetClientAuthSettingsOrn() string {
	if o == nil || IsNil(o.ClientAuthSettingsOrn) {
		var ret string
		return ret
	}
	return *o.ClientAuthSettingsOrn
}

// GetClientAuthSettingsOrnOk returns a tuple with the ClientAuthSettingsOrn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) GetClientAuthSettingsOrnOk() (*string, bool) {
	if o == nil || IsNil(o.ClientAuthSettingsOrn) {
		return nil, false
	}
	return o.ClientAuthSettingsOrn, true
}

// HasClientAuthSettingsOrn returns a boolean if a field has been set.
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) HasClientAuthSettingsOrn() bool {
	if o != nil && !IsNil(o.ClientAuthSettingsOrn) {
		return true
	}

	return false
}

// SetClientAuthSettingsOrn gets a reference to the given string and assigns it to the ClientAuthSettingsOrn field.
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) SetClientAuthSettingsOrn(v string) {
	o.ClientAuthSettingsOrn = &v
}

// GetTokenRequestSettingsOrn returns the TokenRequestSettingsOrn field value if set, zero value otherwise.
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) GetTokenRequestSettingsOrn() string {
	if o == nil || IsNil(o.TokenRequestSettingsOrn) {
		var ret string
		return ret
	}
	return *o.TokenRequestSettingsOrn
}

// GetTokenRequestSettingsOrnOk returns a tuple with the TokenRequestSettingsOrn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) GetTokenRequestSettingsOrnOk() (*string, bool) {
	if o == nil || IsNil(o.TokenRequestSettingsOrn) {
		return nil, false
	}
	return o.TokenRequestSettingsOrn, true
}

// HasTokenRequestSettingsOrn returns a boolean if a field has been set.
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) HasTokenRequestSettingsOrn() bool {
	if o != nil && !IsNil(o.TokenRequestSettingsOrn) {
		return true
	}

	return false
}

// SetTokenRequestSettingsOrn gets a reference to the given string and assigns it to the TokenRequestSettingsOrn field.
func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) SetTokenRequestSettingsOrn(v string) {
	o.TokenRequestSettingsOrn = &v
}

func (o MCPServerDiscoveryCredentialIdentityAssertionInputV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerDiscoveryCredentialIdentityAssertionInputV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["authType"] = o.AuthType
	if !IsNil(o.ClientAuthSettingsOrn) {
		toSerialize["clientAuthSettingsOrn"] = o.ClientAuthSettingsOrn
	}
	if !IsNil(o.TokenRequestSettingsOrn) {
		toSerialize["tokenRequestSettingsOrn"] = o.TokenRequestSettingsOrn
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerDiscoveryCredentialIdentityAssertionInputV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"authType",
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

	varMCPServerDiscoveryCredentialIdentityAssertionInputV2 := _MCPServerDiscoveryCredentialIdentityAssertionInputV2{}

	err = json.Unmarshal(data, &varMCPServerDiscoveryCredentialIdentityAssertionInputV2)

	if err != nil {
		return err
	}

	*o = MCPServerDiscoveryCredentialIdentityAssertionInputV2(varMCPServerDiscoveryCredentialIdentityAssertionInputV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authType")
		delete(additionalProperties, "clientAuthSettingsOrn")
		delete(additionalProperties, "tokenRequestSettingsOrn")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerDiscoveryCredentialIdentityAssertionInputV2 struct {
	value *MCPServerDiscoveryCredentialIdentityAssertionInputV2
	isSet bool
}

func (v NullableMCPServerDiscoveryCredentialIdentityAssertionInputV2) Get() *MCPServerDiscoveryCredentialIdentityAssertionInputV2 {
	return v.value
}

func (v *NullableMCPServerDiscoveryCredentialIdentityAssertionInputV2) Set(val *MCPServerDiscoveryCredentialIdentityAssertionInputV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerDiscoveryCredentialIdentityAssertionInputV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerDiscoveryCredentialIdentityAssertionInputV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerDiscoveryCredentialIdentityAssertionInputV2(val *MCPServerDiscoveryCredentialIdentityAssertionInputV2) *NullableMCPServerDiscoveryCredentialIdentityAssertionInputV2 {
	return &NullableMCPServerDiscoveryCredentialIdentityAssertionInputV2{value: val, isSet: true}
}

func (v NullableMCPServerDiscoveryCredentialIdentityAssertionInputV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerDiscoveryCredentialIdentityAssertionInputV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
