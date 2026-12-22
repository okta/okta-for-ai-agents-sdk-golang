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

// checks if the AIAgentStagingReviewAgentV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentStagingReviewAgentV2{}

// AIAgentStagingReviewAgentV2 An agent in the context of a staging review. The agent's `profile` contains both base and custom attributes. The agent's raw source data is available under `agent._embedded.sources`.
type AIAgentStagingReviewAgentV2 struct {
	Agent AIAgentV2 `json:"agent"`
	// The ID of the specific source app instance (for example, Salesforce Production). The value is null for manually registered agents.
	SourceId *string `json:"sourceId,omitempty"`
	// The priority of the source. If merged, the agent from the higher-priority source provides the identity and attributes. A `null` value indicates no priority is assigned (typically for manually registered agents).
	SourcePriority       *int32 `json:"sourcePriority,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentStagingReviewAgentV2 AIAgentStagingReviewAgentV2

// NewAIAgentStagingReviewAgentV2 instantiates a new AIAgentStagingReviewAgentV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentStagingReviewAgentV2(agent AIAgentV2) *AIAgentStagingReviewAgentV2 {
	this := AIAgentStagingReviewAgentV2{}
	this.Agent = agent
	return &this
}

// NewAIAgentStagingReviewAgentV2WithDefaults instantiates a new AIAgentStagingReviewAgentV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentStagingReviewAgentV2WithDefaults() *AIAgentStagingReviewAgentV2 {
	this := AIAgentStagingReviewAgentV2{}
	return &this
}

// GetAgent returns the Agent field value
func (o *AIAgentStagingReviewAgentV2) GetAgent() AIAgentV2 {
	if o == nil {
		var ret AIAgentV2
		return ret
	}

	return o.Agent
}

// GetAgentOk returns a tuple with the Agent field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingReviewAgentV2) GetAgentOk() (*AIAgentV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Agent, true
}

// SetAgent sets field value
func (o *AIAgentStagingReviewAgentV2) SetAgent(v AIAgentV2) {
	o.Agent = v
}

// GetSourceId returns the SourceId field value if set, zero value otherwise.
func (o *AIAgentStagingReviewAgentV2) GetSourceId() string {
	if o == nil || IsNil(o.SourceId) {
		var ret string
		return ret
	}
	return *o.SourceId
}

// GetSourceIdOk returns a tuple with the SourceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentStagingReviewAgentV2) GetSourceIdOk() (*string, bool) {
	if o == nil || IsNil(o.SourceId) {
		return nil, false
	}
	return o.SourceId, true
}

// HasSourceId returns a boolean if a field has been set.
func (o *AIAgentStagingReviewAgentV2) HasSourceId() bool {
	if o != nil && !IsNil(o.SourceId) {
		return true
	}

	return false
}

// SetSourceId gets a reference to the given string and assigns it to the SourceId field.
func (o *AIAgentStagingReviewAgentV2) SetSourceId(v string) {
	o.SourceId = &v
}

// GetSourcePriority returns the SourcePriority field value if set, zero value otherwise.
func (o *AIAgentStagingReviewAgentV2) GetSourcePriority() int32 {
	if o == nil || IsNil(o.SourcePriority) {
		var ret int32
		return ret
	}
	return *o.SourcePriority
}

// GetSourcePriorityOk returns a tuple with the SourcePriority field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentStagingReviewAgentV2) GetSourcePriorityOk() (*int32, bool) {
	if o == nil || IsNil(o.SourcePriority) {
		return nil, false
	}
	return o.SourcePriority, true
}

// HasSourcePriority returns a boolean if a field has been set.
func (o *AIAgentStagingReviewAgentV2) HasSourcePriority() bool {
	if o != nil && !IsNil(o.SourcePriority) {
		return true
	}

	return false
}

// SetSourcePriority gets a reference to the given int32 and assigns it to the SourcePriority field.
func (o *AIAgentStagingReviewAgentV2) SetSourcePriority(v int32) {
	o.SourcePriority = &v
}

func (o AIAgentStagingReviewAgentV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentStagingReviewAgentV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["agent"] = o.Agent
	if !IsNil(o.SourceId) {
		toSerialize["sourceId"] = o.SourceId
	}
	if !IsNil(o.SourcePriority) {
		toSerialize["sourcePriority"] = o.SourcePriority
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentStagingReviewAgentV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"agent",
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

	varAIAgentStagingReviewAgentV2 := _AIAgentStagingReviewAgentV2{}

	err = json.Unmarshal(data, &varAIAgentStagingReviewAgentV2)

	if err != nil {
		return err
	}

	*o = AIAgentStagingReviewAgentV2(varAIAgentStagingReviewAgentV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "agent")
		delete(additionalProperties, "sourceId")
		delete(additionalProperties, "sourcePriority")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentStagingReviewAgentV2 struct {
	value *AIAgentStagingReviewAgentV2
	isSet bool
}

func (v NullableAIAgentStagingReviewAgentV2) Get() *AIAgentStagingReviewAgentV2 {
	return v.value
}

func (v *NullableAIAgentStagingReviewAgentV2) Set(val *AIAgentStagingReviewAgentV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentStagingReviewAgentV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentStagingReviewAgentV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentStagingReviewAgentV2(val *AIAgentStagingReviewAgentV2) *NullableAIAgentStagingReviewAgentV2 {
	return &NullableAIAgentStagingReviewAgentV2{value: val, isSet: true}
}

func (v NullableAIAgentStagingReviewAgentV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentStagingReviewAgentV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
