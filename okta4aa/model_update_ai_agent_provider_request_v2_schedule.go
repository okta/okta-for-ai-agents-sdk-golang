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

// checks if the UpdateAIAgentProviderRequestV2Schedule type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &UpdateAIAgentProviderRequestV2Schedule{}

// UpdateAIAgentProviderRequestV2Schedule struct for UpdateAIAgentProviderRequestV2Schedule
type UpdateAIAgentProviderRequestV2Schedule struct {
	// The schedule of the import in cron format. The frequency must be greater than or equal to 1 hour between imports. Only hourly and weekly cadences are allowed.
	Cron string `json:"cron"`
	// Timezone of where the scheduled import takes place
	Timezone             string `json:"timezone"`
	AdditionalProperties map[string]interface{}
}

type _UpdateAIAgentProviderRequestV2Schedule UpdateAIAgentProviderRequestV2Schedule

// NewUpdateAIAgentProviderRequestV2Schedule instantiates a new UpdateAIAgentProviderRequestV2Schedule object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewUpdateAIAgentProviderRequestV2Schedule(cron string, timezone string) *UpdateAIAgentProviderRequestV2Schedule {
	this := UpdateAIAgentProviderRequestV2Schedule{}
	this.Cron = cron
	this.Timezone = timezone
	return &this
}

// NewUpdateAIAgentProviderRequestV2ScheduleWithDefaults instantiates a new UpdateAIAgentProviderRequestV2Schedule object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewUpdateAIAgentProviderRequestV2ScheduleWithDefaults() *UpdateAIAgentProviderRequestV2Schedule {
	this := UpdateAIAgentProviderRequestV2Schedule{}
	return &this
}

// GetCron returns the Cron field value
func (o *UpdateAIAgentProviderRequestV2Schedule) GetCron() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Cron
}

// GetCronOk returns a tuple with the Cron field value
// and a boolean to check if the value has been set.
func (o *UpdateAIAgentProviderRequestV2Schedule) GetCronOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Cron, true
}

// SetCron sets field value
func (o *UpdateAIAgentProviderRequestV2Schedule) SetCron(v string) {
	o.Cron = v
}

// GetTimezone returns the Timezone field value
func (o *UpdateAIAgentProviderRequestV2Schedule) GetTimezone() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Timezone
}

// GetTimezoneOk returns a tuple with the Timezone field value
// and a boolean to check if the value has been set.
func (o *UpdateAIAgentProviderRequestV2Schedule) GetTimezoneOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Timezone, true
}

// SetTimezone sets field value
func (o *UpdateAIAgentProviderRequestV2Schedule) SetTimezone(v string) {
	o.Timezone = v
}

func (o UpdateAIAgentProviderRequestV2Schedule) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o UpdateAIAgentProviderRequestV2Schedule) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["cron"] = o.Cron
	toSerialize["timezone"] = o.Timezone

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *UpdateAIAgentProviderRequestV2Schedule) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"cron",
		"timezone",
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

	varUpdateAIAgentProviderRequestV2Schedule := _UpdateAIAgentProviderRequestV2Schedule{}

	err = json.Unmarshal(data, &varUpdateAIAgentProviderRequestV2Schedule)

	if err != nil {
		return err
	}

	*o = UpdateAIAgentProviderRequestV2Schedule(varUpdateAIAgentProviderRequestV2Schedule)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "cron")
		delete(additionalProperties, "timezone")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableUpdateAIAgentProviderRequestV2Schedule struct {
	value *UpdateAIAgentProviderRequestV2Schedule
	isSet bool
}

func (v NullableUpdateAIAgentProviderRequestV2Schedule) Get() *UpdateAIAgentProviderRequestV2Schedule {
	return v.value
}

func (v *NullableUpdateAIAgentProviderRequestV2Schedule) Set(val *UpdateAIAgentProviderRequestV2Schedule) {
	v.value = val
	v.isSet = true
}

func (v NullableUpdateAIAgentProviderRequestV2Schedule) IsSet() bool {
	return v.isSet
}

func (v *NullableUpdateAIAgentProviderRequestV2Schedule) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableUpdateAIAgentProviderRequestV2Schedule(val *UpdateAIAgentProviderRequestV2Schedule) *NullableUpdateAIAgentProviderRequestV2Schedule {
	return &NullableUpdateAIAgentProviderRequestV2Schedule{value: val, isSet: true}
}

func (v NullableUpdateAIAgentProviderRequestV2Schedule) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableUpdateAIAgentProviderRequestV2Schedule) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
