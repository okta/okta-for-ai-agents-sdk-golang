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

// checks if the AIAgentProviderAttributeV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderAttributeV2{}

// AIAgentProviderAttributeV2 An attribute available from an AI agent provider
type AIAgentProviderAttributeV2 struct {
	// The attribute path (for example, source.Id)
	Name *string `json:"name,omitempty"`
	// The data type of the attribute
	Type                 *string `json:"type,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderAttributeV2 AIAgentProviderAttributeV2

// NewAIAgentProviderAttributeV2 instantiates a new AIAgentProviderAttributeV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderAttributeV2() *AIAgentProviderAttributeV2 {
	this := AIAgentProviderAttributeV2{}
	return &this
}

// NewAIAgentProviderAttributeV2WithDefaults instantiates a new AIAgentProviderAttributeV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderAttributeV2WithDefaults() *AIAgentProviderAttributeV2 {
	this := AIAgentProviderAttributeV2{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *AIAgentProviderAttributeV2) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderAttributeV2) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *AIAgentProviderAttributeV2) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *AIAgentProviderAttributeV2) SetName(v string) {
	o.Name = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *AIAgentProviderAttributeV2) GetType() string {
	if o == nil || IsNil(o.Type) {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderAttributeV2) GetTypeOk() (*string, bool) {
	if o == nil || IsNil(o.Type) {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *AIAgentProviderAttributeV2) HasType() bool {
	if o != nil && !IsNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *AIAgentProviderAttributeV2) SetType(v string) {
	o.Type = &v
}

func (o AIAgentProviderAttributeV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderAttributeV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !IsNil(o.Type) {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderAttributeV2) UnmarshalJSON(data []byte) (err error) {
	varAIAgentProviderAttributeV2 := _AIAgentProviderAttributeV2{}

	err = json.Unmarshal(data, &varAIAgentProviderAttributeV2)

	if err != nil {
		return err
	}

	*o = AIAgentProviderAttributeV2(varAIAgentProviderAttributeV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "name")
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderAttributeV2 struct {
	value *AIAgentProviderAttributeV2
	isSet bool
}

func (v NullableAIAgentProviderAttributeV2) Get() *AIAgentProviderAttributeV2 {
	return v.value
}

func (v *NullableAIAgentProviderAttributeV2) Set(val *AIAgentProviderAttributeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderAttributeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderAttributeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderAttributeV2(val *AIAgentProviderAttributeV2) *NullableAIAgentProviderAttributeV2 {
	return &NullableAIAgentProviderAttributeV2{value: val, isSet: true}
}

func (v NullableAIAgentProviderAttributeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderAttributeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
