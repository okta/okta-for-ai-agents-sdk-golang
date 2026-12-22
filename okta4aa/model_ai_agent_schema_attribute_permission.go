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

// checks if the AIAgentSchemaAttributePermission type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentSchemaAttributePermission{}

// AIAgentSchemaAttributePermission struct for AIAgentSchemaAttributePermission
type AIAgentSchemaAttributePermission struct {
	// Allowed action for the property
	Action *string `json:"action,omitempty"`
	// Security principal
	Principal            *string `json:"principal,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentSchemaAttributePermission AIAgentSchemaAttributePermission

// NewAIAgentSchemaAttributePermission instantiates a new AIAgentSchemaAttributePermission object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentSchemaAttributePermission() *AIAgentSchemaAttributePermission {
	this := AIAgentSchemaAttributePermission{}
	return &this
}

// NewAIAgentSchemaAttributePermissionWithDefaults instantiates a new AIAgentSchemaAttributePermission object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentSchemaAttributePermissionWithDefaults() *AIAgentSchemaAttributePermission {
	this := AIAgentSchemaAttributePermission{}
	return &this
}

// GetAction returns the Action field value if set, zero value otherwise.
func (o *AIAgentSchemaAttributePermission) GetAction() string {
	if o == nil || IsNil(o.Action) {
		var ret string
		return ret
	}
	return *o.Action
}

// GetActionOk returns a tuple with the Action field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaAttributePermission) GetActionOk() (*string, bool) {
	if o == nil || IsNil(o.Action) {
		return nil, false
	}
	return o.Action, true
}

// HasAction returns a boolean if a field has been set.
func (o *AIAgentSchemaAttributePermission) HasAction() bool {
	if o != nil && !IsNil(o.Action) {
		return true
	}

	return false
}

// SetAction gets a reference to the given string and assigns it to the Action field.
func (o *AIAgentSchemaAttributePermission) SetAction(v string) {
	o.Action = &v
}

// GetPrincipal returns the Principal field value if set, zero value otherwise.
func (o *AIAgentSchemaAttributePermission) GetPrincipal() string {
	if o == nil || IsNil(o.Principal) {
		var ret string
		return ret
	}
	return *o.Principal
}

// GetPrincipalOk returns a tuple with the Principal field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaAttributePermission) GetPrincipalOk() (*string, bool) {
	if o == nil || IsNil(o.Principal) {
		return nil, false
	}
	return o.Principal, true
}

// HasPrincipal returns a boolean if a field has been set.
func (o *AIAgentSchemaAttributePermission) HasPrincipal() bool {
	if o != nil && !IsNil(o.Principal) {
		return true
	}

	return false
}

// SetPrincipal gets a reference to the given string and assigns it to the Principal field.
func (o *AIAgentSchemaAttributePermission) SetPrincipal(v string) {
	o.Principal = &v
}

func (o AIAgentSchemaAttributePermission) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentSchemaAttributePermission) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Action) {
		toSerialize["action"] = o.Action
	}
	if !IsNil(o.Principal) {
		toSerialize["principal"] = o.Principal
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentSchemaAttributePermission) UnmarshalJSON(data []byte) (err error) {
	varAIAgentSchemaAttributePermission := _AIAgentSchemaAttributePermission{}

	err = json.Unmarshal(data, &varAIAgentSchemaAttributePermission)

	if err != nil {
		return err
	}

	*o = AIAgentSchemaAttributePermission(varAIAgentSchemaAttributePermission)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "action")
		delete(additionalProperties, "principal")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentSchemaAttributePermission struct {
	value *AIAgentSchemaAttributePermission
	isSet bool
}

func (v NullableAIAgentSchemaAttributePermission) Get() *AIAgentSchemaAttributePermission {
	return v.value
}

func (v *NullableAIAgentSchemaAttributePermission) Set(val *AIAgentSchemaAttributePermission) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentSchemaAttributePermission) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentSchemaAttributePermission) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentSchemaAttributePermission(val *AIAgentSchemaAttributePermission) *NullableAIAgentSchemaAttributePermission {
	return &NullableAIAgentSchemaAttributePermission{value: val, isSet: true}
}

func (v NullableAIAgentSchemaAttributePermission) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentSchemaAttributePermission) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
