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

// checks if the AgentJwksUriResponseV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentJwksUriResponseV2{}

// AgentJwksUriResponseV2 struct for AgentJwksUriResponseV2
type AgentJwksUriResponseV2 struct {
	// The stored JWKS URI.
	JwksUri              *string `json:"jwks_uri,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentJwksUriResponseV2 AgentJwksUriResponseV2

// NewAgentJwksUriResponseV2 instantiates a new AgentJwksUriResponseV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentJwksUriResponseV2() *AgentJwksUriResponseV2 {
	this := AgentJwksUriResponseV2{}
	return &this
}

// NewAgentJwksUriResponseV2WithDefaults instantiates a new AgentJwksUriResponseV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentJwksUriResponseV2WithDefaults() *AgentJwksUriResponseV2 {
	this := AgentJwksUriResponseV2{}
	return &this
}

// GetJwksUri returns the JwksUri field value if set, zero value otherwise.
func (o *AgentJwksUriResponseV2) GetJwksUri() string {
	if o == nil || IsNil(o.JwksUri) {
		var ret string
		return ret
	}
	return *o.JwksUri
}

// GetJwksUriOk returns a tuple with the JwksUri field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentJwksUriResponseV2) GetJwksUriOk() (*string, bool) {
	if o == nil || IsNil(o.JwksUri) {
		return nil, false
	}
	return o.JwksUri, true
}

// HasJwksUri returns a boolean if a field has been set.
func (o *AgentJwksUriResponseV2) HasJwksUri() bool {
	if o != nil && !IsNil(o.JwksUri) {
		return true
	}

	return false
}

// SetJwksUri gets a reference to the given string and assigns it to the JwksUri field.
func (o *AgentJwksUriResponseV2) SetJwksUri(v string) {
	o.JwksUri = &v
}

func (o AgentJwksUriResponseV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentJwksUriResponseV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.JwksUri) {
		toSerialize["jwks_uri"] = o.JwksUri
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentJwksUriResponseV2) UnmarshalJSON(data []byte) (err error) {
	varAgentJwksUriResponseV2 := _AgentJwksUriResponseV2{}

	err = json.Unmarshal(data, &varAgentJwksUriResponseV2)

	if err != nil {
		return err
	}

	*o = AgentJwksUriResponseV2(varAgentJwksUriResponseV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "jwks_uri")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentJwksUriResponseV2 struct {
	value *AgentJwksUriResponseV2
	isSet bool
}

func (v NullableAgentJwksUriResponseV2) Get() *AgentJwksUriResponseV2 {
	return v.value
}

func (v *NullableAgentJwksUriResponseV2) Set(val *AgentJwksUriResponseV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentJwksUriResponseV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentJwksUriResponseV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentJwksUriResponseV2(val *AgentJwksUriResponseV2) *NullableAgentJwksUriResponseV2 {
	return &NullableAgentJwksUriResponseV2{value: val, isSet: true}
}

func (v NullableAgentJwksUriResponseV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentJwksUriResponseV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
