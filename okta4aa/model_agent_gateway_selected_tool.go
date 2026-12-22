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

// checks if the AgentGatewaySelectedTool type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewaySelectedTool{}

// AgentGatewaySelectedTool A tool the admin has selected for exposure through an agent gateway. The tool originates from a resource connection bound to the gateway; the admin may override its name with an alias.
type AgentGatewaySelectedTool struct {
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the connection that provides authentication for the resource server this tool is bound to
	ConnectionOrn string `json:"connectionOrn"`
	// Unique identifier for the selected tool. Use this value in the `{toolId}` path parameter.
	Id      string                   `json:"id"`
	Profile *AgentGatewayToolProfile `json:"profile,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the source tool on the upstream resource server
	SourceOrn string `json:"sourceOrn"`
	// Validity status of the tool relative to the upstream MCP server
	Status               string                            `json:"status"`
	Embedded             *AgentGatewaySelectedToolEmbedded `json:"_embedded,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewaySelectedTool AgentGatewaySelectedTool

// NewAgentGatewaySelectedTool instantiates a new AgentGatewaySelectedTool object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewaySelectedTool(connectionOrn string, id string, sourceOrn string, status string) *AgentGatewaySelectedTool {
	this := AgentGatewaySelectedTool{}
	this.ConnectionOrn = connectionOrn
	this.Id = id
	this.SourceOrn = sourceOrn
	this.Status = status
	return &this
}

// NewAgentGatewaySelectedToolWithDefaults instantiates a new AgentGatewaySelectedTool object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewaySelectedToolWithDefaults() *AgentGatewaySelectedTool {
	this := AgentGatewaySelectedTool{}
	return &this
}

// GetConnectionOrn returns the ConnectionOrn field value
func (o *AgentGatewaySelectedTool) GetConnectionOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ConnectionOrn
}

// GetConnectionOrnOk returns a tuple with the ConnectionOrn field value
// and a boolean to check if the value has been set.
func (o *AgentGatewaySelectedTool) GetConnectionOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ConnectionOrn, true
}

// SetConnectionOrn sets field value
func (o *AgentGatewaySelectedTool) SetConnectionOrn(v string) {
	o.ConnectionOrn = v
}

// GetId returns the Id field value
func (o *AgentGatewaySelectedTool) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AgentGatewaySelectedTool) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AgentGatewaySelectedTool) SetId(v string) {
	o.Id = v
}

// GetProfile returns the Profile field value if set, zero value otherwise.
func (o *AgentGatewaySelectedTool) GetProfile() AgentGatewayToolProfile {
	if o == nil || IsNil(o.Profile) {
		var ret AgentGatewayToolProfile
		return ret
	}
	return *o.Profile
}

// GetProfileOk returns a tuple with the Profile field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewaySelectedTool) GetProfileOk() (*AgentGatewayToolProfile, bool) {
	if o == nil || IsNil(o.Profile) {
		return nil, false
	}
	return o.Profile, true
}

// HasProfile returns a boolean if a field has been set.
func (o *AgentGatewaySelectedTool) HasProfile() bool {
	if o != nil && !IsNil(o.Profile) {
		return true
	}

	return false
}

// SetProfile gets a reference to the given AgentGatewayToolProfile and assigns it to the Profile field.
func (o *AgentGatewaySelectedTool) SetProfile(v AgentGatewayToolProfile) {
	o.Profile = &v
}

// GetSourceOrn returns the SourceOrn field value
func (o *AgentGatewaySelectedTool) GetSourceOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SourceOrn
}

// GetSourceOrnOk returns a tuple with the SourceOrn field value
// and a boolean to check if the value has been set.
func (o *AgentGatewaySelectedTool) GetSourceOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceOrn, true
}

// SetSourceOrn sets field value
func (o *AgentGatewaySelectedTool) SetSourceOrn(v string) {
	o.SourceOrn = v
}

// GetStatus returns the Status field value
func (o *AgentGatewaySelectedTool) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *AgentGatewaySelectedTool) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *AgentGatewaySelectedTool) SetStatus(v string) {
	o.Status = v
}

// GetEmbedded returns the Embedded field value if set, zero value otherwise.
func (o *AgentGatewaySelectedTool) GetEmbedded() AgentGatewaySelectedToolEmbedded {
	if o == nil || IsNil(o.Embedded) {
		var ret AgentGatewaySelectedToolEmbedded
		return ret
	}
	return *o.Embedded
}

// GetEmbeddedOk returns a tuple with the Embedded field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewaySelectedTool) GetEmbeddedOk() (*AgentGatewaySelectedToolEmbedded, bool) {
	if o == nil || IsNil(o.Embedded) {
		return nil, false
	}
	return o.Embedded, true
}

// HasEmbedded returns a boolean if a field has been set.
func (o *AgentGatewaySelectedTool) HasEmbedded() bool {
	if o != nil && !IsNil(o.Embedded) {
		return true
	}

	return false
}

// SetEmbedded gets a reference to the given AgentGatewaySelectedToolEmbedded and assigns it to the Embedded field.
func (o *AgentGatewaySelectedTool) SetEmbedded(v AgentGatewaySelectedToolEmbedded) {
	o.Embedded = &v
}

func (o AgentGatewaySelectedTool) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewaySelectedTool) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["connectionOrn"] = o.ConnectionOrn
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.Profile) {
		toSerialize["profile"] = o.Profile
	}
	toSerialize["sourceOrn"] = o.SourceOrn
	if !IsZero(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !IsNil(o.Embedded) {
		toSerialize["_embedded"] = o.Embedded
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewaySelectedTool) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"connectionOrn",
		"id",
		"sourceOrn",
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

	varAgentGatewaySelectedTool := _AgentGatewaySelectedTool{}

	err = json.Unmarshal(data, &varAgentGatewaySelectedTool)

	if err != nil {
		return err
	}

	*o = AgentGatewaySelectedTool(varAgentGatewaySelectedTool)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "connectionOrn")
		delete(additionalProperties, "id")
		delete(additionalProperties, "profile")
		delete(additionalProperties, "sourceOrn")
		delete(additionalProperties, "status")
		delete(additionalProperties, "_embedded")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewaySelectedTool struct {
	value *AgentGatewaySelectedTool
	isSet bool
}

func (v NullableAgentGatewaySelectedTool) Get() *AgentGatewaySelectedTool {
	return v.value
}

func (v *NullableAgentGatewaySelectedTool) Set(val *AgentGatewaySelectedTool) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewaySelectedTool) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewaySelectedTool) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewaySelectedTool(val *AgentGatewaySelectedTool) *NullableAgentGatewaySelectedTool {
	return &NullableAgentGatewaySelectedTool{value: val, isSet: true}
}

func (v NullableAgentGatewaySelectedTool) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewaySelectedTool) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
