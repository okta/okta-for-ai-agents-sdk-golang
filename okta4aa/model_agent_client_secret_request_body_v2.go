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

// checks if the AgentClientSecretRequestBodyV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentClientSecretRequestBodyV2{}

// AgentClientSecretRequestBodyV2 struct for AgentClientSecretRequestBodyV2
type AgentClientSecretRequestBodyV2 struct {
	// The client secret string. If not provided, Okta generates a secure random secret.
	ClientSecret *string `json:"client_secret,omitempty"`
	// Status of the client secret
	Status               *string `json:"status,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentClientSecretRequestBodyV2 AgentClientSecretRequestBodyV2

// NewAgentClientSecretRequestBodyV2 instantiates a new AgentClientSecretRequestBodyV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentClientSecretRequestBodyV2() *AgentClientSecretRequestBodyV2 {
	this := AgentClientSecretRequestBodyV2{}
	return &this
}

// NewAgentClientSecretRequestBodyV2WithDefaults instantiates a new AgentClientSecretRequestBodyV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentClientSecretRequestBodyV2WithDefaults() *AgentClientSecretRequestBodyV2 {
	this := AgentClientSecretRequestBodyV2{}
	return &this
}

// GetClientSecret returns the ClientSecret field value if set, zero value otherwise.
func (o *AgentClientSecretRequestBodyV2) GetClientSecret() string {
	if o == nil || IsNil(o.ClientSecret) {
		var ret string
		return ret
	}
	return *o.ClientSecret
}

// GetClientSecretOk returns a tuple with the ClientSecret field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentClientSecretRequestBodyV2) GetClientSecretOk() (*string, bool) {
	if o == nil || IsNil(o.ClientSecret) {
		return nil, false
	}
	return o.ClientSecret, true
}

// HasClientSecret returns a boolean if a field has been set.
func (o *AgentClientSecretRequestBodyV2) HasClientSecret() bool {
	if o != nil && !IsNil(o.ClientSecret) {
		return true
	}

	return false
}

// SetClientSecret gets a reference to the given string and assigns it to the ClientSecret field.
func (o *AgentClientSecretRequestBodyV2) SetClientSecret(v string) {
	o.ClientSecret = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *AgentClientSecretRequestBodyV2) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentClientSecretRequestBodyV2) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *AgentClientSecretRequestBodyV2) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *AgentClientSecretRequestBodyV2) SetStatus(v string) {
	o.Status = &v
}

func (o AgentClientSecretRequestBodyV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentClientSecretRequestBodyV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ClientSecret) {
		toSerialize["client_secret"] = o.ClientSecret
	}
	if !IsNil(o.Status) {
		toSerialize["status"] = o.Status
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentClientSecretRequestBodyV2) UnmarshalJSON(data []byte) (err error) {
	varAgentClientSecretRequestBodyV2 := _AgentClientSecretRequestBodyV2{}

	err = json.Unmarshal(data, &varAgentClientSecretRequestBodyV2)

	if err != nil {
		return err
	}

	*o = AgentClientSecretRequestBodyV2(varAgentClientSecretRequestBodyV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "client_secret")
		delete(additionalProperties, "status")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentClientSecretRequestBodyV2 struct {
	value *AgentClientSecretRequestBodyV2
	isSet bool
}

func (v NullableAgentClientSecretRequestBodyV2) Get() *AgentClientSecretRequestBodyV2 {
	return v.value
}

func (v *NullableAgentClientSecretRequestBodyV2) Set(val *AgentClientSecretRequestBodyV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentClientSecretRequestBodyV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentClientSecretRequestBodyV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentClientSecretRequestBodyV2(val *AgentClientSecretRequestBodyV2) *NullableAgentClientSecretRequestBodyV2 {
	return &NullableAgentClientSecretRequestBodyV2{value: val, isSet: true}
}

func (v NullableAgentClientSecretRequestBodyV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentClientSecretRequestBodyV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
