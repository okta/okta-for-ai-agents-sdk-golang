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

// checks if the AIAgentStagingReviewV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentStagingReviewV2{}

// AIAgentStagingReviewV2 A detailed review of a duplicate staging item, including a side-by-side comparison of the incoming and existing agents. Only applicable for staging items of type `DUPLICATE`.
type AIAgentStagingReviewV2 struct {
	// Field-level comparison between the incoming and existing agents
	AttributeDifferences []AIAgentStagingAttributeDifference `json:"attributeDifferences"`
	ExistingAgent        AIAgentStagingReviewAgentV2         `json:"existingAgent"`
	IncomingAgent        AIAgentStagingReviewAgentV2         `json:"incomingAgent"`
	// The evaluated result of the provider's deduplication expression that caused this duplicate match
	MatchingCriteria string `json:"matchingCriteria"`
	// The type of the staging item. Always `DUPLICATE` for a staging review.
	Type                 string `json:"type"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentStagingReviewV2 AIAgentStagingReviewV2

// NewAIAgentStagingReviewV2 instantiates a new AIAgentStagingReviewV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentStagingReviewV2(attributeDifferences []AIAgentStagingAttributeDifference, existingAgent AIAgentStagingReviewAgentV2, incomingAgent AIAgentStagingReviewAgentV2, matchingCriteria string, type_ string) *AIAgentStagingReviewV2 {
	this := AIAgentStagingReviewV2{}
	this.AttributeDifferences = attributeDifferences
	this.ExistingAgent = existingAgent
	this.IncomingAgent = incomingAgent
	this.MatchingCriteria = matchingCriteria
	this.Type = type_
	return &this
}

// NewAIAgentStagingReviewV2WithDefaults instantiates a new AIAgentStagingReviewV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentStagingReviewV2WithDefaults() *AIAgentStagingReviewV2 {
	this := AIAgentStagingReviewV2{}
	return &this
}

// GetAttributeDifferences returns the AttributeDifferences field value
func (o *AIAgentStagingReviewV2) GetAttributeDifferences() []AIAgentStagingAttributeDifference {
	if o == nil {
		var ret []AIAgentStagingAttributeDifference
		return ret
	}

	return o.AttributeDifferences
}

// GetAttributeDifferencesOk returns a tuple with the AttributeDifferences field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingReviewV2) GetAttributeDifferencesOk() ([]AIAgentStagingAttributeDifference, bool) {
	if o == nil {
		return nil, false
	}
	return o.AttributeDifferences, true
}

// SetAttributeDifferences sets field value
func (o *AIAgentStagingReviewV2) SetAttributeDifferences(v []AIAgentStagingAttributeDifference) {
	o.AttributeDifferences = v
}

// GetExistingAgent returns the ExistingAgent field value
func (o *AIAgentStagingReviewV2) GetExistingAgent() AIAgentStagingReviewAgentV2 {
	if o == nil {
		var ret AIAgentStagingReviewAgentV2
		return ret
	}

	return o.ExistingAgent
}

// GetExistingAgentOk returns a tuple with the ExistingAgent field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingReviewV2) GetExistingAgentOk() (*AIAgentStagingReviewAgentV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ExistingAgent, true
}

// SetExistingAgent sets field value
func (o *AIAgentStagingReviewV2) SetExistingAgent(v AIAgentStagingReviewAgentV2) {
	o.ExistingAgent = v
}

// GetIncomingAgent returns the IncomingAgent field value
func (o *AIAgentStagingReviewV2) GetIncomingAgent() AIAgentStagingReviewAgentV2 {
	if o == nil {
		var ret AIAgentStagingReviewAgentV2
		return ret
	}

	return o.IncomingAgent
}

// GetIncomingAgentOk returns a tuple with the IncomingAgent field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingReviewV2) GetIncomingAgentOk() (*AIAgentStagingReviewAgentV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IncomingAgent, true
}

// SetIncomingAgent sets field value
func (o *AIAgentStagingReviewV2) SetIncomingAgent(v AIAgentStagingReviewAgentV2) {
	o.IncomingAgent = v
}

// GetMatchingCriteria returns the MatchingCriteria field value
func (o *AIAgentStagingReviewV2) GetMatchingCriteria() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.MatchingCriteria
}

// GetMatchingCriteriaOk returns a tuple with the MatchingCriteria field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingReviewV2) GetMatchingCriteriaOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MatchingCriteria, true
}

// SetMatchingCriteria sets field value
func (o *AIAgentStagingReviewV2) SetMatchingCriteria(v string) {
	o.MatchingCriteria = v
}

// GetType returns the Type field value
func (o *AIAgentStagingReviewV2) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingReviewV2) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *AIAgentStagingReviewV2) SetType(v string) {
	o.Type = v
}

func (o AIAgentStagingReviewV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentStagingReviewV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["attributeDifferences"] = o.AttributeDifferences
	toSerialize["existingAgent"] = o.ExistingAgent
	toSerialize["incomingAgent"] = o.IncomingAgent
	toSerialize["matchingCriteria"] = o.MatchingCriteria
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentStagingReviewV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"attributeDifferences",
		"existingAgent",
		"incomingAgent",
		"matchingCriteria",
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

	varAIAgentStagingReviewV2 := _AIAgentStagingReviewV2{}

	err = json.Unmarshal(data, &varAIAgentStagingReviewV2)

	if err != nil {
		return err
	}

	*o = AIAgentStagingReviewV2(varAIAgentStagingReviewV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "attributeDifferences")
		delete(additionalProperties, "existingAgent")
		delete(additionalProperties, "incomingAgent")
		delete(additionalProperties, "matchingCriteria")
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentStagingReviewV2 struct {
	value *AIAgentStagingReviewV2
	isSet bool
}

func (v NullableAIAgentStagingReviewV2) Get() *AIAgentStagingReviewV2 {
	return v.value
}

func (v *NullableAIAgentStagingReviewV2) Set(val *AIAgentStagingReviewV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentStagingReviewV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentStagingReviewV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentStagingReviewV2(val *AIAgentStagingReviewV2) *NullableAIAgentStagingReviewV2 {
	return &NullableAIAgentStagingReviewV2{value: val, isSet: true}
}

func (v NullableAIAgentStagingReviewV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentStagingReviewV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
