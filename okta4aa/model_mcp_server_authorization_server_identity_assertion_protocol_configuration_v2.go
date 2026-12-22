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

// checks if the MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{}

// MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 Configuration of the `IDENTITY_ASSERTION` protocol (cross-app access) for this authorization server on this MCP server
type MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 struct {
	// Whether `IDENTITY_ASSERTION` is enabled for this authorization server on this MCP server
	Enabled *bool `json:"enabled,omitempty"`
	// Identifier of the tenant at the authorization server for this MCP server (for example, a Slack workspace ID). When set, Okta emits it as the `aud_tenant` claim in the ID-JAG token minted for this MCP server. It's set per link, so MCP servers that share an authorization server can use different tenants. Only accepted for an external authorization server. Not returned when unset.
	TenantId             *string `json:"tenantId,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2

// NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 instantiates a new MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2() *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	this := MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{}
	return &this
}

// NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults instantiates a new MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults() *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	this := MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{}
	return &this
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetEnabled() bool {
	if o == nil || IsNil(o.Enabled) {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.Enabled) {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) HasEnabled() bool {
	if o != nil && !IsNil(o.Enabled) {
		return true
	}

	return false
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetTenantId returns the TenantId field value if set, zero value otherwise.
func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetTenantId() string {
	if o == nil || IsNil(o.TenantId) {
		var ret string
		return ret
	}
	return *o.TenantId
}

// GetTenantIdOk returns a tuple with the TenantId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetTenantIdOk() (*string, bool) {
	if o == nil || IsNil(o.TenantId) {
		return nil, false
	}
	return o.TenantId, true
}

// HasTenantId returns a boolean if a field has been set.
func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) HasTenantId() bool {
	if o != nil && !IsNil(o.TenantId) {
		return true
	}

	return false
}

// SetTenantId gets a reference to the given string and assigns it to the TenantId field.
func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetTenantId(v string) {
	o.TenantId = &v
}

func (o MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Enabled) {
		toSerialize["enabled"] = o.Enabled
	}
	if !IsNil(o.TenantId) {
		toSerialize["tenantId"] = o.TenantId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) UnmarshalJSON(data []byte) (err error) {
	varMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 := _MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{}

	err = json.Unmarshal(data, &varMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2)

	if err != nil {
		return err
	}

	*o = MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2(varMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "enabled")
		delete(additionalProperties, "tenantId")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 struct {
	value *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2
	isSet bool
}

func (v NullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) Get() *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	return v.value
}

func (v *NullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) Set(val *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2(val *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) *NullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	return &NullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{value: val, isSet: true}
}

func (v NullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
