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

// checks if the AIAgentStagingV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentStagingV2{}

// AIAgentStagingV2 A staging item for an AI agent. When `type` is `DUPLICATE`, both `incomingAgent` and `existingAgent` are present. When `type` is `NEW` or `IGNORED`, only `incomingAgent` is present.
type AIAgentStagingV2 struct {
	ExistingAgent *AIAgentV2 `json:"existingAgent,omitempty"`
	// The ID of the staging item
	Id                   string             `json:"id"`
	IncomingAgent        AIAgentV2          `json:"incomingAgent"`
	Type                 AIAgentStagingType `json:"type"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentStagingV2 AIAgentStagingV2

// NewAIAgentStagingV2 instantiates a new AIAgentStagingV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentStagingV2(id string, incomingAgent AIAgentV2, type_ AIAgentStagingType) *AIAgentStagingV2 {
	this := AIAgentStagingV2{}
	this.Id = id
	this.IncomingAgent = incomingAgent
	this.Type = type_
	return &this
}

// NewAIAgentStagingV2WithDefaults instantiates a new AIAgentStagingV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentStagingV2WithDefaults() *AIAgentStagingV2 {
	this := AIAgentStagingV2{}
	return &this
}

// GetExistingAgent returns the ExistingAgent field value if set, zero value otherwise.
func (o *AIAgentStagingV2) GetExistingAgent() AIAgentV2 {
	if o == nil || IsNil(o.ExistingAgent) {
		var ret AIAgentV2
		return ret
	}
	return *o.ExistingAgent
}

// GetExistingAgentOk returns a tuple with the ExistingAgent field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentStagingV2) GetExistingAgentOk() (*AIAgentV2, bool) {
	if o == nil || IsNil(o.ExistingAgent) {
		return nil, false
	}
	return o.ExistingAgent, true
}

// HasExistingAgent returns a boolean if a field has been set.
func (o *AIAgentStagingV2) HasExistingAgent() bool {
	if o != nil && !IsNil(o.ExistingAgent) {
		return true
	}

	return false
}

// SetExistingAgent gets a reference to the given AIAgentV2 and assigns it to the ExistingAgent field.
func (o *AIAgentStagingV2) SetExistingAgent(v AIAgentV2) {
	o.ExistingAgent = &v
}

// GetId returns the Id field value
func (o *AIAgentStagingV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AIAgentStagingV2) SetId(v string) {
	o.Id = v
}

// GetIncomingAgent returns the IncomingAgent field value
func (o *AIAgentStagingV2) GetIncomingAgent() AIAgentV2 {
	if o == nil {
		var ret AIAgentV2
		return ret
	}

	return o.IncomingAgent
}

// GetIncomingAgentOk returns a tuple with the IncomingAgent field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingV2) GetIncomingAgentOk() (*AIAgentV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IncomingAgent, true
}

// SetIncomingAgent sets field value
func (o *AIAgentStagingV2) SetIncomingAgent(v AIAgentV2) {
	o.IncomingAgent = v
}

// GetType returns the Type field value
func (o *AIAgentStagingV2) GetType() AIAgentStagingType {
	if o == nil {
		var ret AIAgentStagingType
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingV2) GetTypeOk() (*AIAgentStagingType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *AIAgentStagingV2) SetType(v AIAgentStagingType) {
	o.Type = v
}

func (o AIAgentStagingV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentStagingV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ExistingAgent) {
		toSerialize["existingAgent"] = o.ExistingAgent
	}
	toSerialize["id"] = o.Id
	toSerialize["incomingAgent"] = o.IncomingAgent
	if !IsZero(o.Type) {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentStagingV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"id",
		"incomingAgent",
		"type",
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

	varAIAgentStagingV2 := _AIAgentStagingV2{}

	err = json.Unmarshal(data, &varAIAgentStagingV2)

	if err != nil {
		return err
	}

	*o = AIAgentStagingV2(varAIAgentStagingV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "existingAgent")
		delete(additionalProperties, "id")
		delete(additionalProperties, "incomingAgent")
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentStagingV2 struct {
	value *AIAgentStagingV2
	isSet bool
}

func (v NullableAIAgentStagingV2) Get() *AIAgentStagingV2 {
	return v.value
}

func (v *NullableAIAgentStagingV2) Set(val *AIAgentStagingV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentStagingV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentStagingV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentStagingV2(val *AIAgentStagingV2) *NullableAIAgentStagingV2 {
	return &NullableAIAgentStagingV2{value: val, isSet: true}
}

func (v NullableAIAgentStagingV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentStagingV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
