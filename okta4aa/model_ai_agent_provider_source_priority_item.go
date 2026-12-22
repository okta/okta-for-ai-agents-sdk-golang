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

// checks if the AIAgentProviderSourcePriorityItem type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderSourcePriorityItem{}

// AIAgentProviderSourcePriorityItem An integration source reference used in the priority order
type AIAgentProviderSourcePriorityItem struct {
	// The ID of the app instance that acts as the integration source for this provider
	Id                   string `json:"id"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderSourcePriorityItem AIAgentProviderSourcePriorityItem

// NewAIAgentProviderSourcePriorityItem instantiates a new AIAgentProviderSourcePriorityItem object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderSourcePriorityItem(id string) *AIAgentProviderSourcePriorityItem {
	this := AIAgentProviderSourcePriorityItem{}
	this.Id = id
	return &this
}

// NewAIAgentProviderSourcePriorityItemWithDefaults instantiates a new AIAgentProviderSourcePriorityItem object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderSourcePriorityItemWithDefaults() *AIAgentProviderSourcePriorityItem {
	this := AIAgentProviderSourcePriorityItem{}
	return &this
}

// GetId returns the Id field value
func (o *AIAgentProviderSourcePriorityItem) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderSourcePriorityItem) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AIAgentProviderSourcePriorityItem) SetId(v string) {
	o.Id = v
}

func (o AIAgentProviderSourcePriorityItem) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderSourcePriorityItem) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.Id

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderSourcePriorityItem) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"id",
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

	varAIAgentProviderSourcePriorityItem := _AIAgentProviderSourcePriorityItem{}

	err = json.Unmarshal(data, &varAIAgentProviderSourcePriorityItem)

	if err != nil {
		return err
	}

	*o = AIAgentProviderSourcePriorityItem(varAIAgentProviderSourcePriorityItem)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "id")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderSourcePriorityItem struct {
	value *AIAgentProviderSourcePriorityItem
	isSet bool
}

func (v NullableAIAgentProviderSourcePriorityItem) Get() *AIAgentProviderSourcePriorityItem {
	return v.value
}

func (v *NullableAIAgentProviderSourcePriorityItem) Set(val *AIAgentProviderSourcePriorityItem) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderSourcePriorityItem) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderSourcePriorityItem) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderSourcePriorityItem(val *AIAgentProviderSourcePriorityItem) *NullableAIAgentProviderSourcePriorityItem {
	return &NullableAIAgentProviderSourcePriorityItem{value: val, isSet: true}
}

func (v NullableAIAgentProviderSourcePriorityItem) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderSourcePriorityItem) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
