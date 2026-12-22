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

// checks if the AgentGatewayAttachedAgentSummaryProfile type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewayAttachedAgentSummaryProfile{}

// AgentGatewayAttachedAgentSummaryProfile Minimal profile fields for display.
type AgentGatewayAttachedAgentSummaryProfile struct {
	// Display name of the AI agent.
	Name                 *string `json:"name,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewayAttachedAgentSummaryProfile AgentGatewayAttachedAgentSummaryProfile

// NewAgentGatewayAttachedAgentSummaryProfile instantiates a new AgentGatewayAttachedAgentSummaryProfile object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewayAttachedAgentSummaryProfile() *AgentGatewayAttachedAgentSummaryProfile {
	this := AgentGatewayAttachedAgentSummaryProfile{}
	return &this
}

// NewAgentGatewayAttachedAgentSummaryProfileWithDefaults instantiates a new AgentGatewayAttachedAgentSummaryProfile object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewayAttachedAgentSummaryProfileWithDefaults() *AgentGatewayAttachedAgentSummaryProfile {
	this := AgentGatewayAttachedAgentSummaryProfile{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *AgentGatewayAttachedAgentSummaryProfile) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayAttachedAgentSummaryProfile) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *AgentGatewayAttachedAgentSummaryProfile) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *AgentGatewayAttachedAgentSummaryProfile) SetName(v string) {
	o.Name = &v
}

func (o AgentGatewayAttachedAgentSummaryProfile) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewayAttachedAgentSummaryProfile) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewayAttachedAgentSummaryProfile) UnmarshalJSON(data []byte) (err error) {
	varAgentGatewayAttachedAgentSummaryProfile := _AgentGatewayAttachedAgentSummaryProfile{}

	err = json.Unmarshal(data, &varAgentGatewayAttachedAgentSummaryProfile)

	if err != nil {
		return err
	}

	*o = AgentGatewayAttachedAgentSummaryProfile(varAgentGatewayAttachedAgentSummaryProfile)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "name")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewayAttachedAgentSummaryProfile struct {
	value *AgentGatewayAttachedAgentSummaryProfile
	isSet bool
}

func (v NullableAgentGatewayAttachedAgentSummaryProfile) Get() *AgentGatewayAttachedAgentSummaryProfile {
	return v.value
}

func (v *NullableAgentGatewayAttachedAgentSummaryProfile) Set(val *AgentGatewayAttachedAgentSummaryProfile) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewayAttachedAgentSummaryProfile) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewayAttachedAgentSummaryProfile) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewayAttachedAgentSummaryProfile(val *AgentGatewayAttachedAgentSummaryProfile) *NullableAgentGatewayAttachedAgentSummaryProfile {
	return &NullableAgentGatewayAttachedAgentSummaryProfile{value: val, isSet: true}
}

func (v NullableAgentGatewayAttachedAgentSummaryProfile) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewayAttachedAgentSummaryProfile) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
