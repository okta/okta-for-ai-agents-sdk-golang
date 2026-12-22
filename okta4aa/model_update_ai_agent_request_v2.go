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

// checks if the UpdateAIAgentRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &UpdateAIAgentRequestV2{}

// UpdateAIAgentRequestV2 struct for UpdateAIAgentRequestV2
type UpdateAIAgentRequestV2 struct {
	Profile              AIAgentProfile `json:"profile"`
	AdditionalProperties map[string]interface{}
}

type _UpdateAIAgentRequestV2 UpdateAIAgentRequestV2

// NewUpdateAIAgentRequestV2 instantiates a new UpdateAIAgentRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewUpdateAIAgentRequestV2(profile AIAgentProfile) *UpdateAIAgentRequestV2 {
	this := UpdateAIAgentRequestV2{}
	this.Profile = profile
	return &this
}

// NewUpdateAIAgentRequestV2WithDefaults instantiates a new UpdateAIAgentRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewUpdateAIAgentRequestV2WithDefaults() *UpdateAIAgentRequestV2 {
	this := UpdateAIAgentRequestV2{}
	return &this
}

// GetProfile returns the Profile field value
func (o *UpdateAIAgentRequestV2) GetProfile() AIAgentProfile {
	if o == nil {
		var ret AIAgentProfile
		return ret
	}

	return o.Profile
}

// GetProfileOk returns a tuple with the Profile field value
// and a boolean to check if the value has been set.
func (o *UpdateAIAgentRequestV2) GetProfileOk() (*AIAgentProfile, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Profile, true
}

// SetProfile sets field value
func (o *UpdateAIAgentRequestV2) SetProfile(v AIAgentProfile) {
	o.Profile = v
}

func (o UpdateAIAgentRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o UpdateAIAgentRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["profile"] = o.Profile

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *UpdateAIAgentRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"profile",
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

	varUpdateAIAgentRequestV2 := _UpdateAIAgentRequestV2{}

	err = json.Unmarshal(data, &varUpdateAIAgentRequestV2)

	if err != nil {
		return err
	}

	*o = UpdateAIAgentRequestV2(varUpdateAIAgentRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "profile")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableUpdateAIAgentRequestV2 struct {
	value *UpdateAIAgentRequestV2
	isSet bool
}

func (v NullableUpdateAIAgentRequestV2) Get() *UpdateAIAgentRequestV2 {
	return v.value
}

func (v *NullableUpdateAIAgentRequestV2) Set(val *UpdateAIAgentRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableUpdateAIAgentRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableUpdateAIAgentRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableUpdateAIAgentRequestV2(val *UpdateAIAgentRequestV2) *NullableUpdateAIAgentRequestV2 {
	return &NullableUpdateAIAgentRequestV2{value: val, isSet: true}
}

func (v NullableUpdateAIAgentRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableUpdateAIAgentRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
