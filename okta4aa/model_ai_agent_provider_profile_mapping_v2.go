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

// checks if the AIAgentProviderProfileMappingV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderProfileMappingV2{}

// AIAgentProviderProfileMappingV2 Defines the attribute mappings from the source app to the AI agent profile
type AIAgentProviderProfileMappingV2 struct {
	// List of attribute mapping rules from the source app to the AI agent profile
	Data                 []AIAgentProviderProfileMappingProperty `json:"data"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderProfileMappingV2 AIAgentProviderProfileMappingV2

// NewAIAgentProviderProfileMappingV2 instantiates a new AIAgentProviderProfileMappingV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderProfileMappingV2(data []AIAgentProviderProfileMappingProperty) *AIAgentProviderProfileMappingV2 {
	this := AIAgentProviderProfileMappingV2{}
	this.Data = data
	return &this
}

// NewAIAgentProviderProfileMappingV2WithDefaults instantiates a new AIAgentProviderProfileMappingV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderProfileMappingV2WithDefaults() *AIAgentProviderProfileMappingV2 {
	this := AIAgentProviderProfileMappingV2{}
	return &this
}

// GetData returns the Data field value
func (o *AIAgentProviderProfileMappingV2) GetData() []AIAgentProviderProfileMappingProperty {
	if o == nil {
		var ret []AIAgentProviderProfileMappingProperty
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderProfileMappingV2) GetDataOk() ([]AIAgentProviderProfileMappingProperty, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *AIAgentProviderProfileMappingV2) SetData(v []AIAgentProviderProfileMappingProperty) {
	o.Data = v
}

func (o AIAgentProviderProfileMappingV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderProfileMappingV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderProfileMappingV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"data",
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

	varAIAgentProviderProfileMappingV2 := _AIAgentProviderProfileMappingV2{}

	err = json.Unmarshal(data, &varAIAgentProviderProfileMappingV2)

	if err != nil {
		return err
	}

	*o = AIAgentProviderProfileMappingV2(varAIAgentProviderProfileMappingV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderProfileMappingV2 struct {
	value *AIAgentProviderProfileMappingV2
	isSet bool
}

func (v NullableAIAgentProviderProfileMappingV2) Get() *AIAgentProviderProfileMappingV2 {
	return v.value
}

func (v *NullableAIAgentProviderProfileMappingV2) Set(val *AIAgentProviderProfileMappingV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderProfileMappingV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderProfileMappingV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderProfileMappingV2(val *AIAgentProviderProfileMappingV2) *NullableAIAgentProviderProfileMappingV2 {
	return &NullableAIAgentProviderProfileMappingV2{value: val, isSet: true}
}

func (v NullableAIAgentProviderProfileMappingV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderProfileMappingV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
