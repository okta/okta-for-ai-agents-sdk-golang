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

// checks if the AIAgentProviderProfileMapping type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderProfileMapping{}

// AIAgentProviderProfileMapping Defines the attribute mappings from the source app to the AI agent profile
type AIAgentProviderProfileMapping struct {
	// List of attribute mapping rules from the source app to the AI agent profile
	PropertyMappings     []AIAgentProviderProfileMappingProperty `json:"propertyMappings,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderProfileMapping AIAgentProviderProfileMapping

// NewAIAgentProviderProfileMapping instantiates a new AIAgentProviderProfileMapping object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderProfileMapping() *AIAgentProviderProfileMapping {
	this := AIAgentProviderProfileMapping{}
	return &this
}

// NewAIAgentProviderProfileMappingWithDefaults instantiates a new AIAgentProviderProfileMapping object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderProfileMappingWithDefaults() *AIAgentProviderProfileMapping {
	this := AIAgentProviderProfileMapping{}
	return &this
}

// GetPropertyMappings returns the PropertyMappings field value if set, zero value otherwise.
func (o *AIAgentProviderProfileMapping) GetPropertyMappings() []AIAgentProviderProfileMappingProperty {
	if o == nil || IsNil(o.PropertyMappings) {
		var ret []AIAgentProviderProfileMappingProperty
		return ret
	}
	return o.PropertyMappings
}

// GetPropertyMappingsOk returns a tuple with the PropertyMappings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderProfileMapping) GetPropertyMappingsOk() ([]AIAgentProviderProfileMappingProperty, bool) {
	if o == nil || IsNil(o.PropertyMappings) {
		return nil, false
	}
	return o.PropertyMappings, true
}

// HasPropertyMappings returns a boolean if a field has been set.
func (o *AIAgentProviderProfileMapping) HasPropertyMappings() bool {
	if o != nil && !IsNil(o.PropertyMappings) {
		return true
	}

	return false
}

// SetPropertyMappings gets a reference to the given []AIAgentProviderProfileMappingProperty and assigns it to the PropertyMappings field.
func (o *AIAgentProviderProfileMapping) SetPropertyMappings(v []AIAgentProviderProfileMappingProperty) {
	o.PropertyMappings = v
}

func (o AIAgentProviderProfileMapping) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderProfileMapping) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.PropertyMappings) {
		toSerialize["propertyMappings"] = o.PropertyMappings
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderProfileMapping) UnmarshalJSON(data []byte) (err error) {
	varAIAgentProviderProfileMapping := _AIAgentProviderProfileMapping{}

	err = json.Unmarshal(data, &varAIAgentProviderProfileMapping)

	if err != nil {
		return err
	}

	*o = AIAgentProviderProfileMapping(varAIAgentProviderProfileMapping)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "propertyMappings")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderProfileMapping struct {
	value *AIAgentProviderProfileMapping
	isSet bool
}

func (v NullableAIAgentProviderProfileMapping) Get() *AIAgentProviderProfileMapping {
	return v.value
}

func (v *NullableAIAgentProviderProfileMapping) Set(val *AIAgentProviderProfileMapping) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderProfileMapping) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderProfileMapping) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderProfileMapping(val *AIAgentProviderProfileMapping) *NullableAIAgentProviderProfileMapping {
	return &NullableAIAgentProviderProfileMapping{value: val, isSet: true}
}

func (v NullableAIAgentProviderProfileMapping) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderProfileMapping) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
