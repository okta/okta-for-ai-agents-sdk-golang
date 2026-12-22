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
	"time"
)

// checks if the MCPServerToolDiscoveryV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerToolDiscoveryV2{}

// MCPServerToolDiscoveryV2 A discovery record (tool set) for a third-party MCP server. Each settings record used for discovery gets its own record, so an MCP server with several authorization servers has one discovery per settings record. Owns the `credential` and the enumerated tools. To change the auth type or the settings record, start a new discovery. Admin-facing display metadata and tool curation live on the V2 resource connection that references this discovery.
type MCPServerToolDiscoveryV2 struct {
	Credential MCPServerDiscoveryCredentialV2 `json:"credential"`
	// Reason for the most recent discovery failure. Only present when `status` is `ERROR`.
	ErrorReason *string `json:"errorReason,omitempty"`
	// Unique identifier for the discovery record.
	Id string `json:"id"`
	// Timestamp when discovery last completed successfully. Only present when `status` is `READY`.
	LastDiscoveredAt *time.Time `json:"lastDiscoveredAt,omitempty"`
	// The MCP server this record belongs to.
	McpServerId string `json:"mcpServerId"`
	// Current status of the discovery record.
	Status string `json:"status"`
	// Number of tools found by the most recent successful discovery. Zero when `status` is not `READY`.
	ToolsCount           int32 `json:"toolsCount"`
	AdditionalProperties map[string]interface{}
}

type _MCPServerToolDiscoveryV2 MCPServerToolDiscoveryV2

// NewMCPServerToolDiscoveryV2 instantiates a new MCPServerToolDiscoveryV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerToolDiscoveryV2(credential MCPServerDiscoveryCredentialV2, id string, mcpServerId string, status string, toolsCount int32) *MCPServerToolDiscoveryV2 {
	this := MCPServerToolDiscoveryV2{}
	this.Credential = credential
	this.Id = id
	this.McpServerId = mcpServerId
	this.Status = status
	this.ToolsCount = toolsCount
	return &this
}

// NewMCPServerToolDiscoveryV2WithDefaults instantiates a new MCPServerToolDiscoveryV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerToolDiscoveryV2WithDefaults() *MCPServerToolDiscoveryV2 {
	this := MCPServerToolDiscoveryV2{}
	return &this
}

// GetCredential returns the Credential field value
func (o *MCPServerToolDiscoveryV2) GetCredential() MCPServerDiscoveryCredentialV2 {
	if o == nil {
		var ret MCPServerDiscoveryCredentialV2
		return ret
	}

	return o.Credential
}

// GetCredentialOk returns a tuple with the Credential field value
// and a boolean to check if the value has been set.
func (o *MCPServerToolDiscoveryV2) GetCredentialOk() (*MCPServerDiscoveryCredentialV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Credential, true
}

// SetCredential sets field value
func (o *MCPServerToolDiscoveryV2) SetCredential(v MCPServerDiscoveryCredentialV2) {
	o.Credential = v
}

// GetErrorReason returns the ErrorReason field value if set, zero value otherwise.
func (o *MCPServerToolDiscoveryV2) GetErrorReason() string {
	if o == nil || IsNil(o.ErrorReason) {
		var ret string
		return ret
	}
	return *o.ErrorReason
}

// GetErrorReasonOk returns a tuple with the ErrorReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerToolDiscoveryV2) GetErrorReasonOk() (*string, bool) {
	if o == nil || IsNil(o.ErrorReason) {
		return nil, false
	}
	return o.ErrorReason, true
}

// HasErrorReason returns a boolean if a field has been set.
func (o *MCPServerToolDiscoveryV2) HasErrorReason() bool {
	if o != nil && !IsNil(o.ErrorReason) {
		return true
	}

	return false
}

// SetErrorReason gets a reference to the given string and assigns it to the ErrorReason field.
func (o *MCPServerToolDiscoveryV2) SetErrorReason(v string) {
	o.ErrorReason = &v
}

// GetId returns the Id field value
func (o *MCPServerToolDiscoveryV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *MCPServerToolDiscoveryV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *MCPServerToolDiscoveryV2) SetId(v string) {
	o.Id = v
}

// GetLastDiscoveredAt returns the LastDiscoveredAt field value if set, zero value otherwise.
func (o *MCPServerToolDiscoveryV2) GetLastDiscoveredAt() time.Time {
	if o == nil || IsNil(o.LastDiscoveredAt) {
		var ret time.Time
		return ret
	}
	return *o.LastDiscoveredAt
}

// GetLastDiscoveredAtOk returns a tuple with the LastDiscoveredAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerToolDiscoveryV2) GetLastDiscoveredAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.LastDiscoveredAt) {
		return nil, false
	}
	return o.LastDiscoveredAt, true
}

// HasLastDiscoveredAt returns a boolean if a field has been set.
func (o *MCPServerToolDiscoveryV2) HasLastDiscoveredAt() bool {
	if o != nil && !IsNil(o.LastDiscoveredAt) {
		return true
	}

	return false
}

// SetLastDiscoveredAt gets a reference to the given time.Time and assigns it to the LastDiscoveredAt field.
func (o *MCPServerToolDiscoveryV2) SetLastDiscoveredAt(v time.Time) {
	o.LastDiscoveredAt = &v
}

// GetMcpServerId returns the McpServerId field value
func (o *MCPServerToolDiscoveryV2) GetMcpServerId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.McpServerId
}

// GetMcpServerIdOk returns a tuple with the McpServerId field value
// and a boolean to check if the value has been set.
func (o *MCPServerToolDiscoveryV2) GetMcpServerIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.McpServerId, true
}

// SetMcpServerId sets field value
func (o *MCPServerToolDiscoveryV2) SetMcpServerId(v string) {
	o.McpServerId = v
}

// GetStatus returns the Status field value
func (o *MCPServerToolDiscoveryV2) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *MCPServerToolDiscoveryV2) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *MCPServerToolDiscoveryV2) SetStatus(v string) {
	o.Status = v
}

// GetToolsCount returns the ToolsCount field value
func (o *MCPServerToolDiscoveryV2) GetToolsCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.ToolsCount
}

// GetToolsCountOk returns a tuple with the ToolsCount field value
// and a boolean to check if the value has been set.
func (o *MCPServerToolDiscoveryV2) GetToolsCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ToolsCount, true
}

// SetToolsCount sets field value
func (o *MCPServerToolDiscoveryV2) SetToolsCount(v int32) {
	o.ToolsCount = v
}

func (o MCPServerToolDiscoveryV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerToolDiscoveryV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["credential"] = o.Credential
	if !IsNil(o.ErrorReason) {
		toSerialize["errorReason"] = o.ErrorReason
	}
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.LastDiscoveredAt) {
		toSerialize["lastDiscoveredAt"] = o.LastDiscoveredAt
	}
	if !IsZero(o.McpServerId) {
		toSerialize["mcpServerId"] = o.McpServerId
	}
	if !IsZero(o.Status) {
		toSerialize["status"] = o.Status
	}
	toSerialize["toolsCount"] = o.ToolsCount

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerToolDiscoveryV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"credential",
		"id",
		"mcpServerId",
		"status",
		"toolsCount",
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

	varMCPServerToolDiscoveryV2 := _MCPServerToolDiscoveryV2{}

	err = json.Unmarshal(data, &varMCPServerToolDiscoveryV2)

	if err != nil {
		return err
	}

	*o = MCPServerToolDiscoveryV2(varMCPServerToolDiscoveryV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "credential")
		delete(additionalProperties, "errorReason")
		delete(additionalProperties, "id")
		delete(additionalProperties, "lastDiscoveredAt")
		delete(additionalProperties, "mcpServerId")
		delete(additionalProperties, "status")
		delete(additionalProperties, "toolsCount")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerToolDiscoveryV2 struct {
	value *MCPServerToolDiscoveryV2
	isSet bool
}

func (v NullableMCPServerToolDiscoveryV2) Get() *MCPServerToolDiscoveryV2 {
	return v.value
}

func (v *NullableMCPServerToolDiscoveryV2) Set(val *MCPServerToolDiscoveryV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerToolDiscoveryV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerToolDiscoveryV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerToolDiscoveryV2(val *MCPServerToolDiscoveryV2) *NullableMCPServerToolDiscoveryV2 {
	return &NullableMCPServerToolDiscoveryV2{value: val, isSet: true}
}

func (v NullableMCPServerToolDiscoveryV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerToolDiscoveryV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
