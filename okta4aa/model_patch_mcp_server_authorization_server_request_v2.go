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

// checks if the PatchMCPServerAuthorizationServerRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PatchMCPServerAuthorizationServerRequestV2{}

// PatchMCPServerAuthorizationServerRequestV2 JSON Merge Patch for the link between an MCP server and an authorization server
type PatchMCPServerAuthorizationServerRequestV2 struct {
	ProtocolConfigurations *PatchMCPServerAuthorizationServerProtocolConfigurationsV2 `json:"protocolConfigurations,omitempty"`
}

// NewPatchMCPServerAuthorizationServerRequestV2 instantiates a new PatchMCPServerAuthorizationServerRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPatchMCPServerAuthorizationServerRequestV2() *PatchMCPServerAuthorizationServerRequestV2 {
	this := PatchMCPServerAuthorizationServerRequestV2{}
	return &this
}

// NewPatchMCPServerAuthorizationServerRequestV2WithDefaults instantiates a new PatchMCPServerAuthorizationServerRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPatchMCPServerAuthorizationServerRequestV2WithDefaults() *PatchMCPServerAuthorizationServerRequestV2 {
	this := PatchMCPServerAuthorizationServerRequestV2{}
	return &this
}

// GetProtocolConfigurations returns the ProtocolConfigurations field value if set, zero value otherwise.
func (o *PatchMCPServerAuthorizationServerRequestV2) GetProtocolConfigurations() PatchMCPServerAuthorizationServerProtocolConfigurationsV2 {
	if o == nil || IsNil(o.ProtocolConfigurations) {
		var ret PatchMCPServerAuthorizationServerProtocolConfigurationsV2
		return ret
	}
	return *o.ProtocolConfigurations
}

// GetProtocolConfigurationsOk returns a tuple with the ProtocolConfigurations field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchMCPServerAuthorizationServerRequestV2) GetProtocolConfigurationsOk() (*PatchMCPServerAuthorizationServerProtocolConfigurationsV2, bool) {
	if o == nil || IsNil(o.ProtocolConfigurations) {
		return nil, false
	}
	return o.ProtocolConfigurations, true
}

// HasProtocolConfigurations returns a boolean if a field has been set.
func (o *PatchMCPServerAuthorizationServerRequestV2) HasProtocolConfigurations() bool {
	if o != nil && !IsNil(o.ProtocolConfigurations) {
		return true
	}

	return false
}

// SetProtocolConfigurations gets a reference to the given PatchMCPServerAuthorizationServerProtocolConfigurationsV2 and assigns it to the ProtocolConfigurations field.
func (o *PatchMCPServerAuthorizationServerRequestV2) SetProtocolConfigurations(v PatchMCPServerAuthorizationServerProtocolConfigurationsV2) {
	o.ProtocolConfigurations = &v
}

func (o PatchMCPServerAuthorizationServerRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PatchMCPServerAuthorizationServerRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ProtocolConfigurations) {
		toSerialize["protocolConfigurations"] = o.ProtocolConfigurations
	}
	return toSerialize, nil
}

type NullablePatchMCPServerAuthorizationServerRequestV2 struct {
	value *PatchMCPServerAuthorizationServerRequestV2
	isSet bool
}

func (v NullablePatchMCPServerAuthorizationServerRequestV2) Get() *PatchMCPServerAuthorizationServerRequestV2 {
	return v.value
}

func (v *NullablePatchMCPServerAuthorizationServerRequestV2) Set(val *PatchMCPServerAuthorizationServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchMCPServerAuthorizationServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchMCPServerAuthorizationServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchMCPServerAuthorizationServerRequestV2(val *PatchMCPServerAuthorizationServerRequestV2) *NullablePatchMCPServerAuthorizationServerRequestV2 {
	return &NullablePatchMCPServerAuthorizationServerRequestV2{value: val, isSet: true}
}

func (v NullablePatchMCPServerAuthorizationServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchMCPServerAuthorizationServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
