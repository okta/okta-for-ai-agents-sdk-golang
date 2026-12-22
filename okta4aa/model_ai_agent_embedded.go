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

// checks if the AIAgentEmbedded type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentEmbedded{}

// AIAgentEmbedded Additional data embedded on an AI agent through the `expand` query parameter. Each property is only present when the corresponding `expand` value was requested and the underlying data exists for the AI agent.
type AIAgentEmbedded struct {
	Sources              map[string]interface{} `json:"sources,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentEmbedded AIAgentEmbedded

// NewAIAgentEmbedded instantiates a new AIAgentEmbedded object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentEmbedded() *AIAgentEmbedded {
	this := AIAgentEmbedded{}
	return &this
}

// NewAIAgentEmbeddedWithDefaults instantiates a new AIAgentEmbedded object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentEmbeddedWithDefaults() *AIAgentEmbedded {
	this := AIAgentEmbedded{}
	return &this
}

// GetSources returns the Sources field value if set, zero value otherwise.
func (o *AIAgentEmbedded) GetSources() map[string]interface{} {
	if o == nil || IsNil(o.Sources) {
		var ret map[string]interface{}
		return ret
	}
	return o.Sources
}

// GetSourcesOk returns a tuple with the Sources field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentEmbedded) GetSourcesOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.Sources) {
		return map[string]interface{}{}, false
	}
	return o.Sources, true
}

// HasSources returns a boolean if a field has been set.
func (o *AIAgentEmbedded) HasSources() bool {
	if o != nil && !IsNil(o.Sources) {
		return true
	}

	return false
}

// SetSources gets a reference to the given map[string]interface{} and assigns it to the Sources field.
func (o *AIAgentEmbedded) SetSources(v map[string]interface{}) {
	o.Sources = v
}

func (o AIAgentEmbedded) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentEmbedded) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Sources) {
		toSerialize["sources"] = o.Sources
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentEmbedded) UnmarshalJSON(data []byte) (err error) {
	varAIAgentEmbedded := _AIAgentEmbedded{}

	err = json.Unmarshal(data, &varAIAgentEmbedded)

	if err != nil {
		return err
	}

	*o = AIAgentEmbedded(varAIAgentEmbedded)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "sources")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentEmbedded struct {
	value *AIAgentEmbedded
	isSet bool
}

func (v NullableAIAgentEmbedded) Get() *AIAgentEmbedded {
	return v.value
}

func (v *NullableAIAgentEmbedded) Set(val *AIAgentEmbedded) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentEmbedded) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentEmbedded) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentEmbedded(val *AIAgentEmbedded) *NullableAIAgentEmbedded {
	return &NullableAIAgentEmbedded{value: val, isSet: true}
}

func (v NullableAIAgentEmbedded) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentEmbedded) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
