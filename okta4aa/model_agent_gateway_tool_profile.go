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

// checks if the AgentGatewayToolProfile type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewayToolProfile{}

// AgentGatewayToolProfile Profile for a tool selected on the agent gateway
type AgentGatewayToolProfile struct {
	// Admin-defined alias that overrides the tool's default name when exposed through the agent gateway
	Alias string `json:"alias"`
	// The description of the tool as reported by the upstream MCP server
	Description *string `json:"description,omitempty"`
	// The name of the tool as reported by the upstream MCP server
	Name                 *string `json:"name,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewayToolProfile AgentGatewayToolProfile

// NewAgentGatewayToolProfile instantiates a new AgentGatewayToolProfile object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewayToolProfile(alias string) *AgentGatewayToolProfile {
	this := AgentGatewayToolProfile{}
	this.Alias = alias
	return &this
}

// NewAgentGatewayToolProfileWithDefaults instantiates a new AgentGatewayToolProfile object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewayToolProfileWithDefaults() *AgentGatewayToolProfile {
	this := AgentGatewayToolProfile{}
	return &this
}

// GetAlias returns the Alias field value
func (o *AgentGatewayToolProfile) GetAlias() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Alias
}

// GetAliasOk returns a tuple with the Alias field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayToolProfile) GetAliasOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Alias, true
}

// SetAlias sets field value
func (o *AgentGatewayToolProfile) SetAlias(v string) {
	o.Alias = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *AgentGatewayToolProfile) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayToolProfile) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *AgentGatewayToolProfile) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *AgentGatewayToolProfile) SetDescription(v string) {
	o.Description = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *AgentGatewayToolProfile) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayToolProfile) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *AgentGatewayToolProfile) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *AgentGatewayToolProfile) SetName(v string) {
	o.Name = &v
}

func (o AgentGatewayToolProfile) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewayToolProfile) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["alias"] = o.Alias
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewayToolProfile) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"alias",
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

	varAgentGatewayToolProfile := _AgentGatewayToolProfile{}

	err = json.Unmarshal(data, &varAgentGatewayToolProfile)

	if err != nil {
		return err
	}

	*o = AgentGatewayToolProfile(varAgentGatewayToolProfile)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "alias")
		delete(additionalProperties, "description")
		delete(additionalProperties, "name")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewayToolProfile struct {
	value *AgentGatewayToolProfile
	isSet bool
}

func (v NullableAgentGatewayToolProfile) Get() *AgentGatewayToolProfile {
	return v.value
}

func (v *NullableAgentGatewayToolProfile) Set(val *AgentGatewayToolProfile) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewayToolProfile) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewayToolProfile) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewayToolProfile(val *AgentGatewayToolProfile) *NullableAgentGatewayToolProfile {
	return &NullableAgentGatewayToolProfile{value: val, isSet: true}
}

func (v NullableAgentGatewayToolProfile) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewayToolProfile) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
