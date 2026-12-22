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

// checks if the MCPServerDiscoveryCredentialClientAuthInputV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerDiscoveryCredentialClientAuthInputV2{}

// MCPServerDiscoveryCredentialClientAuthInputV2 Brokered Consent credential. Okta uses the OAuth client identified by `clientAuthSettingsOrn` to acquire a resource-AS access token. Scopes are derived from the client's configured grant and are not specified per-request.
type MCPServerDiscoveryCredentialClientAuthInputV2 struct {
	// Authentication type discriminator
	AuthType string `json:"authType"`
	// ORN of the `ClientAuthSettings` supplying the OAuth client used at both discovery and runtime.
	ClientAuthSettingsOrn string `json:"clientAuthSettingsOrn"`
	AdditionalProperties  map[string]interface{}
}

type _MCPServerDiscoveryCredentialClientAuthInputV2 MCPServerDiscoveryCredentialClientAuthInputV2

// NewMCPServerDiscoveryCredentialClientAuthInputV2 instantiates a new MCPServerDiscoveryCredentialClientAuthInputV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerDiscoveryCredentialClientAuthInputV2(authType string, clientAuthSettingsOrn string) *MCPServerDiscoveryCredentialClientAuthInputV2 {
	this := MCPServerDiscoveryCredentialClientAuthInputV2{}
	this.AuthType = authType
	this.ClientAuthSettingsOrn = clientAuthSettingsOrn
	return &this
}

// NewMCPServerDiscoveryCredentialClientAuthInputV2WithDefaults instantiates a new MCPServerDiscoveryCredentialClientAuthInputV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerDiscoveryCredentialClientAuthInputV2WithDefaults() *MCPServerDiscoveryCredentialClientAuthInputV2 {
	this := MCPServerDiscoveryCredentialClientAuthInputV2{}
	return &this
}

// GetAuthType returns the AuthType field value
func (o *MCPServerDiscoveryCredentialClientAuthInputV2) GetAuthType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AuthType
}

// GetAuthTypeOk returns a tuple with the AuthType field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveryCredentialClientAuthInputV2) GetAuthTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthType, true
}

// SetAuthType sets field value
func (o *MCPServerDiscoveryCredentialClientAuthInputV2) SetAuthType(v string) {
	o.AuthType = v
}

// GetClientAuthSettingsOrn returns the ClientAuthSettingsOrn field value
func (o *MCPServerDiscoveryCredentialClientAuthInputV2) GetClientAuthSettingsOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ClientAuthSettingsOrn
}

// GetClientAuthSettingsOrnOk returns a tuple with the ClientAuthSettingsOrn field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveryCredentialClientAuthInputV2) GetClientAuthSettingsOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClientAuthSettingsOrn, true
}

// SetClientAuthSettingsOrn sets field value
func (o *MCPServerDiscoveryCredentialClientAuthInputV2) SetClientAuthSettingsOrn(v string) {
	o.ClientAuthSettingsOrn = v
}

func (o MCPServerDiscoveryCredentialClientAuthInputV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerDiscoveryCredentialClientAuthInputV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["authType"] = o.AuthType
	toSerialize["clientAuthSettingsOrn"] = o.ClientAuthSettingsOrn

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerDiscoveryCredentialClientAuthInputV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"authType",
		"clientAuthSettingsOrn",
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

	varMCPServerDiscoveryCredentialClientAuthInputV2 := _MCPServerDiscoveryCredentialClientAuthInputV2{}

	err = json.Unmarshal(data, &varMCPServerDiscoveryCredentialClientAuthInputV2)

	if err != nil {
		return err
	}

	*o = MCPServerDiscoveryCredentialClientAuthInputV2(varMCPServerDiscoveryCredentialClientAuthInputV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authType")
		delete(additionalProperties, "clientAuthSettingsOrn")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerDiscoveryCredentialClientAuthInputV2 struct {
	value *MCPServerDiscoveryCredentialClientAuthInputV2
	isSet bool
}

func (v NullableMCPServerDiscoveryCredentialClientAuthInputV2) Get() *MCPServerDiscoveryCredentialClientAuthInputV2 {
	return v.value
}

func (v *NullableMCPServerDiscoveryCredentialClientAuthInputV2) Set(val *MCPServerDiscoveryCredentialClientAuthInputV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerDiscoveryCredentialClientAuthInputV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerDiscoveryCredentialClientAuthInputV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerDiscoveryCredentialClientAuthInputV2(val *MCPServerDiscoveryCredentialClientAuthInputV2) *NullableMCPServerDiscoveryCredentialClientAuthInputV2 {
	return &NullableMCPServerDiscoveryCredentialClientAuthInputV2{value: val, isSet: true}
}

func (v NullableMCPServerDiscoveryCredentialClientAuthInputV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerDiscoveryCredentialClientAuthInputV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
