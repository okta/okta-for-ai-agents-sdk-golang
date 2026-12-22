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

// checks if the AIAgentSchemaAttributeOneOfInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentSchemaAttributeOneOfInner{}

// AIAgentSchemaAttributeOneOfInner struct for AIAgentSchemaAttributeOneOfInner
type AIAgentSchemaAttributeOneOfInner struct {
	// The enumerated value
	Const interface{} `json:"const,omitempty"`
	// The display name for the enum value
	Title                *string `json:"title,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentSchemaAttributeOneOfInner AIAgentSchemaAttributeOneOfInner

// NewAIAgentSchemaAttributeOneOfInner instantiates a new AIAgentSchemaAttributeOneOfInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentSchemaAttributeOneOfInner() *AIAgentSchemaAttributeOneOfInner {
	this := AIAgentSchemaAttributeOneOfInner{}
	return &this
}

// NewAIAgentSchemaAttributeOneOfInnerWithDefaults instantiates a new AIAgentSchemaAttributeOneOfInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentSchemaAttributeOneOfInnerWithDefaults() *AIAgentSchemaAttributeOneOfInner {
	this := AIAgentSchemaAttributeOneOfInner{}
	return &this
}

// GetConst returns the Const field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaAttributeOneOfInner) GetConst() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Const
}

// GetConstOk returns a tuple with the Const field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaAttributeOneOfInner) GetConstOk() (*interface{}, bool) {
	if o == nil || IsNil(o.Const) {
		return nil, false
	}
	return &o.Const, true
}

// HasConst returns a boolean if a field has been set.
func (o *AIAgentSchemaAttributeOneOfInner) HasConst() bool {
	if o != nil && !IsNil(o.Const) {
		return true
	}

	return false
}

// SetConst gets a reference to the given interface{} and assigns it to the Const field.
func (o *AIAgentSchemaAttributeOneOfInner) SetConst(v interface{}) {
	o.Const = v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *AIAgentSchemaAttributeOneOfInner) GetTitle() string {
	if o == nil || IsNil(o.Title) {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaAttributeOneOfInner) GetTitleOk() (*string, bool) {
	if o == nil || IsNil(o.Title) {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *AIAgentSchemaAttributeOneOfInner) HasTitle() bool {
	if o != nil && !IsNil(o.Title) {
		return true
	}

	return false
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *AIAgentSchemaAttributeOneOfInner) SetTitle(v string) {
	o.Title = &v
}

func (o AIAgentSchemaAttributeOneOfInner) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentSchemaAttributeOneOfInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if o.Const != nil {
		toSerialize["const"] = o.Const
	}
	if !IsNil(o.Title) {
		toSerialize["title"] = o.Title
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentSchemaAttributeOneOfInner) UnmarshalJSON(data []byte) (err error) {
	varAIAgentSchemaAttributeOneOfInner := _AIAgentSchemaAttributeOneOfInner{}

	err = json.Unmarshal(data, &varAIAgentSchemaAttributeOneOfInner)

	if err != nil {
		return err
	}

	*o = AIAgentSchemaAttributeOneOfInner(varAIAgentSchemaAttributeOneOfInner)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "const")
		delete(additionalProperties, "title")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentSchemaAttributeOneOfInner struct {
	value *AIAgentSchemaAttributeOneOfInner
	isSet bool
}

func (v NullableAIAgentSchemaAttributeOneOfInner) Get() *AIAgentSchemaAttributeOneOfInner {
	return v.value
}

func (v *NullableAIAgentSchemaAttributeOneOfInner) Set(val *AIAgentSchemaAttributeOneOfInner) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentSchemaAttributeOneOfInner) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentSchemaAttributeOneOfInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentSchemaAttributeOneOfInner(val *AIAgentSchemaAttributeOneOfInner) *NullableAIAgentSchemaAttributeOneOfInner {
	return &NullableAIAgentSchemaAttributeOneOfInner{value: val, isSet: true}
}

func (v NullableAIAgentSchemaAttributeOneOfInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentSchemaAttributeOneOfInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
