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

// checks if the PatchMCPServerAuthorizationServerProtocolConfigurationsV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PatchMCPServerAuthorizationServerProtocolConfigurationsV2{}

// PatchMCPServerAuthorizationServerProtocolConfigurationsV2 Protocol configurations to update. Omitted protocols are unchanged.
type PatchMCPServerAuthorizationServerProtocolConfigurationsV2 struct {
	IdentityAssertion *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 `json:"identityAssertion,omitempty"`
	Sts               *MCPServerAuthorizationServerStsProtocolConfigurationV2                    `json:"sts,omitempty"`
}

// NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2 instantiates a new PatchMCPServerAuthorizationServerProtocolConfigurationsV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2() *PatchMCPServerAuthorizationServerProtocolConfigurationsV2 {
	this := PatchMCPServerAuthorizationServerProtocolConfigurationsV2{}
	return &this
}

// NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults instantiates a new PatchMCPServerAuthorizationServerProtocolConfigurationsV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults() *PatchMCPServerAuthorizationServerProtocolConfigurationsV2 {
	this := PatchMCPServerAuthorizationServerProtocolConfigurationsV2{}
	return &this
}

// GetIdentityAssertion returns the IdentityAssertion field value if set, zero value otherwise.
func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) GetIdentityAssertion() PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	if o == nil || IsNil(o.IdentityAssertion) {
		var ret PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2
		return ret
	}
	return *o.IdentityAssertion
}

// GetIdentityAssertionOk returns a tuple with the IdentityAssertion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) GetIdentityAssertionOk() (*PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2, bool) {
	if o == nil || IsNil(o.IdentityAssertion) {
		return nil, false
	}
	return o.IdentityAssertion, true
}

// HasIdentityAssertion returns a boolean if a field has been set.
func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) HasIdentityAssertion() bool {
	if o != nil && !IsNil(o.IdentityAssertion) {
		return true
	}

	return false
}

// SetIdentityAssertion gets a reference to the given PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 and assigns it to the IdentityAssertion field.
func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) SetIdentityAssertion(v PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) {
	o.IdentityAssertion = &v
}

// GetSts returns the Sts field value if set, zero value otherwise.
func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) GetSts() MCPServerAuthorizationServerStsProtocolConfigurationV2 {
	if o == nil || IsNil(o.Sts) {
		var ret MCPServerAuthorizationServerStsProtocolConfigurationV2
		return ret
	}
	return *o.Sts
}

// GetStsOk returns a tuple with the Sts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) GetStsOk() (*MCPServerAuthorizationServerStsProtocolConfigurationV2, bool) {
	if o == nil || IsNil(o.Sts) {
		return nil, false
	}
	return o.Sts, true
}

// HasSts returns a boolean if a field has been set.
func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) HasSts() bool {
	if o != nil && !IsNil(o.Sts) {
		return true
	}

	return false
}

// SetSts gets a reference to the given MCPServerAuthorizationServerStsProtocolConfigurationV2 and assigns it to the Sts field.
func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) SetSts(v MCPServerAuthorizationServerStsProtocolConfigurationV2) {
	o.Sts = &v
}

func (o PatchMCPServerAuthorizationServerProtocolConfigurationsV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PatchMCPServerAuthorizationServerProtocolConfigurationsV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.IdentityAssertion) {
		toSerialize["identityAssertion"] = o.IdentityAssertion
	}
	if !IsNil(o.Sts) {
		toSerialize["sts"] = o.Sts
	}
	return toSerialize, nil
}

type NullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2 struct {
	value *PatchMCPServerAuthorizationServerProtocolConfigurationsV2
	isSet bool
}

func (v NullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2) Get() *PatchMCPServerAuthorizationServerProtocolConfigurationsV2 {
	return v.value
}

func (v *NullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2) Set(val *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2(val *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) *NullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2 {
	return &NullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2{value: val, isSet: true}
}

func (v NullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
