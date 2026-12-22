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

// checks if the AIAgentSchemaAttributeMaster type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentSchemaAttributeMaster{}

// AIAgentSchemaAttributeMaster Defines the source of truth for the property value
type AIAgentSchemaAttributeMaster struct {
	// Determines the master source
	Type                 *string `json:"type,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentSchemaAttributeMaster AIAgentSchemaAttributeMaster

// NewAIAgentSchemaAttributeMaster instantiates a new AIAgentSchemaAttributeMaster object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentSchemaAttributeMaster() *AIAgentSchemaAttributeMaster {
	this := AIAgentSchemaAttributeMaster{}
	return &this
}

// NewAIAgentSchemaAttributeMasterWithDefaults instantiates a new AIAgentSchemaAttributeMaster object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentSchemaAttributeMasterWithDefaults() *AIAgentSchemaAttributeMaster {
	this := AIAgentSchemaAttributeMaster{}
	return &this
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *AIAgentSchemaAttributeMaster) GetType() string {
	if o == nil || IsNil(o.Type) {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaAttributeMaster) GetTypeOk() (*string, bool) {
	if o == nil || IsNil(o.Type) {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *AIAgentSchemaAttributeMaster) HasType() bool {
	if o != nil && !IsNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *AIAgentSchemaAttributeMaster) SetType(v string) {
	o.Type = &v
}

func (o AIAgentSchemaAttributeMaster) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentSchemaAttributeMaster) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Type) {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentSchemaAttributeMaster) UnmarshalJSON(data []byte) (err error) {
	varAIAgentSchemaAttributeMaster := _AIAgentSchemaAttributeMaster{}

	err = json.Unmarshal(data, &varAIAgentSchemaAttributeMaster)

	if err != nil {
		return err
	}

	*o = AIAgentSchemaAttributeMaster(varAIAgentSchemaAttributeMaster)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentSchemaAttributeMaster struct {
	value *AIAgentSchemaAttributeMaster
	isSet bool
}

func (v NullableAIAgentSchemaAttributeMaster) Get() *AIAgentSchemaAttributeMaster {
	return v.value
}

func (v *NullableAIAgentSchemaAttributeMaster) Set(val *AIAgentSchemaAttributeMaster) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentSchemaAttributeMaster) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentSchemaAttributeMaster) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentSchemaAttributeMaster(val *AIAgentSchemaAttributeMaster) *NullableAIAgentSchemaAttributeMaster {
	return &NullableAIAgentSchemaAttributeMaster{value: val, isSet: true}
}

func (v NullableAIAgentSchemaAttributeMaster) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentSchemaAttributeMaster) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
