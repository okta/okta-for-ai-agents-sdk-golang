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

// checks if the AIAgentProviderAttributesV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderAttributesV2{}

// AIAgentProviderAttributesV2 A list of AI agent attributes defined in the provider
type AIAgentProviderAttributesV2 struct {
	// List of AI agent attributes defined in the provider
	Data                 []AIAgentProviderAttributeV2 `json:"data,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderAttributesV2 AIAgentProviderAttributesV2

// NewAIAgentProviderAttributesV2 instantiates a new AIAgentProviderAttributesV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderAttributesV2() *AIAgentProviderAttributesV2 {
	this := AIAgentProviderAttributesV2{}
	return &this
}

// NewAIAgentProviderAttributesV2WithDefaults instantiates a new AIAgentProviderAttributesV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderAttributesV2WithDefaults() *AIAgentProviderAttributesV2 {
	this := AIAgentProviderAttributesV2{}
	return &this
}

// GetData returns the Data field value if set, zero value otherwise.
func (o *AIAgentProviderAttributesV2) GetData() []AIAgentProviderAttributeV2 {
	if o == nil || IsNil(o.Data) {
		var ret []AIAgentProviderAttributeV2
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderAttributesV2) GetDataOk() ([]AIAgentProviderAttributeV2, bool) {
	if o == nil || IsNil(o.Data) {
		return nil, false
	}
	return o.Data, true
}

// HasData returns a boolean if a field has been set.
func (o *AIAgentProviderAttributesV2) HasData() bool {
	if o != nil && !IsNil(o.Data) {
		return true
	}

	return false
}

// SetData gets a reference to the given []AIAgentProviderAttributeV2 and assigns it to the Data field.
func (o *AIAgentProviderAttributesV2) SetData(v []AIAgentProviderAttributeV2) {
	o.Data = v
}

func (o AIAgentProviderAttributesV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderAttributesV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Data) {
		toSerialize["data"] = o.Data
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderAttributesV2) UnmarshalJSON(data []byte) (err error) {
	varAIAgentProviderAttributesV2 := _AIAgentProviderAttributesV2{}

	err = json.Unmarshal(data, &varAIAgentProviderAttributesV2)

	if err != nil {
		return err
	}

	*o = AIAgentProviderAttributesV2(varAIAgentProviderAttributesV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderAttributesV2 struct {
	value *AIAgentProviderAttributesV2
	isSet bool
}

func (v NullableAIAgentProviderAttributesV2) Get() *AIAgentProviderAttributesV2 {
	return v.value
}

func (v *NullableAIAgentProviderAttributesV2) Set(val *AIAgentProviderAttributesV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderAttributesV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderAttributesV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderAttributesV2(val *AIAgentProviderAttributesV2) *NullableAIAgentProviderAttributesV2 {
	return &NullableAIAgentProviderAttributesV2{value: val, isSet: true}
}

func (v NullableAIAgentProviderAttributesV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderAttributesV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
