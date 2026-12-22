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

// checks if the MCPServerAuthorizationServerProtocolConfigurationsV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerAuthorizationServerProtocolConfigurationsV2{}

// MCPServerAuthorizationServerProtocolConfigurationsV2 Admin-controlled configuration of each protocol for this authorization server on this MCP server. `sts` configures the `STS` protocol and `identityAssertion` configures the `IDENTITY_ASSERTION` protocol in the authorization server's `metadata.protocolSupported`. Both are always returned.
type MCPServerAuthorizationServerProtocolConfigurationsV2 struct {
	IdentityAssertion    *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 `json:"identityAssertion,omitempty"`
	Sts                  *MCPServerAuthorizationServerStsProtocolConfigurationV2               `json:"sts,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _MCPServerAuthorizationServerProtocolConfigurationsV2 MCPServerAuthorizationServerProtocolConfigurationsV2

// NewMCPServerAuthorizationServerProtocolConfigurationsV2 instantiates a new MCPServerAuthorizationServerProtocolConfigurationsV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerAuthorizationServerProtocolConfigurationsV2() *MCPServerAuthorizationServerProtocolConfigurationsV2 {
	this := MCPServerAuthorizationServerProtocolConfigurationsV2{}
	return &this
}

// NewMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults instantiates a new MCPServerAuthorizationServerProtocolConfigurationsV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults() *MCPServerAuthorizationServerProtocolConfigurationsV2 {
	this := MCPServerAuthorizationServerProtocolConfigurationsV2{}
	return &this
}

// GetIdentityAssertion returns the IdentityAssertion field value if set, zero value otherwise.
func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) GetIdentityAssertion() MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 {
	if o == nil || IsNil(o.IdentityAssertion) {
		var ret MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2
		return ret
	}
	return *o.IdentityAssertion
}

// GetIdentityAssertionOk returns a tuple with the IdentityAssertion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) GetIdentityAssertionOk() (*MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2, bool) {
	if o == nil || IsNil(o.IdentityAssertion) {
		return nil, false
	}
	return o.IdentityAssertion, true
}

// HasIdentityAssertion returns a boolean if a field has been set.
func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) HasIdentityAssertion() bool {
	if o != nil && !IsNil(o.IdentityAssertion) {
		return true
	}

	return false
}

// SetIdentityAssertion gets a reference to the given MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 and assigns it to the IdentityAssertion field.
func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) SetIdentityAssertion(v MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) {
	o.IdentityAssertion = &v
}

// GetSts returns the Sts field value if set, zero value otherwise.
func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) GetSts() MCPServerAuthorizationServerStsProtocolConfigurationV2 {
	if o == nil || IsNil(o.Sts) {
		var ret MCPServerAuthorizationServerStsProtocolConfigurationV2
		return ret
	}
	return *o.Sts
}

// GetStsOk returns a tuple with the Sts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) GetStsOk() (*MCPServerAuthorizationServerStsProtocolConfigurationV2, bool) {
	if o == nil || IsNil(o.Sts) {
		return nil, false
	}
	return o.Sts, true
}

// HasSts returns a boolean if a field has been set.
func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) HasSts() bool {
	if o != nil && !IsNil(o.Sts) {
		return true
	}

	return false
}

// SetSts gets a reference to the given MCPServerAuthorizationServerStsProtocolConfigurationV2 and assigns it to the Sts field.
func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) SetSts(v MCPServerAuthorizationServerStsProtocolConfigurationV2) {
	o.Sts = &v
}

func (o MCPServerAuthorizationServerProtocolConfigurationsV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerAuthorizationServerProtocolConfigurationsV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.IdentityAssertion) {
		toSerialize["identityAssertion"] = o.IdentityAssertion
	}
	if !IsNil(o.Sts) {
		toSerialize["sts"] = o.Sts
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) UnmarshalJSON(data []byte) (err error) {
	varMCPServerAuthorizationServerProtocolConfigurationsV2 := _MCPServerAuthorizationServerProtocolConfigurationsV2{}

	err = json.Unmarshal(data, &varMCPServerAuthorizationServerProtocolConfigurationsV2)

	if err != nil {
		return err
	}

	*o = MCPServerAuthorizationServerProtocolConfigurationsV2(varMCPServerAuthorizationServerProtocolConfigurationsV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "identityAssertion")
		delete(additionalProperties, "sts")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerAuthorizationServerProtocolConfigurationsV2 struct {
	value *MCPServerAuthorizationServerProtocolConfigurationsV2
	isSet bool
}

func (v NullableMCPServerAuthorizationServerProtocolConfigurationsV2) Get() *MCPServerAuthorizationServerProtocolConfigurationsV2 {
	return v.value
}

func (v *NullableMCPServerAuthorizationServerProtocolConfigurationsV2) Set(val *MCPServerAuthorizationServerProtocolConfigurationsV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerAuthorizationServerProtocolConfigurationsV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerAuthorizationServerProtocolConfigurationsV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerAuthorizationServerProtocolConfigurationsV2(val *MCPServerAuthorizationServerProtocolConfigurationsV2) *NullableMCPServerAuthorizationServerProtocolConfigurationsV2 {
	return &NullableMCPServerAuthorizationServerProtocolConfigurationsV2{value: val, isSet: true}
}

func (v NullableMCPServerAuthorizationServerProtocolConfigurationsV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerAuthorizationServerProtocolConfigurationsV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
