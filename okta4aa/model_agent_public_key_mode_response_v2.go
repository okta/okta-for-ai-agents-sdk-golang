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

// checks if the AgentPublicKeyModeResponseV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentPublicKeyModeResponseV2{}

// AgentPublicKeyModeResponseV2 struct for AgentPublicKeyModeResponseV2
type AgentPublicKeyModeResponseV2 struct {
	Mode                 *SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType `json:"mode,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentPublicKeyModeResponseV2 AgentPublicKeyModeResponseV2

// NewAgentPublicKeyModeResponseV2 instantiates a new AgentPublicKeyModeResponseV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentPublicKeyModeResponseV2() *AgentPublicKeyModeResponseV2 {
	this := AgentPublicKeyModeResponseV2{}
	return &this
}

// NewAgentPublicKeyModeResponseV2WithDefaults instantiates a new AgentPublicKeyModeResponseV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentPublicKeyModeResponseV2WithDefaults() *AgentPublicKeyModeResponseV2 {
	this := AgentPublicKeyModeResponseV2{}
	return &this
}

// GetMode returns the Mode field value if set, zero value otherwise.
func (o *AgentPublicKeyModeResponseV2) GetMode() SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType {
	if o == nil || IsNil(o.Mode) {
		var ret SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType
		return ret
	}
	return *o.Mode
}

// GetModeOk returns a tuple with the Mode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentPublicKeyModeResponseV2) GetModeOk() (*SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType, bool) {
	if o == nil || IsNil(o.Mode) {
		return nil, false
	}
	return o.Mode, true
}

// HasMode returns a boolean if a field has been set.
func (o *AgentPublicKeyModeResponseV2) HasMode() bool {
	if o != nil && !IsNil(o.Mode) {
		return true
	}

	return false
}

// SetMode gets a reference to the given SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType and assigns it to the Mode field.
func (o *AgentPublicKeyModeResponseV2) SetMode(v SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) {
	o.Mode = &v
}

func (o AgentPublicKeyModeResponseV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentPublicKeyModeResponseV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Mode) {
		toSerialize["mode"] = o.Mode
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentPublicKeyModeResponseV2) UnmarshalJSON(data []byte) (err error) {
	varAgentPublicKeyModeResponseV2 := _AgentPublicKeyModeResponseV2{}

	err = json.Unmarshal(data, &varAgentPublicKeyModeResponseV2)

	if err != nil {
		return err
	}

	*o = AgentPublicKeyModeResponseV2(varAgentPublicKeyModeResponseV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "mode")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentPublicKeyModeResponseV2 struct {
	value *AgentPublicKeyModeResponseV2
	isSet bool
}

func (v NullableAgentPublicKeyModeResponseV2) Get() *AgentPublicKeyModeResponseV2 {
	return v.value
}

func (v *NullableAgentPublicKeyModeResponseV2) Set(val *AgentPublicKeyModeResponseV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentPublicKeyModeResponseV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentPublicKeyModeResponseV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentPublicKeyModeResponseV2(val *AgentPublicKeyModeResponseV2) *NullableAgentPublicKeyModeResponseV2 {
	return &NullableAgentPublicKeyModeResponseV2{value: val, isSet: true}
}

func (v NullableAgentPublicKeyModeResponseV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentPublicKeyModeResponseV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
