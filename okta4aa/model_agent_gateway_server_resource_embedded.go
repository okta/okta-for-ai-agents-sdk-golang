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

// checks if the AgentGatewayServerResourceEmbedded type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewayServerResourceEmbedded{}

// AgentGatewayServerResourceEmbedded Optional embedded resources on the [list endpoint](#tag/AgentGatewayServerResource/operation/listAgentGateways). Populated only when the corresponding value is passed via `?expand`; each supported value adds one key here. Not returned on the single-resource `GET /agent-gateways/{agentGatewayId}` endpoint.
type AgentGatewayServerResourceEmbedded struct {
	// Summary of AI agents allow-listed to call this agent gateway. Present only when `?expand=attachedAgents` is passed. Full agent details live at the [AI agent get endpoint](#tag/AgentRegistration/operation/getAIAgent).
	AttachedAgents []AgentGatewayAttachedAgentSummary `json:"attachedAgents,omitempty"`
	// Summary of resource connections currently bound to this agent gateway. Present only when `?expand=connectedResources` is passed. Full connection details live at the [connections list endpoint](#tag/VirtualMCPConnections/operation/listVirtualMCPConnections).
	ConnectedResources   []AgentGatewayResourceConnectionSummary `json:"connectedResources,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewayServerResourceEmbedded AgentGatewayServerResourceEmbedded

// NewAgentGatewayServerResourceEmbedded instantiates a new AgentGatewayServerResourceEmbedded object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewayServerResourceEmbedded() *AgentGatewayServerResourceEmbedded {
	this := AgentGatewayServerResourceEmbedded{}
	return &this
}

// NewAgentGatewayServerResourceEmbeddedWithDefaults instantiates a new AgentGatewayServerResourceEmbedded object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewayServerResourceEmbeddedWithDefaults() *AgentGatewayServerResourceEmbedded {
	this := AgentGatewayServerResourceEmbedded{}
	return &this
}

// GetAttachedAgents returns the AttachedAgents field value if set, zero value otherwise.
func (o *AgentGatewayServerResourceEmbedded) GetAttachedAgents() []AgentGatewayAttachedAgentSummary {
	if o == nil || IsNil(o.AttachedAgents) {
		var ret []AgentGatewayAttachedAgentSummary
		return ret
	}
	return o.AttachedAgents
}

// GetAttachedAgentsOk returns a tuple with the AttachedAgents field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResourceEmbedded) GetAttachedAgentsOk() ([]AgentGatewayAttachedAgentSummary, bool) {
	if o == nil || IsNil(o.AttachedAgents) {
		return nil, false
	}
	return o.AttachedAgents, true
}

// HasAttachedAgents returns a boolean if a field has been set.
func (o *AgentGatewayServerResourceEmbedded) HasAttachedAgents() bool {
	if o != nil && !IsNil(o.AttachedAgents) {
		return true
	}

	return false
}

// SetAttachedAgents gets a reference to the given []AgentGatewayAttachedAgentSummary and assigns it to the AttachedAgents field.
func (o *AgentGatewayServerResourceEmbedded) SetAttachedAgents(v []AgentGatewayAttachedAgentSummary) {
	o.AttachedAgents = v
}

// GetConnectedResources returns the ConnectedResources field value if set, zero value otherwise.
func (o *AgentGatewayServerResourceEmbedded) GetConnectedResources() []AgentGatewayResourceConnectionSummary {
	if o == nil || IsNil(o.ConnectedResources) {
		var ret []AgentGatewayResourceConnectionSummary
		return ret
	}
	return o.ConnectedResources
}

// GetConnectedResourcesOk returns a tuple with the ConnectedResources field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResourceEmbedded) GetConnectedResourcesOk() ([]AgentGatewayResourceConnectionSummary, bool) {
	if o == nil || IsNil(o.ConnectedResources) {
		return nil, false
	}
	return o.ConnectedResources, true
}

// HasConnectedResources returns a boolean if a field has been set.
func (o *AgentGatewayServerResourceEmbedded) HasConnectedResources() bool {
	if o != nil && !IsNil(o.ConnectedResources) {
		return true
	}

	return false
}

// SetConnectedResources gets a reference to the given []AgentGatewayResourceConnectionSummary and assigns it to the ConnectedResources field.
func (o *AgentGatewayServerResourceEmbedded) SetConnectedResources(v []AgentGatewayResourceConnectionSummary) {
	o.ConnectedResources = v
}

func (o AgentGatewayServerResourceEmbedded) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewayServerResourceEmbedded) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AttachedAgents) {
		toSerialize["attachedAgents"] = o.AttachedAgents
	}
	if !IsNil(o.ConnectedResources) {
		toSerialize["connectedResources"] = o.ConnectedResources
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewayServerResourceEmbedded) UnmarshalJSON(data []byte) (err error) {
	varAgentGatewayServerResourceEmbedded := _AgentGatewayServerResourceEmbedded{}

	err = json.Unmarshal(data, &varAgentGatewayServerResourceEmbedded)

	if err != nil {
		return err
	}

	*o = AgentGatewayServerResourceEmbedded(varAgentGatewayServerResourceEmbedded)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "attachedAgents")
		delete(additionalProperties, "connectedResources")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewayServerResourceEmbedded struct {
	value *AgentGatewayServerResourceEmbedded
	isSet bool
}

func (v NullableAgentGatewayServerResourceEmbedded) Get() *AgentGatewayServerResourceEmbedded {
	return v.value
}

func (v *NullableAgentGatewayServerResourceEmbedded) Set(val *AgentGatewayServerResourceEmbedded) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewayServerResourceEmbedded) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewayServerResourceEmbedded) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewayServerResourceEmbedded(val *AgentGatewayServerResourceEmbedded) *NullableAgentGatewayServerResourceEmbedded {
	return &NullableAgentGatewayServerResourceEmbedded{value: val, isSet: true}
}

func (v NullableAgentGatewayServerResourceEmbedded) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewayServerResourceEmbedded) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
