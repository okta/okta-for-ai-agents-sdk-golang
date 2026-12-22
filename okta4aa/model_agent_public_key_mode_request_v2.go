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

// checks if the AgentPublicKeyModeRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentPublicKeyModeRequestV2{}

// AgentPublicKeyModeRequestV2 Request to set the active public key source mode for an AI agent. Use `JWKS` for inline JWK entries or `JWKS_URI` for an external JWKS endpoint.
type AgentPublicKeyModeRequestV2 struct {
	Mode                 SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType `json:"mode"`
	AdditionalProperties map[string]interface{}
}

type _AgentPublicKeyModeRequestV2 AgentPublicKeyModeRequestV2

// NewAgentPublicKeyModeRequestV2 instantiates a new AgentPublicKeyModeRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentPublicKeyModeRequestV2(mode SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) *AgentPublicKeyModeRequestV2 {
	this := AgentPublicKeyModeRequestV2{}
	this.Mode = mode
	return &this
}

// NewAgentPublicKeyModeRequestV2WithDefaults instantiates a new AgentPublicKeyModeRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentPublicKeyModeRequestV2WithDefaults() *AgentPublicKeyModeRequestV2 {
	this := AgentPublicKeyModeRequestV2{}
	return &this
}

// GetMode returns the Mode field value
func (o *AgentPublicKeyModeRequestV2) GetMode() SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType {
	if o == nil {
		var ret SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType
		return ret
	}

	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *AgentPublicKeyModeRequestV2) GetModeOk() (*SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value
func (o *AgentPublicKeyModeRequestV2) SetMode(v SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) {
	o.Mode = v
}

func (o AgentPublicKeyModeRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentPublicKeyModeRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.Mode) {
		toSerialize["mode"] = o.Mode
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentPublicKeyModeRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"mode",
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

	varAgentPublicKeyModeRequestV2 := _AgentPublicKeyModeRequestV2{}

	err = json.Unmarshal(data, &varAgentPublicKeyModeRequestV2)

	if err != nil {
		return err
	}

	*o = AgentPublicKeyModeRequestV2(varAgentPublicKeyModeRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "mode")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentPublicKeyModeRequestV2 struct {
	value *AgentPublicKeyModeRequestV2
	isSet bool
}

func (v NullableAgentPublicKeyModeRequestV2) Get() *AgentPublicKeyModeRequestV2 {
	return v.value
}

func (v *NullableAgentPublicKeyModeRequestV2) Set(val *AgentPublicKeyModeRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentPublicKeyModeRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentPublicKeyModeRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentPublicKeyModeRequestV2(val *AgentPublicKeyModeRequestV2) *NullableAgentPublicKeyModeRequestV2 {
	return &NullableAgentPublicKeyModeRequestV2{value: val, isSet: true}
}

func (v NullableAgentPublicKeyModeRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentPublicKeyModeRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
