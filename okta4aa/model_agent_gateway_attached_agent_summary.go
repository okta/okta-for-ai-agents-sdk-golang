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

// checks if the AgentGatewayAttachedAgentSummary type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewayAttachedAgentSummary{}

// AgentGatewayAttachedAgentSummary Minimum fields needed to render an attached AI agent in a summary column of the agent gateways list. An agent is \"attached\" when a delegation link exists whose `from` is the gateway's authorization server and whose `clientOrn` is the agent ORN. Full agent details continue to live on the [AI agent get endpoint](#tag/AgentRegistration/operation/getAIAgent).
type AgentGatewayAttachedAgentSummary struct {
	// Unique identifier for the AI agent.
	Id string `json:"id"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the AI agent.
	Orn                  string                                   `json:"orn"`
	Profile              *AgentGatewayAttachedAgentSummaryProfile `json:"profile,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewayAttachedAgentSummary AgentGatewayAttachedAgentSummary

// NewAgentGatewayAttachedAgentSummary instantiates a new AgentGatewayAttachedAgentSummary object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewayAttachedAgentSummary(id string, orn string) *AgentGatewayAttachedAgentSummary {
	this := AgentGatewayAttachedAgentSummary{}
	this.Id = id
	this.Orn = orn
	return &this
}

// NewAgentGatewayAttachedAgentSummaryWithDefaults instantiates a new AgentGatewayAttachedAgentSummary object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewayAttachedAgentSummaryWithDefaults() *AgentGatewayAttachedAgentSummary {
	this := AgentGatewayAttachedAgentSummary{}
	return &this
}

// GetId returns the Id field value
func (o *AgentGatewayAttachedAgentSummary) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayAttachedAgentSummary) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AgentGatewayAttachedAgentSummary) SetId(v string) {
	o.Id = v
}

// GetOrn returns the Orn field value
func (o *AgentGatewayAttachedAgentSummary) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayAttachedAgentSummary) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *AgentGatewayAttachedAgentSummary) SetOrn(v string) {
	o.Orn = v
}

// GetProfile returns the Profile field value if set, zero value otherwise.
func (o *AgentGatewayAttachedAgentSummary) GetProfile() AgentGatewayAttachedAgentSummaryProfile {
	if o == nil || IsNil(o.Profile) {
		var ret AgentGatewayAttachedAgentSummaryProfile
		return ret
	}
	return *o.Profile
}

// GetProfileOk returns a tuple with the Profile field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayAttachedAgentSummary) GetProfileOk() (*AgentGatewayAttachedAgentSummaryProfile, bool) {
	if o == nil || IsNil(o.Profile) {
		return nil, false
	}
	return o.Profile, true
}

// HasProfile returns a boolean if a field has been set.
func (o *AgentGatewayAttachedAgentSummary) HasProfile() bool {
	if o != nil && !IsNil(o.Profile) {
		return true
	}

	return false
}

// SetProfile gets a reference to the given AgentGatewayAttachedAgentSummaryProfile and assigns it to the Profile field.
func (o *AgentGatewayAttachedAgentSummary) SetProfile(v AgentGatewayAttachedAgentSummaryProfile) {
	o.Profile = &v
}

func (o AgentGatewayAttachedAgentSummary) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewayAttachedAgentSummary) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.Id
	toSerialize["orn"] = o.Orn
	if !IsNil(o.Profile) {
		toSerialize["profile"] = o.Profile
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewayAttachedAgentSummary) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"id",
		"orn",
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

	varAgentGatewayAttachedAgentSummary := _AgentGatewayAttachedAgentSummary{}

	err = json.Unmarshal(data, &varAgentGatewayAttachedAgentSummary)

	if err != nil {
		return err
	}

	*o = AgentGatewayAttachedAgentSummary(varAgentGatewayAttachedAgentSummary)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "id")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "profile")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewayAttachedAgentSummary struct {
	value *AgentGatewayAttachedAgentSummary
	isSet bool
}

func (v NullableAgentGatewayAttachedAgentSummary) Get() *AgentGatewayAttachedAgentSummary {
	return v.value
}

func (v *NullableAgentGatewayAttachedAgentSummary) Set(val *AgentGatewayAttachedAgentSummary) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewayAttachedAgentSummary) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewayAttachedAgentSummary) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewayAttachedAgentSummary(val *AgentGatewayAttachedAgentSummary) *NullableAgentGatewayAttachedAgentSummary {
	return &NullableAgentGatewayAttachedAgentSummary{value: val, isSet: true}
}

func (v NullableAgentGatewayAttachedAgentSummary) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewayAttachedAgentSummary) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
