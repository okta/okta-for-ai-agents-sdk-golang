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

// checks if the AgentGatewayProfile type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewayProfile{}

// AgentGatewayProfile Admin-editable profile for the agent gateway
type AgentGatewayProfile struct {
	// Description of the agent gateway
	Description *string `json:"description,omitempty"`
	// Human-readable display name for the agent gateway
	DisplayName          *string `json:"displayName,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewayProfile AgentGatewayProfile

// NewAgentGatewayProfile instantiates a new AgentGatewayProfile object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewayProfile() *AgentGatewayProfile {
	this := AgentGatewayProfile{}
	return &this
}

// NewAgentGatewayProfileWithDefaults instantiates a new AgentGatewayProfile object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewayProfileWithDefaults() *AgentGatewayProfile {
	this := AgentGatewayProfile{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *AgentGatewayProfile) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayProfile) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *AgentGatewayProfile) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *AgentGatewayProfile) SetDescription(v string) {
	o.Description = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *AgentGatewayProfile) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayProfile) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *AgentGatewayProfile) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *AgentGatewayProfile) SetDisplayName(v string) {
	o.DisplayName = &v
}

func (o AgentGatewayProfile) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewayProfile) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewayProfile) UnmarshalJSON(data []byte) (err error) {
	varAgentGatewayProfile := _AgentGatewayProfile{}

	err = json.Unmarshal(data, &varAgentGatewayProfile)

	if err != nil {
		return err
	}

	*o = AgentGatewayProfile(varAgentGatewayProfile)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "description")
		delete(additionalProperties, "displayName")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewayProfile struct {
	value *AgentGatewayProfile
	isSet bool
}

func (v NullableAgentGatewayProfile) Get() *AgentGatewayProfile {
	return v.value
}

func (v *NullableAgentGatewayProfile) Set(val *AgentGatewayProfile) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewayProfile) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewayProfile) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewayProfile(val *AgentGatewayProfile) *NullableAgentGatewayProfile {
	return &NullableAgentGatewayProfile{value: val, isSet: true}
}

func (v NullableAgentGatewayProfile) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewayProfile) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
