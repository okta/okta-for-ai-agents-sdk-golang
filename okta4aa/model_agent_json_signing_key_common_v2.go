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

// checks if the AgentJsonSigningKeyCommonV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentJsonSigningKeyCommonV2{}

// AgentJsonSigningKeyCommonV2 struct for AgentJsonSigningKeyCommonV2
type AgentJsonSigningKeyCommonV2 struct {
	// Algorithm that's used in the JSON Web Key
	Alg *string `json:"alg,omitempty"`
	// Acceptable use of the JSON Web Key.  You can only use signing keys for AI agents, so the value of `use` is always `sig`.
	Use                  *string `json:"use,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentJsonSigningKeyCommonV2 AgentJsonSigningKeyCommonV2

// NewAgentJsonSigningKeyCommonV2 instantiates a new AgentJsonSigningKeyCommonV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentJsonSigningKeyCommonV2() *AgentJsonSigningKeyCommonV2 {
	this := AgentJsonSigningKeyCommonV2{}
	return &this
}

// NewAgentJsonSigningKeyCommonV2WithDefaults instantiates a new AgentJsonSigningKeyCommonV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentJsonSigningKeyCommonV2WithDefaults() *AgentJsonSigningKeyCommonV2 {
	this := AgentJsonSigningKeyCommonV2{}
	return &this
}

// GetAlg returns the Alg field value if set, zero value otherwise.
func (o *AgentJsonSigningKeyCommonV2) GetAlg() string {
	if o == nil || IsNil(o.Alg) {
		var ret string
		return ret
	}
	return *o.Alg
}

// GetAlgOk returns a tuple with the Alg field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentJsonSigningKeyCommonV2) GetAlgOk() (*string, bool) {
	if o == nil || IsNil(o.Alg) {
		return nil, false
	}
	return o.Alg, true
}

// HasAlg returns a boolean if a field has been set.
func (o *AgentJsonSigningKeyCommonV2) HasAlg() bool {
	if o != nil && !IsNil(o.Alg) {
		return true
	}

	return false
}

// SetAlg gets a reference to the given string and assigns it to the Alg field.
func (o *AgentJsonSigningKeyCommonV2) SetAlg(v string) {
	o.Alg = &v
}

// GetUse returns the Use field value if set, zero value otherwise.
func (o *AgentJsonSigningKeyCommonV2) GetUse() string {
	if o == nil || IsNil(o.Use) {
		var ret string
		return ret
	}
	return *o.Use
}

// GetUseOk returns a tuple with the Use field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentJsonSigningKeyCommonV2) GetUseOk() (*string, bool) {
	if o == nil || IsNil(o.Use) {
		return nil, false
	}
	return o.Use, true
}

// HasUse returns a boolean if a field has been set.
func (o *AgentJsonSigningKeyCommonV2) HasUse() bool {
	if o != nil && !IsNil(o.Use) {
		return true
	}

	return false
}

// SetUse gets a reference to the given string and assigns it to the Use field.
func (o *AgentJsonSigningKeyCommonV2) SetUse(v string) {
	o.Use = &v
}

func (o AgentJsonSigningKeyCommonV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentJsonSigningKeyCommonV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Alg) {
		toSerialize["alg"] = o.Alg
	}
	if !IsNil(o.Use) {
		toSerialize["use"] = o.Use
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentJsonSigningKeyCommonV2) UnmarshalJSON(data []byte) (err error) {
	varAgentJsonSigningKeyCommonV2 := _AgentJsonSigningKeyCommonV2{}

	err = json.Unmarshal(data, &varAgentJsonSigningKeyCommonV2)

	if err != nil {
		return err
	}

	*o = AgentJsonSigningKeyCommonV2(varAgentJsonSigningKeyCommonV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "alg")
		delete(additionalProperties, "use")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentJsonSigningKeyCommonV2 struct {
	value *AgentJsonSigningKeyCommonV2
	isSet bool
}

func (v NullableAgentJsonSigningKeyCommonV2) Get() *AgentJsonSigningKeyCommonV2 {
	return v.value
}

func (v *NullableAgentJsonSigningKeyCommonV2) Set(val *AgentJsonSigningKeyCommonV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentJsonSigningKeyCommonV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentJsonSigningKeyCommonV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentJsonSigningKeyCommonV2(val *AgentJsonSigningKeyCommonV2) *NullableAgentJsonSigningKeyCommonV2 {
	return &NullableAgentJsonSigningKeyCommonV2{value: val, isSet: true}
}

func (v NullableAgentJsonSigningKeyCommonV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentJsonSigningKeyCommonV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
