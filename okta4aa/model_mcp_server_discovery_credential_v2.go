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

// checks if the MCPServerDiscoveryCredentialV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerDiscoveryCredentialV2{}

// MCPServerDiscoveryCredentialV2 The credential context that produced this discovery. Immutable — create a new discovery to change the auth type or client.
type MCPServerDiscoveryCredentialV2 struct {
	// Authentication type used for discovery
	AuthType string `json:"authType"`
	// ID of the `ClientAuthSettings` that supplied the credential. Present when the authorization server is external and Okta holds a client registration there.
	ClientAuthSettingsId *string `json:"clientAuthSettingsId,omitempty"`
	// ID of the `TokenRequestSettings` that supplied the credential. Present when the authorization server is an Okta authorization server.
	TokenRequestSettingsId *string `json:"tokenRequestSettingsId,omitempty"`
	AdditionalProperties   map[string]interface{}
}

type _MCPServerDiscoveryCredentialV2 MCPServerDiscoveryCredentialV2

// NewMCPServerDiscoveryCredentialV2 instantiates a new MCPServerDiscoveryCredentialV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerDiscoveryCredentialV2(authType string) *MCPServerDiscoveryCredentialV2 {
	this := MCPServerDiscoveryCredentialV2{}
	this.AuthType = authType
	return &this
}

// NewMCPServerDiscoveryCredentialV2WithDefaults instantiates a new MCPServerDiscoveryCredentialV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerDiscoveryCredentialV2WithDefaults() *MCPServerDiscoveryCredentialV2 {
	this := MCPServerDiscoveryCredentialV2{}
	return &this
}

// GetAuthType returns the AuthType field value
func (o *MCPServerDiscoveryCredentialV2) GetAuthType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AuthType
}

// GetAuthTypeOk returns a tuple with the AuthType field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveryCredentialV2) GetAuthTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthType, true
}

// SetAuthType sets field value
func (o *MCPServerDiscoveryCredentialV2) SetAuthType(v string) {
	o.AuthType = v
}

// GetClientAuthSettingsId returns the ClientAuthSettingsId field value if set, zero value otherwise.
func (o *MCPServerDiscoveryCredentialV2) GetClientAuthSettingsId() string {
	if o == nil || IsNil(o.ClientAuthSettingsId) {
		var ret string
		return ret
	}
	return *o.ClientAuthSettingsId
}

// GetClientAuthSettingsIdOk returns a tuple with the ClientAuthSettingsId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveryCredentialV2) GetClientAuthSettingsIdOk() (*string, bool) {
	if o == nil || IsNil(o.ClientAuthSettingsId) {
		return nil, false
	}
	return o.ClientAuthSettingsId, true
}

// HasClientAuthSettingsId returns a boolean if a field has been set.
func (o *MCPServerDiscoveryCredentialV2) HasClientAuthSettingsId() bool {
	if o != nil && !IsNil(o.ClientAuthSettingsId) {
		return true
	}

	return false
}

// SetClientAuthSettingsId gets a reference to the given string and assigns it to the ClientAuthSettingsId field.
func (o *MCPServerDiscoveryCredentialV2) SetClientAuthSettingsId(v string) {
	o.ClientAuthSettingsId = &v
}

// GetTokenRequestSettingsId returns the TokenRequestSettingsId field value if set, zero value otherwise.
func (o *MCPServerDiscoveryCredentialV2) GetTokenRequestSettingsId() string {
	if o == nil || IsNil(o.TokenRequestSettingsId) {
		var ret string
		return ret
	}
	return *o.TokenRequestSettingsId
}

// GetTokenRequestSettingsIdOk returns a tuple with the TokenRequestSettingsId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveryCredentialV2) GetTokenRequestSettingsIdOk() (*string, bool) {
	if o == nil || IsNil(o.TokenRequestSettingsId) {
		return nil, false
	}
	return o.TokenRequestSettingsId, true
}

// HasTokenRequestSettingsId returns a boolean if a field has been set.
func (o *MCPServerDiscoveryCredentialV2) HasTokenRequestSettingsId() bool {
	if o != nil && !IsNil(o.TokenRequestSettingsId) {
		return true
	}

	return false
}

// SetTokenRequestSettingsId gets a reference to the given string and assigns it to the TokenRequestSettingsId field.
func (o *MCPServerDiscoveryCredentialV2) SetTokenRequestSettingsId(v string) {
	o.TokenRequestSettingsId = &v
}

func (o MCPServerDiscoveryCredentialV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerDiscoveryCredentialV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.AuthType) {
		toSerialize["authType"] = o.AuthType
	}
	if !IsNil(o.ClientAuthSettingsId) {
		toSerialize["clientAuthSettingsId"] = o.ClientAuthSettingsId
	}
	if !IsNil(o.TokenRequestSettingsId) {
		toSerialize["tokenRequestSettingsId"] = o.TokenRequestSettingsId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerDiscoveryCredentialV2) UnmarshalJSON(data []byte) (err error) {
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

	varMCPServerDiscoveryCredentialV2 := _MCPServerDiscoveryCredentialV2{}

	err = json.Unmarshal(data, &varMCPServerDiscoveryCredentialV2)

	if err != nil {
		return err
	}

	*o = MCPServerDiscoveryCredentialV2(varMCPServerDiscoveryCredentialV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authType")
		delete(additionalProperties, "clientAuthSettingsId")
		delete(additionalProperties, "tokenRequestSettingsId")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerDiscoveryCredentialV2 struct {
	value *MCPServerDiscoveryCredentialV2
	isSet bool
}

func (v NullableMCPServerDiscoveryCredentialV2) Get() *MCPServerDiscoveryCredentialV2 {
	return v.value
}

func (v *NullableMCPServerDiscoveryCredentialV2) Set(val *MCPServerDiscoveryCredentialV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerDiscoveryCredentialV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerDiscoveryCredentialV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerDiscoveryCredentialV2(val *MCPServerDiscoveryCredentialV2) *NullableMCPServerDiscoveryCredentialV2 {
	return &NullableMCPServerDiscoveryCredentialV2{value: val, isSet: true}
}

func (v NullableMCPServerDiscoveryCredentialV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerDiscoveryCredentialV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
