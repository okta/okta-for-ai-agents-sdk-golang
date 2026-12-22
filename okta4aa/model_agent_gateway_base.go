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
	"time"
)

// checks if the AgentGatewayBase type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewayBase{}

// AgentGatewayBase Base properties of an agent gateway resource
type AgentGatewayBase struct {
	// Timestamp when the agent gateway was created
	Created time.Time `json:"created"`
	// Unique identifier for the agent gateway
	Id string `json:"id"`
	// Timestamp when the agent gateway was last updated
	LastUpdated time.Time `json:"lastUpdated"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the agent gateway
	Orn     string              `json:"orn"`
	Profile AgentGatewayProfile `json:"profile"`
	// Current lifecycle status of the agent gateway
	Status               string `json:"status"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewayBase AgentGatewayBase

// NewAgentGatewayBase instantiates a new AgentGatewayBase object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewayBase(created time.Time, id string, lastUpdated time.Time, orn string, profile AgentGatewayProfile, status string) *AgentGatewayBase {
	this := AgentGatewayBase{}
	this.Created = created
	this.Id = id
	this.LastUpdated = lastUpdated
	this.Orn = orn
	this.Profile = profile
	this.Status = status
	return &this
}

// NewAgentGatewayBaseWithDefaults instantiates a new AgentGatewayBase object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewayBaseWithDefaults() *AgentGatewayBase {
	this := AgentGatewayBase{}
	return &this
}

// GetCreated returns the Created field value
func (o *AgentGatewayBase) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayBase) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *AgentGatewayBase) SetCreated(v time.Time) {
	o.Created = v
}

// GetId returns the Id field value
func (o *AgentGatewayBase) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayBase) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AgentGatewayBase) SetId(v string) {
	o.Id = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *AgentGatewayBase) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayBase) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *AgentGatewayBase) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetOrn returns the Orn field value
func (o *AgentGatewayBase) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayBase) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *AgentGatewayBase) SetOrn(v string) {
	o.Orn = v
}

// GetProfile returns the Profile field value
func (o *AgentGatewayBase) GetProfile() AgentGatewayProfile {
	if o == nil {
		var ret AgentGatewayProfile
		return ret
	}

	return o.Profile
}

// GetProfileOk returns a tuple with the Profile field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayBase) GetProfileOk() (*AgentGatewayProfile, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Profile, true
}

// SetProfile sets field value
func (o *AgentGatewayBase) SetProfile(v AgentGatewayProfile) {
	o.Profile = v
}

// GetStatus returns the Status field value
func (o *AgentGatewayBase) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayBase) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *AgentGatewayBase) SetStatus(v string) {
	o.Status = v
}

func (o AgentGatewayBase) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewayBase) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	if !IsZero(o.Orn) {
		toSerialize["orn"] = o.Orn
	}
	toSerialize["profile"] = o.Profile
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewayBase) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"created",
		"id",
		"lastUpdated",
		"orn",
		"profile",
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

	varAgentGatewayBase := _AgentGatewayBase{}

	err = json.Unmarshal(data, &varAgentGatewayBase)

	if err != nil {
		return err
	}

	*o = AgentGatewayBase(varAgentGatewayBase)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "created")
		delete(additionalProperties, "id")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "profile")
		delete(additionalProperties, "status")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewayBase struct {
	value *AgentGatewayBase
	isSet bool
}

func (v NullableAgentGatewayBase) Get() *AgentGatewayBase {
	return v.value
}

func (v *NullableAgentGatewayBase) Set(val *AgentGatewayBase) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewayBase) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewayBase) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewayBase(val *AgentGatewayBase) *NullableAgentGatewayBase {
	return &NullableAgentGatewayBase{value: val, isSet: true}
}

func (v NullableAgentGatewayBase) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewayBase) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
