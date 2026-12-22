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

// checks if the AgentJsonWebKeyRequestBaseV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentJsonWebKeyRequestBaseV2{}

// AgentJsonWebKeyRequestBaseV2 struct for AgentJsonWebKeyRequestBaseV2
type AgentJsonWebKeyRequestBaseV2 struct {
	// The unique identifier of the JSON Web Key in the AI agent's JSON Web Key Set (JWKS)
	Kid *string `json:"kid,omitempty"`
	// Status of the AI agent JSON Web Key
	Status               *string `json:"status,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentJsonWebKeyRequestBaseV2 AgentJsonWebKeyRequestBaseV2

// NewAgentJsonWebKeyRequestBaseV2 instantiates a new AgentJsonWebKeyRequestBaseV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentJsonWebKeyRequestBaseV2() *AgentJsonWebKeyRequestBaseV2 {
	this := AgentJsonWebKeyRequestBaseV2{}
	var status string = "ACTIVE"
	this.Status = &status
	return &this
}

// NewAgentJsonWebKeyRequestBaseV2WithDefaults instantiates a new AgentJsonWebKeyRequestBaseV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentJsonWebKeyRequestBaseV2WithDefaults() *AgentJsonWebKeyRequestBaseV2 {
	this := AgentJsonWebKeyRequestBaseV2{}
	var status string = "ACTIVE"
	this.Status = &status
	return &this
}

// GetKid returns the Kid field value if set, zero value otherwise.
func (o *AgentJsonWebKeyRequestBaseV2) GetKid() string {
	if o == nil || IsNil(o.Kid) {
		var ret string
		return ret
	}
	return *o.Kid
}

// GetKidOk returns a tuple with the Kid field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentJsonWebKeyRequestBaseV2) GetKidOk() (*string, bool) {
	if o == nil || IsNil(o.Kid) {
		return nil, false
	}
	return o.Kid, true
}

// HasKid returns a boolean if a field has been set.
func (o *AgentJsonWebKeyRequestBaseV2) HasKid() bool {
	if o != nil && !IsNil(o.Kid) {
		return true
	}

	return false
}

// SetKid gets a reference to the given string and assigns it to the Kid field.
func (o *AgentJsonWebKeyRequestBaseV2) SetKid(v string) {
	o.Kid = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *AgentJsonWebKeyRequestBaseV2) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentJsonWebKeyRequestBaseV2) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *AgentJsonWebKeyRequestBaseV2) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *AgentJsonWebKeyRequestBaseV2) SetStatus(v string) {
	o.Status = &v
}

func (o AgentJsonWebKeyRequestBaseV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentJsonWebKeyRequestBaseV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Kid) {
		toSerialize["kid"] = o.Kid
	}
	if !IsNil(o.Status) {
		toSerialize["status"] = o.Status
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentJsonWebKeyRequestBaseV2) UnmarshalJSON(data []byte) (err error) {
	varAgentJsonWebKeyRequestBaseV2 := _AgentJsonWebKeyRequestBaseV2{}

	err = json.Unmarshal(data, &varAgentJsonWebKeyRequestBaseV2)

	if err != nil {
		return err
	}

	*o = AgentJsonWebKeyRequestBaseV2(varAgentJsonWebKeyRequestBaseV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "kid")
		delete(additionalProperties, "status")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentJsonWebKeyRequestBaseV2 struct {
	value *AgentJsonWebKeyRequestBaseV2
	isSet bool
}

func (v NullableAgentJsonWebKeyRequestBaseV2) Get() *AgentJsonWebKeyRequestBaseV2 {
	return v.value
}

func (v *NullableAgentJsonWebKeyRequestBaseV2) Set(val *AgentJsonWebKeyRequestBaseV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentJsonWebKeyRequestBaseV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentJsonWebKeyRequestBaseV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentJsonWebKeyRequestBaseV2(val *AgentJsonWebKeyRequestBaseV2) *NullableAgentJsonWebKeyRequestBaseV2 {
	return &NullableAgentJsonWebKeyRequestBaseV2{value: val, isSet: true}
}

func (v NullableAgentJsonWebKeyRequestBaseV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentJsonWebKeyRequestBaseV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
