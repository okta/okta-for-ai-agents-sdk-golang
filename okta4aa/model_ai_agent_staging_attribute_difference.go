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

// checks if the AIAgentStagingAttributeDifference type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentStagingAttributeDifference{}

// AIAgentStagingAttributeDifference A comparison of a single attribute between the incoming and existing agent
type AIAgentStagingAttributeDifference struct {
	// The name of the compared attribute
	Attribute string `json:"attribute"`
	// The attribute value from the existing agent
	ExistingValue NullableString `json:"existingValue,omitempty"`
	// The attribute value from the incoming agent
	IncomingValue        NullableString                          `json:"incomingValue,omitempty"`
	Status               AIAgentStagingAttributeDifferenceStatus `json:"status"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentStagingAttributeDifference AIAgentStagingAttributeDifference

// NewAIAgentStagingAttributeDifference instantiates a new AIAgentStagingAttributeDifference object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentStagingAttributeDifference(attribute string, status AIAgentStagingAttributeDifferenceStatus) *AIAgentStagingAttributeDifference {
	this := AIAgentStagingAttributeDifference{}
	this.Attribute = attribute
	this.Status = status
	return &this
}

// NewAIAgentStagingAttributeDifferenceWithDefaults instantiates a new AIAgentStagingAttributeDifference object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentStagingAttributeDifferenceWithDefaults() *AIAgentStagingAttributeDifference {
	this := AIAgentStagingAttributeDifference{}
	return &this
}

// GetAttribute returns the Attribute field value
func (o *AIAgentStagingAttributeDifference) GetAttribute() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Attribute
}

// GetAttributeOk returns a tuple with the Attribute field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingAttributeDifference) GetAttributeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attribute, true
}

// SetAttribute sets field value
func (o *AIAgentStagingAttributeDifference) SetAttribute(v string) {
	o.Attribute = v
}

// GetExistingValue returns the ExistingValue field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentStagingAttributeDifference) GetExistingValue() string {
	if o == nil || IsNil(o.ExistingValue.Get()) {
		var ret string
		return ret
	}
	return *o.ExistingValue.Get()
}

// GetExistingValueOk returns a tuple with the ExistingValue field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentStagingAttributeDifference) GetExistingValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExistingValue.Get(), o.ExistingValue.IsSet()
}

// HasExistingValue returns a boolean if a field has been set.
func (o *AIAgentStagingAttributeDifference) HasExistingValue() bool {
	if o != nil && o.ExistingValue.IsSet() {
		return true
	}

	return false
}

// SetExistingValue gets a reference to the given NullableString and assigns it to the ExistingValue field.
func (o *AIAgentStagingAttributeDifference) SetExistingValue(v string) {
	o.ExistingValue.Set(&v)
}

// SetExistingValueNil sets the value for ExistingValue to be an explicit nil
func (o *AIAgentStagingAttributeDifference) SetExistingValueNil() {
	o.ExistingValue.Set(nil)
}

// UnsetExistingValue ensures that no value is present for ExistingValue, not even an explicit nil
func (o *AIAgentStagingAttributeDifference) UnsetExistingValue() {
	o.ExistingValue.Unset()
}

// GetIncomingValue returns the IncomingValue field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentStagingAttributeDifference) GetIncomingValue() string {
	if o == nil || IsNil(o.IncomingValue.Get()) {
		var ret string
		return ret
	}
	return *o.IncomingValue.Get()
}

// GetIncomingValueOk returns a tuple with the IncomingValue field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentStagingAttributeDifference) GetIncomingValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.IncomingValue.Get(), o.IncomingValue.IsSet()
}

// HasIncomingValue returns a boolean if a field has been set.
func (o *AIAgentStagingAttributeDifference) HasIncomingValue() bool {
	if o != nil && o.IncomingValue.IsSet() {
		return true
	}

	return false
}

// SetIncomingValue gets a reference to the given NullableString and assigns it to the IncomingValue field.
func (o *AIAgentStagingAttributeDifference) SetIncomingValue(v string) {
	o.IncomingValue.Set(&v)
}

// SetIncomingValueNil sets the value for IncomingValue to be an explicit nil
func (o *AIAgentStagingAttributeDifference) SetIncomingValueNil() {
	o.IncomingValue.Set(nil)
}

// UnsetIncomingValue ensures that no value is present for IncomingValue, not even an explicit nil
func (o *AIAgentStagingAttributeDifference) UnsetIncomingValue() {
	o.IncomingValue.Unset()
}

// GetStatus returns the Status field value
func (o *AIAgentStagingAttributeDifference) GetStatus() AIAgentStagingAttributeDifferenceStatus {
	if o == nil {
		var ret AIAgentStagingAttributeDifferenceStatus
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *AIAgentStagingAttributeDifference) GetStatusOk() (*AIAgentStagingAttributeDifferenceStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *AIAgentStagingAttributeDifference) SetStatus(v AIAgentStagingAttributeDifferenceStatus) {
	o.Status = v
}

func (o AIAgentStagingAttributeDifference) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentStagingAttributeDifference) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["attribute"] = o.Attribute
	if o.ExistingValue.IsSet() {
		toSerialize["existingValue"] = o.ExistingValue.Get()
	}
	if o.IncomingValue.IsSet() {
		toSerialize["incomingValue"] = o.IncomingValue.Get()
	}
	if !IsZero(o.Status) {
		toSerialize["status"] = o.Status
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentStagingAttributeDifference) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"attribute",
		"status",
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

	varAIAgentStagingAttributeDifference := _AIAgentStagingAttributeDifference{}

	err = json.Unmarshal(data, &varAIAgentStagingAttributeDifference)

	if err != nil {
		return err
	}

	*o = AIAgentStagingAttributeDifference(varAIAgentStagingAttributeDifference)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "attribute")
		delete(additionalProperties, "existingValue")
		delete(additionalProperties, "incomingValue")
		delete(additionalProperties, "status")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentStagingAttributeDifference struct {
	value *AIAgentStagingAttributeDifference
	isSet bool
}

func (v NullableAIAgentStagingAttributeDifference) Get() *AIAgentStagingAttributeDifference {
	return v.value
}

func (v *NullableAIAgentStagingAttributeDifference) Set(val *AIAgentStagingAttributeDifference) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentStagingAttributeDifference) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentStagingAttributeDifference) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentStagingAttributeDifference(val *AIAgentStagingAttributeDifference) *NullableAIAgentStagingAttributeDifference {
	return &NullableAIAgentStagingAttributeDifference{value: val, isSet: true}
}

func (v NullableAIAgentStagingAttributeDifference) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentStagingAttributeDifference) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
