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

// checks if the ReplaceAIAgentProviderSourcePrioritiesRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ReplaceAIAgentProviderSourcePrioritiesRequestV2{}

// ReplaceAIAgentProviderSourcePrioritiesRequestV2 The request to replace the full integration source priority order.  The order of the `data` array defines the new priority order — the first item has the highest priority. All currently registered source IDs must be included. Omitting any source or including duplicate IDs results in a `400` error.
type ReplaceAIAgentProviderSourcePrioritiesRequestV2 struct {
	// All integration sources in the desired priority order, highest priority first
	Data                 []AIAgentProviderSourcePriorityItem `json:"data"`
	AdditionalProperties map[string]interface{}
}

type _ReplaceAIAgentProviderSourcePrioritiesRequestV2 ReplaceAIAgentProviderSourcePrioritiesRequestV2

// NewReplaceAIAgentProviderSourcePrioritiesRequestV2 instantiates a new ReplaceAIAgentProviderSourcePrioritiesRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewReplaceAIAgentProviderSourcePrioritiesRequestV2(data []AIAgentProviderSourcePriorityItem) *ReplaceAIAgentProviderSourcePrioritiesRequestV2 {
	this := ReplaceAIAgentProviderSourcePrioritiesRequestV2{}
	this.Data = data
	return &this
}

// NewReplaceAIAgentProviderSourcePrioritiesRequestV2WithDefaults instantiates a new ReplaceAIAgentProviderSourcePrioritiesRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewReplaceAIAgentProviderSourcePrioritiesRequestV2WithDefaults() *ReplaceAIAgentProviderSourcePrioritiesRequestV2 {
	this := ReplaceAIAgentProviderSourcePrioritiesRequestV2{}
	return &this
}

// GetData returns the Data field value
func (o *ReplaceAIAgentProviderSourcePrioritiesRequestV2) GetData() []AIAgentProviderSourcePriorityItem {
	if o == nil {
		var ret []AIAgentProviderSourcePriorityItem
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ReplaceAIAgentProviderSourcePrioritiesRequestV2) GetDataOk() ([]AIAgentProviderSourcePriorityItem, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *ReplaceAIAgentProviderSourcePrioritiesRequestV2) SetData(v []AIAgentProviderSourcePriorityItem) {
	o.Data = v
}

func (o ReplaceAIAgentProviderSourcePrioritiesRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ReplaceAIAgentProviderSourcePrioritiesRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ReplaceAIAgentProviderSourcePrioritiesRequestV2) UnmarshalJSON(data []byte) (err error) {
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

	varReplaceAIAgentProviderSourcePrioritiesRequestV2 := _ReplaceAIAgentProviderSourcePrioritiesRequestV2{}

	err = json.Unmarshal(data, &varReplaceAIAgentProviderSourcePrioritiesRequestV2)

	if err != nil {
		return err
	}

	*o = ReplaceAIAgentProviderSourcePrioritiesRequestV2(varReplaceAIAgentProviderSourcePrioritiesRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableReplaceAIAgentProviderSourcePrioritiesRequestV2 struct {
	value *ReplaceAIAgentProviderSourcePrioritiesRequestV2
	isSet bool
}

func (v NullableReplaceAIAgentProviderSourcePrioritiesRequestV2) Get() *ReplaceAIAgentProviderSourcePrioritiesRequestV2 {
	return v.value
}

func (v *NullableReplaceAIAgentProviderSourcePrioritiesRequestV2) Set(val *ReplaceAIAgentProviderSourcePrioritiesRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableReplaceAIAgentProviderSourcePrioritiesRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableReplaceAIAgentProviderSourcePrioritiesRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableReplaceAIAgentProviderSourcePrioritiesRequestV2(val *ReplaceAIAgentProviderSourcePrioritiesRequestV2) *NullableReplaceAIAgentProviderSourcePrioritiesRequestV2 {
	return &NullableReplaceAIAgentProviderSourcePrioritiesRequestV2{value: val, isSet: true}
}

func (v NullableReplaceAIAgentProviderSourcePrioritiesRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableReplaceAIAgentProviderSourcePrioritiesRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
