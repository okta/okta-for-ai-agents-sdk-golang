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

// checks if the AIAgentStagingBulkActionRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentStagingBulkActionRequestV2{}

// AIAgentStagingBulkActionRequestV2 The request to perform an action on multiple staging items
type AIAgentStagingBulkActionRequestV2 struct {
	// The IDs of the staging items to perform the action on
	Ids                  []string `json:"ids"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentStagingBulkActionRequestV2 AIAgentStagingBulkActionRequestV2

// NewAIAgentStagingBulkActionRequestV2 instantiates a new AIAgentStagingBulkActionRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentStagingBulkActionRequestV2(ids []string) *AIAgentStagingBulkActionRequestV2 {
	this := AIAgentStagingBulkActionRequestV2{}
	this.Ids = ids
	return &this
}

// NewAIAgentStagingBulkActionRequestV2WithDefaults instantiates a new AIAgentStagingBulkActionRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentStagingBulkActionRequestV2WithDefaults() *AIAgentStagingBulkActionRequestV2 {
	this := AIAgentStagingBulkActionRequestV2{}
	return &this
}

// GetIds returns the Ids field value
func (o *AIAgentStagingBulkActionRequestV2) GetIds() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.Ids
}

// GetIdsOk returns a tuple with the Ids field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingBulkActionRequestV2) GetIdsOk() ([]string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Ids, true
}

// SetIds sets field value
func (o *AIAgentStagingBulkActionRequestV2) SetIds(v []string) {
	o.Ids = v
}

func (o AIAgentStagingBulkActionRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentStagingBulkActionRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["ids"] = o.Ids

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentStagingBulkActionRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"ids",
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

	varAIAgentStagingBulkActionRequestV2 := _AIAgentStagingBulkActionRequestV2{}

	err = json.Unmarshal(data, &varAIAgentStagingBulkActionRequestV2)

	if err != nil {
		return err
	}

	*o = AIAgentStagingBulkActionRequestV2(varAIAgentStagingBulkActionRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "ids")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentStagingBulkActionRequestV2 struct {
	value *AIAgentStagingBulkActionRequestV2
	isSet bool
}

func (v NullableAIAgentStagingBulkActionRequestV2) Get() *AIAgentStagingBulkActionRequestV2 {
	return v.value
}

func (v *NullableAIAgentStagingBulkActionRequestV2) Set(val *AIAgentStagingBulkActionRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentStagingBulkActionRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentStagingBulkActionRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentStagingBulkActionRequestV2(val *AIAgentStagingBulkActionRequestV2) *NullableAIAgentStagingBulkActionRequestV2 {
	return &NullableAIAgentStagingBulkActionRequestV2{value: val, isSet: true}
}

func (v NullableAIAgentStagingBulkActionRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentStagingBulkActionRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
