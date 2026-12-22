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

// checks if the CreateAIAgentProviderRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateAIAgentProviderRequestV2{}

// CreateAIAgentProviderRequestV2 The request to create an AI agent provider
type CreateAIAgentProviderRequestV2 struct {
	// Provider-specific configuration used to connect to the AI agent provider and import agents. The properties depend on the type of the source.
	Configuration map[string]interface{} `json:"configuration"`
	Owners        *Owners                `json:"owners,omitempty"`
	Schedule      *Schedule              `json:"schedule,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the source
	SourceOrn string                `json:"sourceOrn"`
	Stage     *AIAgentProviderStage `json:"stage,omitempty"`
	// Expression to uniquely identify imported agents. If not provided, the default behavior is to use the agent's external ID as the unique identifier.
	DeDupExpression      *string `json:"deDupExpression,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _CreateAIAgentProviderRequestV2 CreateAIAgentProviderRequestV2

// NewCreateAIAgentProviderRequestV2 instantiates a new CreateAIAgentProviderRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateAIAgentProviderRequestV2(configuration map[string]interface{}, sourceOrn string) *CreateAIAgentProviderRequestV2 {
	this := CreateAIAgentProviderRequestV2{}
	this.Configuration = configuration
	this.SourceOrn = sourceOrn
	return &this
}

// NewCreateAIAgentProviderRequestV2WithDefaults instantiates a new CreateAIAgentProviderRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateAIAgentProviderRequestV2WithDefaults() *CreateAIAgentProviderRequestV2 {
	this := CreateAIAgentProviderRequestV2{}
	return &this
}

// GetConfiguration returns the Configuration field value
func (o *CreateAIAgentProviderRequestV2) GetConfiguration() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}

	return o.Configuration
}

// GetConfigurationOk returns a tuple with the Configuration field value
// and a boolean to check if the value has been set.
func (o *CreateAIAgentProviderRequestV2) GetConfigurationOk() (map[string]interface{}, bool) {
	if o == nil {
		return map[string]interface{}{}, false
	}
	return o.Configuration, true
}

// SetConfiguration sets field value
func (o *CreateAIAgentProviderRequestV2) SetConfiguration(v map[string]interface{}) {
	o.Configuration = v
}

// GetOwners returns the Owners field value if set, zero value otherwise.
func (o *CreateAIAgentProviderRequestV2) GetOwners() Owners {
	if o == nil || IsNil(o.Owners) {
		var ret Owners
		return ret
	}
	return *o.Owners
}

// GetOwnersOk returns a tuple with the Owners field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateAIAgentProviderRequestV2) GetOwnersOk() (*Owners, bool) {
	if o == nil || IsNil(o.Owners) {
		return nil, false
	}
	return o.Owners, true
}

// HasOwners returns a boolean if a field has been set.
func (o *CreateAIAgentProviderRequestV2) HasOwners() bool {
	if o != nil && !IsNil(o.Owners) {
		return true
	}

	return false
}

// SetOwners gets a reference to the given Owners and assigns it to the Owners field.
func (o *CreateAIAgentProviderRequestV2) SetOwners(v Owners) {
	o.Owners = &v
}

// GetSchedule returns the Schedule field value if set, zero value otherwise.
func (o *CreateAIAgentProviderRequestV2) GetSchedule() Schedule {
	if o == nil || IsNil(o.Schedule) {
		var ret Schedule
		return ret
	}
	return *o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateAIAgentProviderRequestV2) GetScheduleOk() (*Schedule, bool) {
	if o == nil || IsNil(o.Schedule) {
		return nil, false
	}
	return o.Schedule, true
}

// HasSchedule returns a boolean if a field has been set.
func (o *CreateAIAgentProviderRequestV2) HasSchedule() bool {
	if o != nil && !IsNil(o.Schedule) {
		return true
	}

	return false
}

// SetSchedule gets a reference to the given Schedule and assigns it to the Schedule field.
func (o *CreateAIAgentProviderRequestV2) SetSchedule(v Schedule) {
	o.Schedule = &v
}

// GetSourceOrn returns the SourceOrn field value
func (o *CreateAIAgentProviderRequestV2) GetSourceOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SourceOrn
}

// GetSourceOrnOk returns a tuple with the SourceOrn field value
// and a boolean to check if the value has been set.
func (o *CreateAIAgentProviderRequestV2) GetSourceOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceOrn, true
}

// SetSourceOrn sets field value
func (o *CreateAIAgentProviderRequestV2) SetSourceOrn(v string) {
	o.SourceOrn = v
}

// GetStage returns the Stage field value if set, zero value otherwise.
func (o *CreateAIAgentProviderRequestV2) GetStage() AIAgentProviderStage {
	if o == nil || IsNil(o.Stage) {
		var ret AIAgentProviderStage
		return ret
	}
	return *o.Stage
}

// GetStageOk returns a tuple with the Stage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateAIAgentProviderRequestV2) GetStageOk() (*AIAgentProviderStage, bool) {
	if o == nil || IsNil(o.Stage) {
		return nil, false
	}
	return o.Stage, true
}

// HasStage returns a boolean if a field has been set.
func (o *CreateAIAgentProviderRequestV2) HasStage() bool {
	if o != nil && !IsNil(o.Stage) {
		return true
	}

	return false
}

// SetStage gets a reference to the given AIAgentProviderStage and assigns it to the Stage field.
func (o *CreateAIAgentProviderRequestV2) SetStage(v AIAgentProviderStage) {
	o.Stage = &v
}

// GetDeDupExpression returns the DeDupExpression field value if set, zero value otherwise.
func (o *CreateAIAgentProviderRequestV2) GetDeDupExpression() string {
	if o == nil || IsNil(o.DeDupExpression) {
		var ret string
		return ret
	}
	return *o.DeDupExpression
}

// GetDeDupExpressionOk returns a tuple with the DeDupExpression field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateAIAgentProviderRequestV2) GetDeDupExpressionOk() (*string, bool) {
	if o == nil || IsNil(o.DeDupExpression) {
		return nil, false
	}
	return o.DeDupExpression, true
}

// HasDeDupExpression returns a boolean if a field has been set.
func (o *CreateAIAgentProviderRequestV2) HasDeDupExpression() bool {
	if o != nil && !IsNil(o.DeDupExpression) {
		return true
	}

	return false
}

// SetDeDupExpression gets a reference to the given string and assigns it to the DeDupExpression field.
func (o *CreateAIAgentProviderRequestV2) SetDeDupExpression(v string) {
	o.DeDupExpression = &v
}

func (o CreateAIAgentProviderRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateAIAgentProviderRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["configuration"] = o.Configuration
	if !IsNil(o.Owners) {
		toSerialize["owners"] = o.Owners
	}
	if !IsNil(o.Schedule) {
		toSerialize["schedule"] = o.Schedule
	}
	toSerialize["sourceOrn"] = o.SourceOrn
	if !IsNil(o.Stage) {
		toSerialize["stage"] = o.Stage
	}
	if !IsNil(o.DeDupExpression) {
		toSerialize["deDupExpression"] = o.DeDupExpression
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CreateAIAgentProviderRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"configuration",
		"sourceOrn",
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

	varCreateAIAgentProviderRequestV2 := _CreateAIAgentProviderRequestV2{}

	err = json.Unmarshal(data, &varCreateAIAgentProviderRequestV2)

	if err != nil {
		return err
	}

	*o = CreateAIAgentProviderRequestV2(varCreateAIAgentProviderRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "configuration")
		delete(additionalProperties, "owners")
		delete(additionalProperties, "schedule")
		delete(additionalProperties, "sourceOrn")
		delete(additionalProperties, "stage")
		delete(additionalProperties, "deDupExpression")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCreateAIAgentProviderRequestV2 struct {
	value *CreateAIAgentProviderRequestV2
	isSet bool
}

func (v NullableCreateAIAgentProviderRequestV2) Get() *CreateAIAgentProviderRequestV2 {
	return v.value
}

func (v *NullableCreateAIAgentProviderRequestV2) Set(val *CreateAIAgentProviderRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateAIAgentProviderRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateAIAgentProviderRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateAIAgentProviderRequestV2(val *CreateAIAgentProviderRequestV2) *NullableCreateAIAgentProviderRequestV2 {
	return &NullableCreateAIAgentProviderRequestV2{value: val, isSet: true}
}

func (v NullableCreateAIAgentProviderRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateAIAgentProviderRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
