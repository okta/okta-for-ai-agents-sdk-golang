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

// checks if the AIAgentProviderSourcePriorityV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderSourcePriorityV2{}

// AIAgentProviderSourcePriorityV2 The priority entry for a single AI agent provider integration source
type AIAgentProviderSourcePriorityV2 struct {
	// The AI agent platform identifiers enabled for this integration source
	EnabledPlatforms []string `json:"enabledPlatforms,omitempty"`
	// The ID of the app instance that acts as the integration source for this provider
	Id string `json:"id"`
	// The relative priority of this integration source. Lower values indicate higher priority. Values are assigned in multiples of 10 (10, 20, 30, ...) to leave space for future insertions.
	Priority int32 `json:"priority"`
	// The ID of the AI agent provider that manages this integration source
	ProviderId           *string `json:"providerId,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderSourcePriorityV2 AIAgentProviderSourcePriorityV2

// NewAIAgentProviderSourcePriorityV2 instantiates a new AIAgentProviderSourcePriorityV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderSourcePriorityV2(id string, priority int32) *AIAgentProviderSourcePriorityV2 {
	this := AIAgentProviderSourcePriorityV2{}
	this.Id = id
	this.Priority = priority
	return &this
}

// NewAIAgentProviderSourcePriorityV2WithDefaults instantiates a new AIAgentProviderSourcePriorityV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderSourcePriorityV2WithDefaults() *AIAgentProviderSourcePriorityV2 {
	this := AIAgentProviderSourcePriorityV2{}
	return &this
}

// GetEnabledPlatforms returns the EnabledPlatforms field value if set, zero value otherwise.
func (o *AIAgentProviderSourcePriorityV2) GetEnabledPlatforms() []string {
	if o == nil || IsNil(o.EnabledPlatforms) {
		var ret []string
		return ret
	}
	return o.EnabledPlatforms
}

// GetEnabledPlatformsOk returns a tuple with the EnabledPlatforms field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderSourcePriorityV2) GetEnabledPlatformsOk() ([]string, bool) {
	if o == nil || IsNil(o.EnabledPlatforms) {
		return nil, false
	}
	return o.EnabledPlatforms, true
}

// HasEnabledPlatforms returns a boolean if a field has been set.
func (o *AIAgentProviderSourcePriorityV2) HasEnabledPlatforms() bool {
	if o != nil && !IsNil(o.EnabledPlatforms) {
		return true
	}

	return false
}

// SetEnabledPlatforms gets a reference to the given []string and assigns it to the EnabledPlatforms field.
func (o *AIAgentProviderSourcePriorityV2) SetEnabledPlatforms(v []string) {
	o.EnabledPlatforms = v
}

// GetId returns the Id field value
func (o *AIAgentProviderSourcePriorityV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderSourcePriorityV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AIAgentProviderSourcePriorityV2) SetId(v string) {
	o.Id = v
}

// GetPriority returns the Priority field value
func (o *AIAgentProviderSourcePriorityV2) GetPriority() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Priority
}

// GetPriorityOk returns a tuple with the Priority field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderSourcePriorityV2) GetPriorityOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Priority, true
}

// SetPriority sets field value
func (o *AIAgentProviderSourcePriorityV2) SetPriority(v int32) {
	o.Priority = v
}

// GetProviderId returns the ProviderId field value if set, zero value otherwise.
func (o *AIAgentProviderSourcePriorityV2) GetProviderId() string {
	if o == nil || IsNil(o.ProviderId) {
		var ret string
		return ret
	}
	return *o.ProviderId
}

// GetProviderIdOk returns a tuple with the ProviderId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderSourcePriorityV2) GetProviderIdOk() (*string, bool) {
	if o == nil || IsNil(o.ProviderId) {
		return nil, false
	}
	return o.ProviderId, true
}

// HasProviderId returns a boolean if a field has been set.
func (o *AIAgentProviderSourcePriorityV2) HasProviderId() bool {
	if o != nil && !IsNil(o.ProviderId) {
		return true
	}

	return false
}

// SetProviderId gets a reference to the given string and assigns it to the ProviderId field.
func (o *AIAgentProviderSourcePriorityV2) SetProviderId(v string) {
	o.ProviderId = &v
}

func (o AIAgentProviderSourcePriorityV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderSourcePriorityV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.EnabledPlatforms) {
		toSerialize["enabledPlatforms"] = o.EnabledPlatforms
	}
	toSerialize["id"] = o.Id
	toSerialize["priority"] = o.Priority
	if !IsNil(o.ProviderId) {
		toSerialize["providerId"] = o.ProviderId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderSourcePriorityV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"id",
		"priority",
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

	varAIAgentProviderSourcePriorityV2 := _AIAgentProviderSourcePriorityV2{}

	err = json.Unmarshal(data, &varAIAgentProviderSourcePriorityV2)

	if err != nil {
		return err
	}

	*o = AIAgentProviderSourcePriorityV2(varAIAgentProviderSourcePriorityV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "enabledPlatforms")
		delete(additionalProperties, "id")
		delete(additionalProperties, "priority")
		delete(additionalProperties, "providerId")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderSourcePriorityV2 struct {
	value *AIAgentProviderSourcePriorityV2
	isSet bool
}

func (v NullableAIAgentProviderSourcePriorityV2) Get() *AIAgentProviderSourcePriorityV2 {
	return v.value
}

func (v *NullableAIAgentProviderSourcePriorityV2) Set(val *AIAgentProviderSourcePriorityV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderSourcePriorityV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderSourcePriorityV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderSourcePriorityV2(val *AIAgentProviderSourcePriorityV2) *NullableAIAgentProviderSourcePriorityV2 {
	return &NullableAIAgentProviderSourcePriorityV2{value: val, isSet: true}
}

func (v NullableAIAgentProviderSourcePriorityV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderSourcePriorityV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
