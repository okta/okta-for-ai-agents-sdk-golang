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

// checks if the AgentGatewayResourceConnectionSummary type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewayResourceConnectionSummary{}

// AgentGatewayResourceConnectionSummary Minimum fields needed to render a resource connection in a summary column of the agent gateways list. Full details continue to live on the [connections list endpoint](#tag/VirtualMCPConnections/operation/listVirtualMCPConnections). Fields are inlined here (rather than `$ref`-ed cross-tree) so this schema resolves inside the resource-servers bundle, which doesn't include the ai-agents subtree.
type AgentGatewayResourceConnectionSummary struct {
	// Unique identifier for the resource connection.
	Id string `json:"id"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the resource connection.
	Orn      string                                         `json:"orn"`
	Resource *AgentGatewayResourceConnectionSummaryResource `json:"resource,omitempty"`
	// Status of the resource connection.
	Status               string `json:"status"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewayResourceConnectionSummary AgentGatewayResourceConnectionSummary

// NewAgentGatewayResourceConnectionSummary instantiates a new AgentGatewayResourceConnectionSummary object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewayResourceConnectionSummary(id string, orn string, status string) *AgentGatewayResourceConnectionSummary {
	this := AgentGatewayResourceConnectionSummary{}
	this.Id = id
	this.Orn = orn
	this.Status = status
	return &this
}

// NewAgentGatewayResourceConnectionSummaryWithDefaults instantiates a new AgentGatewayResourceConnectionSummary object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewayResourceConnectionSummaryWithDefaults() *AgentGatewayResourceConnectionSummary {
	this := AgentGatewayResourceConnectionSummary{}
	return &this
}

// GetId returns the Id field value
func (o *AgentGatewayResourceConnectionSummary) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayResourceConnectionSummary) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AgentGatewayResourceConnectionSummary) SetId(v string) {
	o.Id = v
}

// GetOrn returns the Orn field value
func (o *AgentGatewayResourceConnectionSummary) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayResourceConnectionSummary) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *AgentGatewayResourceConnectionSummary) SetOrn(v string) {
	o.Orn = v
}

// GetResource returns the Resource field value if set, zero value otherwise.
func (o *AgentGatewayResourceConnectionSummary) GetResource() AgentGatewayResourceConnectionSummaryResource {
	if o == nil || IsNil(o.Resource) {
		var ret AgentGatewayResourceConnectionSummaryResource
		return ret
	}
	return *o.Resource
}

// GetResourceOk returns a tuple with the Resource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayResourceConnectionSummary) GetResourceOk() (*AgentGatewayResourceConnectionSummaryResource, bool) {
	if o == nil || IsNil(o.Resource) {
		return nil, false
	}
	return o.Resource, true
}

// HasResource returns a boolean if a field has been set.
func (o *AgentGatewayResourceConnectionSummary) HasResource() bool {
	if o != nil && !IsNil(o.Resource) {
		return true
	}

	return false
}

// SetResource gets a reference to the given AgentGatewayResourceConnectionSummaryResource and assigns it to the Resource field.
func (o *AgentGatewayResourceConnectionSummary) SetResource(v AgentGatewayResourceConnectionSummaryResource) {
	o.Resource = &v
}

// GetStatus returns the Status field value
func (o *AgentGatewayResourceConnectionSummary) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayResourceConnectionSummary) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *AgentGatewayResourceConnectionSummary) SetStatus(v string) {
	o.Status = v
}

func (o AgentGatewayResourceConnectionSummary) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewayResourceConnectionSummary) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.Id
	toSerialize["orn"] = o.Orn
	if !IsNil(o.Resource) {
		toSerialize["resource"] = o.Resource
	}
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewayResourceConnectionSummary) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"id",
		"orn",
		"status",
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

	varAgentGatewayResourceConnectionSummary := _AgentGatewayResourceConnectionSummary{}

	err = json.Unmarshal(data, &varAgentGatewayResourceConnectionSummary)

	if err != nil {
		return err
	}

	*o = AgentGatewayResourceConnectionSummary(varAgentGatewayResourceConnectionSummary)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "id")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "resource")
		delete(additionalProperties, "status")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewayResourceConnectionSummary struct {
	value *AgentGatewayResourceConnectionSummary
	isSet bool
}

func (v NullableAgentGatewayResourceConnectionSummary) Get() *AgentGatewayResourceConnectionSummary {
	return v.value
}

func (v *NullableAgentGatewayResourceConnectionSummary) Set(val *AgentGatewayResourceConnectionSummary) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewayResourceConnectionSummary) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewayResourceConnectionSummary) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewayResourceConnectionSummary(val *AgentGatewayResourceConnectionSummary) *NullableAgentGatewayResourceConnectionSummary {
	return &NullableAgentGatewayResourceConnectionSummary{value: val, isSet: true}
}

func (v NullableAgentGatewayResourceConnectionSummary) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewayResourceConnectionSummary) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
