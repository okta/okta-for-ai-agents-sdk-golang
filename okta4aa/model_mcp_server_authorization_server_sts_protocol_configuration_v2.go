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

// checks if the MCPServerAuthorizationServerStsProtocolConfigurationV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerAuthorizationServerStsProtocolConfigurationV2{}

// MCPServerAuthorizationServerStsProtocolConfigurationV2 Configuration of the `STS` protocol for this authorization server on this MCP server
type MCPServerAuthorizationServerStsProtocolConfigurationV2 struct {
	// Whether `STS` is enabled for this authorization server on this MCP server
	Enabled              *bool `json:"enabled,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _MCPServerAuthorizationServerStsProtocolConfigurationV2 MCPServerAuthorizationServerStsProtocolConfigurationV2

// NewMCPServerAuthorizationServerStsProtocolConfigurationV2 instantiates a new MCPServerAuthorizationServerStsProtocolConfigurationV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerAuthorizationServerStsProtocolConfigurationV2() *MCPServerAuthorizationServerStsProtocolConfigurationV2 {
	this := MCPServerAuthorizationServerStsProtocolConfigurationV2{}
	return &this
}

// NewMCPServerAuthorizationServerStsProtocolConfigurationV2WithDefaults instantiates a new MCPServerAuthorizationServerStsProtocolConfigurationV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerAuthorizationServerStsProtocolConfigurationV2WithDefaults() *MCPServerAuthorizationServerStsProtocolConfigurationV2 {
	this := MCPServerAuthorizationServerStsProtocolConfigurationV2{}
	return &this
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *MCPServerAuthorizationServerStsProtocolConfigurationV2) GetEnabled() bool {
	if o == nil || IsNil(o.Enabled) {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerAuthorizationServerStsProtocolConfigurationV2) GetEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.Enabled) {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *MCPServerAuthorizationServerStsProtocolConfigurationV2) HasEnabled() bool {
	if o != nil && !IsNil(o.Enabled) {
		return true
	}

	return false
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *MCPServerAuthorizationServerStsProtocolConfigurationV2) SetEnabled(v bool) {
	o.Enabled = &v
}

func (o MCPServerAuthorizationServerStsProtocolConfigurationV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerAuthorizationServerStsProtocolConfigurationV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Enabled) {
		toSerialize["enabled"] = o.Enabled
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerAuthorizationServerStsProtocolConfigurationV2) UnmarshalJSON(data []byte) (err error) {
	varMCPServerAuthorizationServerStsProtocolConfigurationV2 := _MCPServerAuthorizationServerStsProtocolConfigurationV2{}

	err = json.Unmarshal(data, &varMCPServerAuthorizationServerStsProtocolConfigurationV2)

	if err != nil {
		return err
	}

	*o = MCPServerAuthorizationServerStsProtocolConfigurationV2(varMCPServerAuthorizationServerStsProtocolConfigurationV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "enabled")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerAuthorizationServerStsProtocolConfigurationV2 struct {
	value *MCPServerAuthorizationServerStsProtocolConfigurationV2
	isSet bool
}

func (v NullableMCPServerAuthorizationServerStsProtocolConfigurationV2) Get() *MCPServerAuthorizationServerStsProtocolConfigurationV2 {
	return v.value
}

func (v *NullableMCPServerAuthorizationServerStsProtocolConfigurationV2) Set(val *MCPServerAuthorizationServerStsProtocolConfigurationV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerAuthorizationServerStsProtocolConfigurationV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerAuthorizationServerStsProtocolConfigurationV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerAuthorizationServerStsProtocolConfigurationV2(val *MCPServerAuthorizationServerStsProtocolConfigurationV2) *NullableMCPServerAuthorizationServerStsProtocolConfigurationV2 {
	return &NullableMCPServerAuthorizationServerStsProtocolConfigurationV2{value: val, isSet: true}
}

func (v NullableMCPServerAuthorizationServerStsProtocolConfigurationV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerAuthorizationServerStsProtocolConfigurationV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
