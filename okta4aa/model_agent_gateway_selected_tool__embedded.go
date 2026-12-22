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

// checks if the AgentGatewaySelectedToolEmbedded type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewaySelectedToolEmbedded{}

// AgentGatewaySelectedToolEmbedded Embedded resources. Only included when `?expand=inputSchema` is specified.
type AgentGatewaySelectedToolEmbedded struct {
	// The JSON Schema describing the tool's input parameters
	InputSchema          map[string]interface{} `json:"inputSchema,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewaySelectedToolEmbedded AgentGatewaySelectedToolEmbedded

// NewAgentGatewaySelectedToolEmbedded instantiates a new AgentGatewaySelectedToolEmbedded object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewaySelectedToolEmbedded() *AgentGatewaySelectedToolEmbedded {
	this := AgentGatewaySelectedToolEmbedded{}
	return &this
}

// NewAgentGatewaySelectedToolEmbeddedWithDefaults instantiates a new AgentGatewaySelectedToolEmbedded object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewaySelectedToolEmbeddedWithDefaults() *AgentGatewaySelectedToolEmbedded {
	this := AgentGatewaySelectedToolEmbedded{}
	return &this
}

// GetInputSchema returns the InputSchema field value if set, zero value otherwise.
func (o *AgentGatewaySelectedToolEmbedded) GetInputSchema() map[string]interface{} {
	if o == nil || IsNil(o.InputSchema) {
		var ret map[string]interface{}
		return ret
	}
	return o.InputSchema
}

// GetInputSchemaOk returns a tuple with the InputSchema field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewaySelectedToolEmbedded) GetInputSchemaOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.InputSchema) {
		return map[string]interface{}{}, false
	}
	return o.InputSchema, true
}

// HasInputSchema returns a boolean if a field has been set.
func (o *AgentGatewaySelectedToolEmbedded) HasInputSchema() bool {
	if o != nil && !IsNil(o.InputSchema) {
		return true
	}

	return false
}

// SetInputSchema gets a reference to the given map[string]interface{} and assigns it to the InputSchema field.
func (o *AgentGatewaySelectedToolEmbedded) SetInputSchema(v map[string]interface{}) {
	o.InputSchema = v
}

func (o AgentGatewaySelectedToolEmbedded) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewaySelectedToolEmbedded) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.InputSchema) {
		toSerialize["inputSchema"] = o.InputSchema
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewaySelectedToolEmbedded) UnmarshalJSON(data []byte) (err error) {
	varAgentGatewaySelectedToolEmbedded := _AgentGatewaySelectedToolEmbedded{}

	err = json.Unmarshal(data, &varAgentGatewaySelectedToolEmbedded)

	if err != nil {
		return err
	}

	*o = AgentGatewaySelectedToolEmbedded(varAgentGatewaySelectedToolEmbedded)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "inputSchema")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewaySelectedToolEmbedded struct {
	value *AgentGatewaySelectedToolEmbedded
	isSet bool
}

func (v NullableAgentGatewaySelectedToolEmbedded) Get() *AgentGatewaySelectedToolEmbedded {
	return v.value
}

func (v *NullableAgentGatewaySelectedToolEmbedded) Set(val *AgentGatewaySelectedToolEmbedded) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewaySelectedToolEmbedded) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewaySelectedToolEmbedded) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewaySelectedToolEmbedded(val *AgentGatewaySelectedToolEmbedded) *NullableAgentGatewaySelectedToolEmbedded {
	return &NullableAgentGatewaySelectedToolEmbedded{value: val, isSet: true}
}

func (v NullableAgentGatewaySelectedToolEmbedded) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewaySelectedToolEmbedded) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
