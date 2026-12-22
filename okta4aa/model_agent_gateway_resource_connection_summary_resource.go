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

// checks if the AgentGatewayResourceConnectionSummaryResource type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewayResourceConnectionSummaryResource{}

// AgentGatewayResourceConnectionSummaryResource Minimal summary of the resource this connection targets.
type AgentGatewayResourceConnectionSummaryResource struct {
	// ID of the third-party MCP server this connection targets.
	McpServerId *string `json:"mcpServerId,omitempty"`
	// Display name of the third-party MCP server this connection targets.
	Name                 *string `json:"name,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewayResourceConnectionSummaryResource AgentGatewayResourceConnectionSummaryResource

// NewAgentGatewayResourceConnectionSummaryResource instantiates a new AgentGatewayResourceConnectionSummaryResource object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewayResourceConnectionSummaryResource() *AgentGatewayResourceConnectionSummaryResource {
	this := AgentGatewayResourceConnectionSummaryResource{}
	return &this
}

// NewAgentGatewayResourceConnectionSummaryResourceWithDefaults instantiates a new AgentGatewayResourceConnectionSummaryResource object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewayResourceConnectionSummaryResourceWithDefaults() *AgentGatewayResourceConnectionSummaryResource {
	this := AgentGatewayResourceConnectionSummaryResource{}
	return &this
}

// GetMcpServerId returns the McpServerId field value if set, zero value otherwise.
func (o *AgentGatewayResourceConnectionSummaryResource) GetMcpServerId() string {
	if o == nil || IsNil(o.McpServerId) {
		var ret string
		return ret
	}
	return *o.McpServerId
}

// GetMcpServerIdOk returns a tuple with the McpServerId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayResourceConnectionSummaryResource) GetMcpServerIdOk() (*string, bool) {
	if o == nil || IsNil(o.McpServerId) {
		return nil, false
	}
	return o.McpServerId, true
}

// HasMcpServerId returns a boolean if a field has been set.
func (o *AgentGatewayResourceConnectionSummaryResource) HasMcpServerId() bool {
	if o != nil && !IsNil(o.McpServerId) {
		return true
	}

	return false
}

// SetMcpServerId gets a reference to the given string and assigns it to the McpServerId field.
func (o *AgentGatewayResourceConnectionSummaryResource) SetMcpServerId(v string) {
	o.McpServerId = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *AgentGatewayResourceConnectionSummaryResource) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayResourceConnectionSummaryResource) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *AgentGatewayResourceConnectionSummaryResource) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *AgentGatewayResourceConnectionSummaryResource) SetName(v string) {
	o.Name = &v
}

func (o AgentGatewayResourceConnectionSummaryResource) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewayResourceConnectionSummaryResource) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.McpServerId) {
		toSerialize["mcpServerId"] = o.McpServerId
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewayResourceConnectionSummaryResource) UnmarshalJSON(data []byte) (err error) {
	varAgentGatewayResourceConnectionSummaryResource := _AgentGatewayResourceConnectionSummaryResource{}

	err = json.Unmarshal(data, &varAgentGatewayResourceConnectionSummaryResource)

	if err != nil {
		return err
	}

	*o = AgentGatewayResourceConnectionSummaryResource(varAgentGatewayResourceConnectionSummaryResource)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "mcpServerId")
		delete(additionalProperties, "name")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewayResourceConnectionSummaryResource struct {
	value *AgentGatewayResourceConnectionSummaryResource
	isSet bool
}

func (v NullableAgentGatewayResourceConnectionSummaryResource) Get() *AgentGatewayResourceConnectionSummaryResource {
	return v.value
}

func (v *NullableAgentGatewayResourceConnectionSummaryResource) Set(val *AgentGatewayResourceConnectionSummaryResource) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewayResourceConnectionSummaryResource) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewayResourceConnectionSummaryResource) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewayResourceConnectionSummaryResource(val *AgentGatewayResourceConnectionSummaryResource) *NullableAgentGatewayResourceConnectionSummaryResource {
	return &NullableAgentGatewayResourceConnectionSummaryResource{value: val, isSet: true}
}

func (v NullableAgentGatewayResourceConnectionSummaryResource) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewayResourceConnectionSummaryResource) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
