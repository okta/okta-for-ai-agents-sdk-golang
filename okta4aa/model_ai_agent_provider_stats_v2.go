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

// checks if the AIAgentProviderStatsV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderStatsV2{}

// AIAgentProviderStatsV2 Stats for a single AI agent provider
type AIAgentProviderStatsV2 struct {
	// The number of imported AI agents currently associated with this provider
	AgentCount int32 `json:"agentCount"`
	// The ID of the AI agent provider
	ProviderId string `json:"providerId"`
	// The number of unconfirmed (staged) agents pending conflict resolution for this provider
	StagedAgentCount *int32 `json:"stagedAgentCount,omitempty"`
	// The number of attribute mappings configured for this provider's app instance
	MappedAttributeCount *int32 `json:"mappedAttributeCount,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderStatsV2 AIAgentProviderStatsV2

// NewAIAgentProviderStatsV2 instantiates a new AIAgentProviderStatsV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderStatsV2(agentCount int32, providerId string) *AIAgentProviderStatsV2 {
	this := AIAgentProviderStatsV2{}
	this.AgentCount = agentCount
	this.ProviderId = providerId
	return &this
}

// NewAIAgentProviderStatsV2WithDefaults instantiates a new AIAgentProviderStatsV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderStatsV2WithDefaults() *AIAgentProviderStatsV2 {
	this := AIAgentProviderStatsV2{}
	return &this
}

// GetAgentCount returns the AgentCount field value
func (o *AIAgentProviderStatsV2) GetAgentCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.AgentCount
}

// GetAgentCountOk returns a tuple with the AgentCount field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderStatsV2) GetAgentCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AgentCount, true
}

// SetAgentCount sets field value
func (o *AIAgentProviderStatsV2) SetAgentCount(v int32) {
	o.AgentCount = v
}

// GetProviderId returns the ProviderId field value
func (o *AIAgentProviderStatsV2) GetProviderId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderId
}

// GetProviderIdOk returns a tuple with the ProviderId field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderStatsV2) GetProviderIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderId, true
}

// SetProviderId sets field value
func (o *AIAgentProviderStatsV2) SetProviderId(v string) {
	o.ProviderId = v
}

// GetStagedAgentCount returns the StagedAgentCount field value if set, zero value otherwise.
func (o *AIAgentProviderStatsV2) GetStagedAgentCount() int32 {
	if o == nil || IsNil(o.StagedAgentCount) {
		var ret int32
		return ret
	}
	return *o.StagedAgentCount
}

// GetStagedAgentCountOk returns a tuple with the StagedAgentCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderStatsV2) GetStagedAgentCountOk() (*int32, bool) {
	if o == nil || IsNil(o.StagedAgentCount) {
		return nil, false
	}
	return o.StagedAgentCount, true
}

// HasStagedAgentCount returns a boolean if a field has been set.
func (o *AIAgentProviderStatsV2) HasStagedAgentCount() bool {
	if o != nil && !IsNil(o.StagedAgentCount) {
		return true
	}

	return false
}

// SetStagedAgentCount gets a reference to the given int32 and assigns it to the StagedAgentCount field.
func (o *AIAgentProviderStatsV2) SetStagedAgentCount(v int32) {
	o.StagedAgentCount = &v
}

// GetMappedAttributeCount returns the MappedAttributeCount field value if set, zero value otherwise.
func (o *AIAgentProviderStatsV2) GetMappedAttributeCount() int32 {
	if o == nil || IsNil(o.MappedAttributeCount) {
		var ret int32
		return ret
	}
	return *o.MappedAttributeCount
}

// GetMappedAttributeCountOk returns a tuple with the MappedAttributeCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderStatsV2) GetMappedAttributeCountOk() (*int32, bool) {
	if o == nil || IsNil(o.MappedAttributeCount) {
		return nil, false
	}
	return o.MappedAttributeCount, true
}

// HasMappedAttributeCount returns a boolean if a field has been set.
func (o *AIAgentProviderStatsV2) HasMappedAttributeCount() bool {
	if o != nil && !IsNil(o.MappedAttributeCount) {
		return true
	}

	return false
}

// SetMappedAttributeCount gets a reference to the given int32 and assigns it to the MappedAttributeCount field.
func (o *AIAgentProviderStatsV2) SetMappedAttributeCount(v int32) {
	o.MappedAttributeCount = &v
}

func (o AIAgentProviderStatsV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderStatsV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["agentCount"] = o.AgentCount
	toSerialize["providerId"] = o.ProviderId
	if !IsNil(o.StagedAgentCount) {
		toSerialize["stagedAgentCount"] = o.StagedAgentCount
	}
	if !IsNil(o.MappedAttributeCount) {
		toSerialize["mappedAttributeCount"] = o.MappedAttributeCount
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderStatsV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"agentCount",
		"providerId",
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

	varAIAgentProviderStatsV2 := _AIAgentProviderStatsV2{}

	err = json.Unmarshal(data, &varAIAgentProviderStatsV2)

	if err != nil {
		return err
	}

	*o = AIAgentProviderStatsV2(varAIAgentProviderStatsV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "agentCount")
		delete(additionalProperties, "providerId")
		delete(additionalProperties, "stagedAgentCount")
		delete(additionalProperties, "mappedAttributeCount")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderStatsV2 struct {
	value *AIAgentProviderStatsV2
	isSet bool
}

func (v NullableAIAgentProviderStatsV2) Get() *AIAgentProviderStatsV2 {
	return v.value
}

func (v *NullableAIAgentProviderStatsV2) Set(val *AIAgentProviderStatsV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderStatsV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderStatsV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderStatsV2(val *AIAgentProviderStatsV2) *NullableAIAgentProviderStatsV2 {
	return &NullableAIAgentProviderStatsV2{value: val, isSet: true}
}

func (v NullableAIAgentProviderStatsV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderStatsV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
