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

// checks if the AgentCredentialListLinksV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentCredentialListLinksV2{}

// AgentCredentialListLinksV2 Discoverable resources related to the credential collection
type AgentCredentialListLinksV2 struct {
	// The URL of the current collection
	Self                 *string `json:"self,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentCredentialListLinksV2 AgentCredentialListLinksV2

// NewAgentCredentialListLinksV2 instantiates a new AgentCredentialListLinksV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentCredentialListLinksV2() *AgentCredentialListLinksV2 {
	this := AgentCredentialListLinksV2{}
	return &this
}

// NewAgentCredentialListLinksV2WithDefaults instantiates a new AgentCredentialListLinksV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentCredentialListLinksV2WithDefaults() *AgentCredentialListLinksV2 {
	this := AgentCredentialListLinksV2{}
	return &this
}

// GetSelf returns the Self field value if set, zero value otherwise.
func (o *AgentCredentialListLinksV2) GetSelf() string {
	if o == nil || IsNil(o.Self) {
		var ret string
		return ret
	}
	return *o.Self
}

// GetSelfOk returns a tuple with the Self field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentCredentialListLinksV2) GetSelfOk() (*string, bool) {
	if o == nil || IsNil(o.Self) {
		return nil, false
	}
	return o.Self, true
}

// HasSelf returns a boolean if a field has been set.
func (o *AgentCredentialListLinksV2) HasSelf() bool {
	if o != nil && !IsNil(o.Self) {
		return true
	}

	return false
}

// SetSelf gets a reference to the given string and assigns it to the Self field.
func (o *AgentCredentialListLinksV2) SetSelf(v string) {
	o.Self = &v
}

func (o AgentCredentialListLinksV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentCredentialListLinksV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Self) {
		toSerialize["self"] = o.Self
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentCredentialListLinksV2) UnmarshalJSON(data []byte) (err error) {
	varAgentCredentialListLinksV2 := _AgentCredentialListLinksV2{}

	err = json.Unmarshal(data, &varAgentCredentialListLinksV2)

	if err != nil {
		return err
	}

	*o = AgentCredentialListLinksV2(varAgentCredentialListLinksV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "self")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentCredentialListLinksV2 struct {
	value *AgentCredentialListLinksV2
	isSet bool
}

func (v NullableAgentCredentialListLinksV2) Get() *AgentCredentialListLinksV2 {
	return v.value
}

func (v *NullableAgentCredentialListLinksV2) Set(val *AgentCredentialListLinksV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentCredentialListLinksV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentCredentialListLinksV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentCredentialListLinksV2(val *AgentCredentialListLinksV2) *NullableAgentCredentialListLinksV2 {
	return &NullableAgentCredentialListLinksV2{value: val, isSet: true}
}

func (v NullableAgentCredentialListLinksV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentCredentialListLinksV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
