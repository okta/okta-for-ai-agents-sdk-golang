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

// checks if the AgentCredentialLinksV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentCredentialLinksV2{}

// AgentCredentialLinksV2 Discoverable resources related to the credential
type AgentCredentialLinksV2 struct {
	// URL to activate this credential
	Activate *string `json:"activate,omitempty"`
	// URL to deactivate this credential
	Deactivate *string `json:"deactivate,omitempty"`
	// URL to delete this credential
	Delete               *string `json:"delete,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentCredentialLinksV2 AgentCredentialLinksV2

// NewAgentCredentialLinksV2 instantiates a new AgentCredentialLinksV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentCredentialLinksV2() *AgentCredentialLinksV2 {
	this := AgentCredentialLinksV2{}
	return &this
}

// NewAgentCredentialLinksV2WithDefaults instantiates a new AgentCredentialLinksV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentCredentialLinksV2WithDefaults() *AgentCredentialLinksV2 {
	this := AgentCredentialLinksV2{}
	return &this
}

// GetActivate returns the Activate field value if set, zero value otherwise.
func (o *AgentCredentialLinksV2) GetActivate() string {
	if o == nil || IsNil(o.Activate) {
		var ret string
		return ret
	}
	return *o.Activate
}

// GetActivateOk returns a tuple with the Activate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentCredentialLinksV2) GetActivateOk() (*string, bool) {
	if o == nil || IsNil(o.Activate) {
		return nil, false
	}
	return o.Activate, true
}

// HasActivate returns a boolean if a field has been set.
func (o *AgentCredentialLinksV2) HasActivate() bool {
	if o != nil && !IsNil(o.Activate) {
		return true
	}

	return false
}

// SetActivate gets a reference to the given string and assigns it to the Activate field.
func (o *AgentCredentialLinksV2) SetActivate(v string) {
	o.Activate = &v
}

// GetDeactivate returns the Deactivate field value if set, zero value otherwise.
func (o *AgentCredentialLinksV2) GetDeactivate() string {
	if o == nil || IsNil(o.Deactivate) {
		var ret string
		return ret
	}
	return *o.Deactivate
}

// GetDeactivateOk returns a tuple with the Deactivate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentCredentialLinksV2) GetDeactivateOk() (*string, bool) {
	if o == nil || IsNil(o.Deactivate) {
		return nil, false
	}
	return o.Deactivate, true
}

// HasDeactivate returns a boolean if a field has been set.
func (o *AgentCredentialLinksV2) HasDeactivate() bool {
	if o != nil && !IsNil(o.Deactivate) {
		return true
	}

	return false
}

// SetDeactivate gets a reference to the given string and assigns it to the Deactivate field.
func (o *AgentCredentialLinksV2) SetDeactivate(v string) {
	o.Deactivate = &v
}

// GetDelete returns the Delete field value if set, zero value otherwise.
func (o *AgentCredentialLinksV2) GetDelete() string {
	if o == nil || IsNil(o.Delete) {
		var ret string
		return ret
	}
	return *o.Delete
}

// GetDeleteOk returns a tuple with the Delete field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentCredentialLinksV2) GetDeleteOk() (*string, bool) {
	if o == nil || IsNil(o.Delete) {
		return nil, false
	}
	return o.Delete, true
}

// HasDelete returns a boolean if a field has been set.
func (o *AgentCredentialLinksV2) HasDelete() bool {
	if o != nil && !IsNil(o.Delete) {
		return true
	}

	return false
}

// SetDelete gets a reference to the given string and assigns it to the Delete field.
func (o *AgentCredentialLinksV2) SetDelete(v string) {
	o.Delete = &v
}

func (o AgentCredentialLinksV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentCredentialLinksV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Activate) {
		toSerialize["activate"] = o.Activate
	}
	if !IsNil(o.Deactivate) {
		toSerialize["deactivate"] = o.Deactivate
	}
	if !IsNil(o.Delete) {
		toSerialize["delete"] = o.Delete
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentCredentialLinksV2) UnmarshalJSON(data []byte) (err error) {
	varAgentCredentialLinksV2 := _AgentCredentialLinksV2{}

	err = json.Unmarshal(data, &varAgentCredentialLinksV2)

	if err != nil {
		return err
	}

	*o = AgentCredentialLinksV2(varAgentCredentialLinksV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "activate")
		delete(additionalProperties, "deactivate")
		delete(additionalProperties, "delete")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentCredentialLinksV2 struct {
	value *AgentCredentialLinksV2
	isSet bool
}

func (v NullableAgentCredentialLinksV2) Get() *AgentCredentialLinksV2 {
	return v.value
}

func (v *NullableAgentCredentialLinksV2) Set(val *AgentCredentialLinksV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentCredentialLinksV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentCredentialLinksV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentCredentialLinksV2(val *AgentCredentialLinksV2) *NullableAgentCredentialLinksV2 {
	return &NullableAgentCredentialLinksV2{value: val, isSet: true}
}

func (v NullableAgentCredentialLinksV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentCredentialLinksV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
