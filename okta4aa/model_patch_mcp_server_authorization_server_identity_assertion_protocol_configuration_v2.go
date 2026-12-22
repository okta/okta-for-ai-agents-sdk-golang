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

// checks if the PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{}

// PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 `IDENTITY_ASSERTION` protocol configuration to update. Omitted properties are unchanged.
type PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 struct {
	// Whether `IDENTITY_ASSERTION` is enabled for this authorization server on this MCP server
	Enabled *bool `json:"enabled,omitempty"`
	// Identifier of the tenant at the authorization server for this MCP server, emitted as the `aud_tenant` claim in the ID-JAG token. Only accepted for an external authorization server. Use `null` to clear it.
	TenantId NullableString `json:"tenantId,omitempty"`
}

// NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 instantiates a new PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2() *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	this := PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{}
	return &this
}

// NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults instantiates a new PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults() *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	this := PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{}
	return &this
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetEnabled() bool {
	if o == nil || IsNil(o.Enabled) {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.Enabled) {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) HasEnabled() bool {
	if o != nil && !IsNil(o.Enabled) {
		return true
	}

	return false
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetTenantId returns the TenantId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetTenantId() string {
	if o == nil || IsNil(o.TenantId.Get()) {
		var ret string
		return ret
	}
	return *o.TenantId.Get()
}

// GetTenantIdOk returns a tuple with the TenantId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetTenantIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.TenantId.Get(), o.TenantId.IsSet()
}

// HasTenantId returns a boolean if a field has been set.
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) HasTenantId() bool {
	if o != nil && o.TenantId.IsSet() {
		return true
	}

	return false
}

// SetTenantId gets a reference to the given NullableString and assigns it to the TenantId field.
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetTenantId(v string) {
	o.TenantId.Set(&v)
}

// SetTenantIdNil sets the value for TenantId to be an explicit nil
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetTenantIdNil() {
	o.TenantId.Set(nil)
}

// UnsetTenantId ensures that no value is present for TenantId, not even an explicit nil
func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) UnsetTenantId() {
	o.TenantId.Unset()
}

func (o PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Enabled) {
		toSerialize["enabled"] = o.Enabled
	}
	if o.TenantId.IsSet() {
		toSerialize["tenantId"] = o.TenantId.Get()
	}
	return toSerialize, nil
}

type NullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 struct {
	value *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2
	isSet bool
}

func (v NullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) Get() *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	return v.value
}

func (v *NullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) Set(val *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2(val *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) *NullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	return &NullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{value: val, isSet: true}
}

func (v NullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
