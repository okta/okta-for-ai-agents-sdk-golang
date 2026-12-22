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
)

// checks if the UpdateAIAgentProviderRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &UpdateAIAgentProviderRequestV2{}

// UpdateAIAgentProviderRequestV2 The request to update an AI agent provider
type UpdateAIAgentProviderRequestV2 struct {
	// Provider-specific configuration used to connect to the AI agent provider and import agents. The properties depend on the type of the source.
	Configuration map[string]interface{}                         `json:"configuration,omitempty"`
	Owners        NullableUpdateAIAgentProviderRequestV2Owners   `json:"owners,omitempty"`
	Schedule      NullableUpdateAIAgentProviderRequestV2Schedule `json:"schedule,omitempty"`
	Stage         NullablePatchAIAgentProviderStage              `json:"stage,omitempty"`
	// Expression to uniquely identify imported agents. If not provided, the default behavior is to use the agent's external ID as the unique identifier.
	DeDupExpression      NullableString `json:"deDupExpression,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _UpdateAIAgentProviderRequestV2 UpdateAIAgentProviderRequestV2

// NewUpdateAIAgentProviderRequestV2 instantiates a new UpdateAIAgentProviderRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewUpdateAIAgentProviderRequestV2() *UpdateAIAgentProviderRequestV2 {
	this := UpdateAIAgentProviderRequestV2{}
	return &this
}

// NewUpdateAIAgentProviderRequestV2WithDefaults instantiates a new UpdateAIAgentProviderRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewUpdateAIAgentProviderRequestV2WithDefaults() *UpdateAIAgentProviderRequestV2 {
	this := UpdateAIAgentProviderRequestV2{}
	return &this
}

// GetConfiguration returns the Configuration field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateAIAgentProviderRequestV2) GetConfiguration() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Configuration
}

// GetConfigurationOk returns a tuple with the Configuration field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *UpdateAIAgentProviderRequestV2) GetConfigurationOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.Configuration) {
		return map[string]interface{}{}, false
	}
	return o.Configuration, true
}

// HasConfiguration returns a boolean if a field has been set.
func (o *UpdateAIAgentProviderRequestV2) HasConfiguration() bool {
	if o != nil && !IsNil(o.Configuration) {
		return true
	}

	return false
}

// SetConfiguration gets a reference to the given map[string]interface{} and assigns it to the Configuration field.
func (o *UpdateAIAgentProviderRequestV2) SetConfiguration(v map[string]interface{}) {
	o.Configuration = v
}

// GetOwners returns the Owners field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateAIAgentProviderRequestV2) GetOwners() UpdateAIAgentProviderRequestV2Owners {
	if o == nil || IsNil(o.Owners.Get()) {
		var ret UpdateAIAgentProviderRequestV2Owners
		return ret
	}
	return *o.Owners.Get()
}

// GetOwnersOk returns a tuple with the Owners field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *UpdateAIAgentProviderRequestV2) GetOwnersOk() (*UpdateAIAgentProviderRequestV2Owners, bool) {
	if o == nil {
		return nil, false
	}
	return o.Owners.Get(), o.Owners.IsSet()
}

// HasOwners returns a boolean if a field has been set.
func (o *UpdateAIAgentProviderRequestV2) HasOwners() bool {
	if o != nil && o.Owners.IsSet() {
		return true
	}

	return false
}

// SetOwners gets a reference to the given NullableUpdateAIAgentProviderRequestV2Owners and assigns it to the Owners field.
func (o *UpdateAIAgentProviderRequestV2) SetOwners(v UpdateAIAgentProviderRequestV2Owners) {
	o.Owners.Set(&v)
}

// SetOwnersNil sets the value for Owners to be an explicit nil
func (o *UpdateAIAgentProviderRequestV2) SetOwnersNil() {
	o.Owners.Set(nil)
}

// UnsetOwners ensures that no value is present for Owners, not even an explicit nil
func (o *UpdateAIAgentProviderRequestV2) UnsetOwners() {
	o.Owners.Unset()
}

// GetSchedule returns the Schedule field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateAIAgentProviderRequestV2) GetSchedule() UpdateAIAgentProviderRequestV2Schedule {
	if o == nil || IsNil(o.Schedule.Get()) {
		var ret UpdateAIAgentProviderRequestV2Schedule
		return ret
	}
	return *o.Schedule.Get()
}

// GetScheduleOk returns a tuple with the Schedule field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *UpdateAIAgentProviderRequestV2) GetScheduleOk() (*UpdateAIAgentProviderRequestV2Schedule, bool) {
	if o == nil {
		return nil, false
	}
	return o.Schedule.Get(), o.Schedule.IsSet()
}

// HasSchedule returns a boolean if a field has been set.
func (o *UpdateAIAgentProviderRequestV2) HasSchedule() bool {
	if o != nil && o.Schedule.IsSet() {
		return true
	}

	return false
}

// SetSchedule gets a reference to the given NullableUpdateAIAgentProviderRequestV2Schedule and assigns it to the Schedule field.
func (o *UpdateAIAgentProviderRequestV2) SetSchedule(v UpdateAIAgentProviderRequestV2Schedule) {
	o.Schedule.Set(&v)
}

// SetScheduleNil sets the value for Schedule to be an explicit nil
func (o *UpdateAIAgentProviderRequestV2) SetScheduleNil() {
	o.Schedule.Set(nil)
}

// UnsetSchedule ensures that no value is present for Schedule, not even an explicit nil
func (o *UpdateAIAgentProviderRequestV2) UnsetSchedule() {
	o.Schedule.Unset()
}

// GetStage returns the Stage field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateAIAgentProviderRequestV2) GetStage() PatchAIAgentProviderStage {
	if o == nil || IsNil(o.Stage.Get()) {
		var ret PatchAIAgentProviderStage
		return ret
	}
	return *o.Stage.Get()
}

// GetStageOk returns a tuple with the Stage field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *UpdateAIAgentProviderRequestV2) GetStageOk() (*PatchAIAgentProviderStage, bool) {
	if o == nil {
		return nil, false
	}
	return o.Stage.Get(), o.Stage.IsSet()
}

// HasStage returns a boolean if a field has been set.
func (o *UpdateAIAgentProviderRequestV2) HasStage() bool {
	if o != nil && o.Stage.IsSet() {
		return true
	}

	return false
}

// SetStage gets a reference to the given NullablePatchAIAgentProviderStage and assigns it to the Stage field.
func (o *UpdateAIAgentProviderRequestV2) SetStage(v PatchAIAgentProviderStage) {
	o.Stage.Set(&v)
}

// SetStageNil sets the value for Stage to be an explicit nil
func (o *UpdateAIAgentProviderRequestV2) SetStageNil() {
	o.Stage.Set(nil)
}

// UnsetStage ensures that no value is present for Stage, not even an explicit nil
func (o *UpdateAIAgentProviderRequestV2) UnsetStage() {
	o.Stage.Unset()
}

// GetDeDupExpression returns the DeDupExpression field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateAIAgentProviderRequestV2) GetDeDupExpression() string {
	if o == nil || IsNil(o.DeDupExpression.Get()) {
		var ret string
		return ret
	}
	return *o.DeDupExpression.Get()
}

// GetDeDupExpressionOk returns a tuple with the DeDupExpression field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *UpdateAIAgentProviderRequestV2) GetDeDupExpressionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.DeDupExpression.Get(), o.DeDupExpression.IsSet()
}

// HasDeDupExpression returns a boolean if a field has been set.
func (o *UpdateAIAgentProviderRequestV2) HasDeDupExpression() bool {
	if o != nil && o.DeDupExpression.IsSet() {
		return true
	}

	return false
}

// SetDeDupExpression gets a reference to the given NullableString and assigns it to the DeDupExpression field.
func (o *UpdateAIAgentProviderRequestV2) SetDeDupExpression(v string) {
	o.DeDupExpression.Set(&v)
}

// SetDeDupExpressionNil sets the value for DeDupExpression to be an explicit nil
func (o *UpdateAIAgentProviderRequestV2) SetDeDupExpressionNil() {
	o.DeDupExpression.Set(nil)
}

// UnsetDeDupExpression ensures that no value is present for DeDupExpression, not even an explicit nil
func (o *UpdateAIAgentProviderRequestV2) UnsetDeDupExpression() {
	o.DeDupExpression.Unset()
}

func (o UpdateAIAgentProviderRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o UpdateAIAgentProviderRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if o.Configuration != nil {
		toSerialize["configuration"] = o.Configuration
	}
	if o.Owners.IsSet() {
		toSerialize["owners"] = o.Owners.Get()
	}
	if o.Schedule.IsSet() {
		toSerialize["schedule"] = o.Schedule.Get()
	}
	if o.Stage.IsSet() {
		toSerialize["stage"] = o.Stage.Get()
	}
	if o.DeDupExpression.IsSet() {
		toSerialize["deDupExpression"] = o.DeDupExpression.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *UpdateAIAgentProviderRequestV2) UnmarshalJSON(data []byte) (err error) {
	varUpdateAIAgentProviderRequestV2 := _UpdateAIAgentProviderRequestV2{}

	err = json.Unmarshal(data, &varUpdateAIAgentProviderRequestV2)

	if err != nil {
		return err
	}

	*o = UpdateAIAgentProviderRequestV2(varUpdateAIAgentProviderRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "configuration")
		delete(additionalProperties, "owners")
		delete(additionalProperties, "schedule")
		delete(additionalProperties, "stage")
		delete(additionalProperties, "deDupExpression")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableUpdateAIAgentProviderRequestV2 struct {
	value *UpdateAIAgentProviderRequestV2
	isSet bool
}

func (v NullableUpdateAIAgentProviderRequestV2) Get() *UpdateAIAgentProviderRequestV2 {
	return v.value
}

func (v *NullableUpdateAIAgentProviderRequestV2) Set(val *UpdateAIAgentProviderRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableUpdateAIAgentProviderRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableUpdateAIAgentProviderRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableUpdateAIAgentProviderRequestV2(val *UpdateAIAgentProviderRequestV2) *NullableUpdateAIAgentProviderRequestV2 {
	return &NullableUpdateAIAgentProviderRequestV2{value: val, isSet: true}
}

func (v NullableUpdateAIAgentProviderRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableUpdateAIAgentProviderRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
