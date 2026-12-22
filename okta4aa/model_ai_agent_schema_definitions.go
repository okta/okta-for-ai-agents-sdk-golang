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

// checks if the AIAgentSchemaDefinitions type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentSchemaDefinitions{}

// AIAgentSchemaDefinitions struct for AIAgentSchemaDefinitions
type AIAgentSchemaDefinitions struct {
	Base                 *AIAgentSchemaBase   `json:"base,omitempty"`
	Custom               *AIAgentSchemaCustom `json:"custom,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentSchemaDefinitions AIAgentSchemaDefinitions

// NewAIAgentSchemaDefinitions instantiates a new AIAgentSchemaDefinitions object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentSchemaDefinitions() *AIAgentSchemaDefinitions {
	this := AIAgentSchemaDefinitions{}
	return &this
}

// NewAIAgentSchemaDefinitionsWithDefaults instantiates a new AIAgentSchemaDefinitions object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentSchemaDefinitionsWithDefaults() *AIAgentSchemaDefinitions {
	this := AIAgentSchemaDefinitions{}
	return &this
}

// GetBase returns the Base field value if set, zero value otherwise.
func (o *AIAgentSchemaDefinitions) GetBase() AIAgentSchemaBase {
	if o == nil || IsNil(o.Base) {
		var ret AIAgentSchemaBase
		return ret
	}
	return *o.Base
}

// GetBaseOk returns a tuple with the Base field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaDefinitions) GetBaseOk() (*AIAgentSchemaBase, bool) {
	if o == nil || IsNil(o.Base) {
		return nil, false
	}
	return o.Base, true
}

// HasBase returns a boolean if a field has been set.
func (o *AIAgentSchemaDefinitions) HasBase() bool {
	if o != nil && !IsNil(o.Base) {
		return true
	}

	return false
}

// SetBase gets a reference to the given AIAgentSchemaBase and assigns it to the Base field.
func (o *AIAgentSchemaDefinitions) SetBase(v AIAgentSchemaBase) {
	o.Base = &v
}

// GetCustom returns the Custom field value if set, zero value otherwise.
func (o *AIAgentSchemaDefinitions) GetCustom() AIAgentSchemaCustom {
	if o == nil || IsNil(o.Custom) {
		var ret AIAgentSchemaCustom
		return ret
	}
	return *o.Custom
}

// GetCustomOk returns a tuple with the Custom field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaDefinitions) GetCustomOk() (*AIAgentSchemaCustom, bool) {
	if o == nil || IsNil(o.Custom) {
		return nil, false
	}
	return o.Custom, true
}

// HasCustom returns a boolean if a field has been set.
func (o *AIAgentSchemaDefinitions) HasCustom() bool {
	if o != nil && !IsNil(o.Custom) {
		return true
	}

	return false
}

// SetCustom gets a reference to the given AIAgentSchemaCustom and assigns it to the Custom field.
func (o *AIAgentSchemaDefinitions) SetCustom(v AIAgentSchemaCustom) {
	o.Custom = &v
}

func (o AIAgentSchemaDefinitions) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentSchemaDefinitions) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Base) {
		toSerialize["base"] = o.Base
	}
	if !IsNil(o.Custom) {
		toSerialize["custom"] = o.Custom
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentSchemaDefinitions) UnmarshalJSON(data []byte) (err error) {
	varAIAgentSchemaDefinitions := _AIAgentSchemaDefinitions{}

	err = json.Unmarshal(data, &varAIAgentSchemaDefinitions)

	if err != nil {
		return err
	}

	*o = AIAgentSchemaDefinitions(varAIAgentSchemaDefinitions)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "base")
		delete(additionalProperties, "custom")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentSchemaDefinitions struct {
	value *AIAgentSchemaDefinitions
	isSet bool
}

func (v NullableAIAgentSchemaDefinitions) Get() *AIAgentSchemaDefinitions {
	return v.value
}

func (v *NullableAIAgentSchemaDefinitions) Set(val *AIAgentSchemaDefinitions) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentSchemaDefinitions) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentSchemaDefinitions) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentSchemaDefinitions(val *AIAgentSchemaDefinitions) *NullableAIAgentSchemaDefinitions {
	return &NullableAIAgentSchemaDefinitions{value: val, isSet: true}
}

func (v NullableAIAgentSchemaDefinitions) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentSchemaDefinitions) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
