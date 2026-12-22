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

// checks if the AIAgentStagingStatsV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentStagingStatsV2{}

// AIAgentStagingStatsV2 Staging item counts broken down by type for an AI agent provider
type AIAgentStagingStatsV2 struct {
	// The number of staging items of type `DUPLICATE`
	DuplicateCount int32 `json:"duplicateCount"`
	// The number of staging items of type `IGNORED`
	IgnoredCount int32 `json:"ignoredCount"`
	// The number of staging items of type `NEW`
	NewCount             int32 `json:"newCount"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentStagingStatsV2 AIAgentStagingStatsV2

// NewAIAgentStagingStatsV2 instantiates a new AIAgentStagingStatsV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentStagingStatsV2(duplicateCount int32, ignoredCount int32, newCount int32) *AIAgentStagingStatsV2 {
	this := AIAgentStagingStatsV2{}
	this.DuplicateCount = duplicateCount
	this.IgnoredCount = ignoredCount
	this.NewCount = newCount
	return &this
}

// NewAIAgentStagingStatsV2WithDefaults instantiates a new AIAgentStagingStatsV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentStagingStatsV2WithDefaults() *AIAgentStagingStatsV2 {
	this := AIAgentStagingStatsV2{}
	return &this
}

// GetDuplicateCount returns the DuplicateCount field value
func (o *AIAgentStagingStatsV2) GetDuplicateCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.DuplicateCount
}

// GetDuplicateCountOk returns a tuple with the DuplicateCount field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingStatsV2) GetDuplicateCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DuplicateCount, true
}

// SetDuplicateCount sets field value
func (o *AIAgentStagingStatsV2) SetDuplicateCount(v int32) {
	o.DuplicateCount = v
}

// GetIgnoredCount returns the IgnoredCount field value
func (o *AIAgentStagingStatsV2) GetIgnoredCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.IgnoredCount
}

// GetIgnoredCountOk returns a tuple with the IgnoredCount field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingStatsV2) GetIgnoredCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IgnoredCount, true
}

// SetIgnoredCount sets field value
func (o *AIAgentStagingStatsV2) SetIgnoredCount(v int32) {
	o.IgnoredCount = v
}

// GetNewCount returns the NewCount field value
func (o *AIAgentStagingStatsV2) GetNewCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.NewCount
}

// GetNewCountOk returns a tuple with the NewCount field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingStatsV2) GetNewCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NewCount, true
}

// SetNewCount sets field value
func (o *AIAgentStagingStatsV2) SetNewCount(v int32) {
	o.NewCount = v
}

func (o AIAgentStagingStatsV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentStagingStatsV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["duplicateCount"] = o.DuplicateCount
	toSerialize["ignoredCount"] = o.IgnoredCount
	toSerialize["newCount"] = o.NewCount

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentStagingStatsV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"duplicateCount",
		"ignoredCount",
		"newCount",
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

	varAIAgentStagingStatsV2 := _AIAgentStagingStatsV2{}

	err = json.Unmarshal(data, &varAIAgentStagingStatsV2)

	if err != nil {
		return err
	}

	*o = AIAgentStagingStatsV2(varAIAgentStagingStatsV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "duplicateCount")
		delete(additionalProperties, "ignoredCount")
		delete(additionalProperties, "newCount")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentStagingStatsV2 struct {
	value *AIAgentStagingStatsV2
	isSet bool
}

func (v NullableAIAgentStagingStatsV2) Get() *AIAgentStagingStatsV2 {
	return v.value
}

func (v *NullableAIAgentStagingStatsV2) Set(val *AIAgentStagingStatsV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentStagingStatsV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentStagingStatsV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentStagingStatsV2(val *AIAgentStagingStatsV2) *NullableAIAgentStagingStatsV2 {
	return &NullableAIAgentStagingStatsV2{value: val, isSet: true}
}

func (v NullableAIAgentStagingStatsV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentStagingStatsV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
