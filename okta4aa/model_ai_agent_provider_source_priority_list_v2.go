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

// checks if the AIAgentProviderSourcePriorityListV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderSourcePriorityListV2{}

// AIAgentProviderSourcePriorityListV2 An ordered list of AI agent provider integration source priorities, from highest to lowest priority
type AIAgentProviderSourcePriorityListV2 struct {
	// A list of integration sources in the current priority order, highest priority first
	Data []AIAgentProviderSourcePriorityV2 `json:"data"`
	// Whether a priority reconciliation job is currently scheduled or running. When `true`, a priority order update may be scheduled or currently updating and the UI should prevent further reordering until the operation completes.
	ReconciliationInProgress *bool            `json:"reconciliationInProgress,omitempty"`
	Links                    LinksSelfAndNext `json:"_links"`
	AdditionalProperties     map[string]interface{}
}

type _AIAgentProviderSourcePriorityListV2 AIAgentProviderSourcePriorityListV2

// NewAIAgentProviderSourcePriorityListV2 instantiates a new AIAgentProviderSourcePriorityListV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderSourcePriorityListV2(data []AIAgentProviderSourcePriorityV2, links LinksSelfAndNext) *AIAgentProviderSourcePriorityListV2 {
	this := AIAgentProviderSourcePriorityListV2{}
	this.Data = data
	this.Links = links
	return &this
}

// NewAIAgentProviderSourcePriorityListV2WithDefaults instantiates a new AIAgentProviderSourcePriorityListV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderSourcePriorityListV2WithDefaults() *AIAgentProviderSourcePriorityListV2 {
	this := AIAgentProviderSourcePriorityListV2{}
	return &this
}

// GetData returns the Data field value
func (o *AIAgentProviderSourcePriorityListV2) GetData() []AIAgentProviderSourcePriorityV2 {
	if o == nil {
		var ret []AIAgentProviderSourcePriorityV2
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderSourcePriorityListV2) GetDataOk() ([]AIAgentProviderSourcePriorityV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *AIAgentProviderSourcePriorityListV2) SetData(v []AIAgentProviderSourcePriorityV2) {
	o.Data = v
}

// GetReconciliationInProgress returns the ReconciliationInProgress field value if set, zero value otherwise.
func (o *AIAgentProviderSourcePriorityListV2) GetReconciliationInProgress() bool {
	if o == nil || IsNil(o.ReconciliationInProgress) {
		var ret bool
		return ret
	}
	return *o.ReconciliationInProgress
}

// GetReconciliationInProgressOk returns a tuple with the ReconciliationInProgress field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderSourcePriorityListV2) GetReconciliationInProgressOk() (*bool, bool) {
	if o == nil || IsNil(o.ReconciliationInProgress) {
		return nil, false
	}
	return o.ReconciliationInProgress, true
}

// HasReconciliationInProgress returns a boolean if a field has been set.
func (o *AIAgentProviderSourcePriorityListV2) HasReconciliationInProgress() bool {
	if o != nil && !IsNil(o.ReconciliationInProgress) {
		return true
	}

	return false
}

// SetReconciliationInProgress gets a reference to the given bool and assigns it to the ReconciliationInProgress field.
func (o *AIAgentProviderSourcePriorityListV2) SetReconciliationInProgress(v bool) {
	o.ReconciliationInProgress = &v
}

// GetLinks returns the Links field value
func (o *AIAgentProviderSourcePriorityListV2) GetLinks() LinksSelfAndNext {
	if o == nil {
		var ret LinksSelfAndNext
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderSourcePriorityListV2) GetLinksOk() (*LinksSelfAndNext, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *AIAgentProviderSourcePriorityListV2) SetLinks(v LinksSelfAndNext) {
	o.Links = v
}

func (o AIAgentProviderSourcePriorityListV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderSourcePriorityListV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	if !IsNil(o.ReconciliationInProgress) {
		toSerialize["reconciliationInProgress"] = o.ReconciliationInProgress
	}
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderSourcePriorityListV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"data",
		"_links",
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

	varAIAgentProviderSourcePriorityListV2 := _AIAgentProviderSourcePriorityListV2{}

	err = json.Unmarshal(data, &varAIAgentProviderSourcePriorityListV2)

	if err != nil {
		return err
	}

	*o = AIAgentProviderSourcePriorityListV2(varAIAgentProviderSourcePriorityListV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "reconciliationInProgress")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderSourcePriorityListV2 struct {
	value *AIAgentProviderSourcePriorityListV2
	isSet bool
}

func (v NullableAIAgentProviderSourcePriorityListV2) Get() *AIAgentProviderSourcePriorityListV2 {
	return v.value
}

func (v *NullableAIAgentProviderSourcePriorityListV2) Set(val *AIAgentProviderSourcePriorityListV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderSourcePriorityListV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderSourcePriorityListV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderSourcePriorityListV2(val *AIAgentProviderSourcePriorityListV2) *NullableAIAgentProviderSourcePriorityListV2 {
	return &NullableAIAgentProviderSourcePriorityListV2{value: val, isSet: true}
}

func (v NullableAIAgentProviderSourcePriorityListV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderSourcePriorityListV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
