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

// checks if the AIAgentProviderEmbedded type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderEmbedded{}

// AIAgentProviderEmbedded Embedded resources for an AI agent provider. Only present when the corresponding `expand` value was requested.
type AIAgentProviderEmbedded struct {
	ProfileMapping       *AIAgentProviderProfileMapping `json:"profileMapping,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderEmbedded AIAgentProviderEmbedded

// NewAIAgentProviderEmbedded instantiates a new AIAgentProviderEmbedded object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderEmbedded() *AIAgentProviderEmbedded {
	this := AIAgentProviderEmbedded{}
	return &this
}

// NewAIAgentProviderEmbeddedWithDefaults instantiates a new AIAgentProviderEmbedded object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderEmbeddedWithDefaults() *AIAgentProviderEmbedded {
	this := AIAgentProviderEmbedded{}
	return &this
}

// GetProfileMapping returns the ProfileMapping field value if set, zero value otherwise.
func (o *AIAgentProviderEmbedded) GetProfileMapping() AIAgentProviderProfileMapping {
	if o == nil || IsNil(o.ProfileMapping) {
		var ret AIAgentProviderProfileMapping
		return ret
	}
	return *o.ProfileMapping
}

// GetProfileMappingOk returns a tuple with the ProfileMapping field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderEmbedded) GetProfileMappingOk() (*AIAgentProviderProfileMapping, bool) {
	if o == nil || IsNil(o.ProfileMapping) {
		return nil, false
	}
	return o.ProfileMapping, true
}

// HasProfileMapping returns a boolean if a field has been set.
func (o *AIAgentProviderEmbedded) HasProfileMapping() bool {
	if o != nil && !IsNil(o.ProfileMapping) {
		return true
	}

	return false
}

// SetProfileMapping gets a reference to the given AIAgentProviderProfileMapping and assigns it to the ProfileMapping field.
func (o *AIAgentProviderEmbedded) SetProfileMapping(v AIAgentProviderProfileMapping) {
	o.ProfileMapping = &v
}

func (o AIAgentProviderEmbedded) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderEmbedded) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ProfileMapping) {
		toSerialize["profileMapping"] = o.ProfileMapping
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderEmbedded) UnmarshalJSON(data []byte) (err error) {
	varAIAgentProviderEmbedded := _AIAgentProviderEmbedded{}

	err = json.Unmarshal(data, &varAIAgentProviderEmbedded)

	if err != nil {
		return err
	}

	*o = AIAgentProviderEmbedded(varAIAgentProviderEmbedded)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "profileMapping")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderEmbedded struct {
	value *AIAgentProviderEmbedded
	isSet bool
}

func (v NullableAIAgentProviderEmbedded) Get() *AIAgentProviderEmbedded {
	return v.value
}

func (v *NullableAIAgentProviderEmbedded) Set(val *AIAgentProviderEmbedded) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderEmbedded) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderEmbedded) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderEmbedded(val *AIAgentProviderEmbedded) *NullableAIAgentProviderEmbedded {
	return &NullableAIAgentProviderEmbedded{value: val, isSet: true}
}

func (v NullableAIAgentProviderEmbedded) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderEmbedded) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
