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

// checks if the MCPServerDiscoveredToolV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerDiscoveredToolV2{}

// MCPServerDiscoveredToolV2 A tool discovered on a third-party MCP server. Each tool carries the `credential` that produced it — the same underlying tool discovered under two credentials appears as two records with distinct `credential` payloads. Exposure to agents is controlled per-connection on the V2 resource connection.
type MCPServerDiscoveredToolV2 struct {
	// Timestamp when the tool was first discovered.
	Created    time.Time                       `json:"created"`
	Credential *MCPServerDiscoveryCredentialV2 `json:"credential,omitempty"`
	// Human-readable description of what the tool does.
	Description *string `json:"description,omitempty"`
	// Unique identifier for the tool.
	Id string `json:"id"`
	// JSON Schema describing the tool's input parameters.
	InputSchema map[string]interface{} `json:"inputSchema,omitempty"`
	// Timestamp when the tool was last updated by a discovery run.
	LastUpdated time.Time `json:"lastUpdated"`
	// Name of the tool as reported by the MCP server.
	Name                 string `json:"name"`
	AdditionalProperties map[string]interface{}
}

type _MCPServerDiscoveredToolV2 MCPServerDiscoveredToolV2

// NewMCPServerDiscoveredToolV2 instantiates a new MCPServerDiscoveredToolV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerDiscoveredToolV2(created time.Time, id string, lastUpdated time.Time, name string) *MCPServerDiscoveredToolV2 {
	this := MCPServerDiscoveredToolV2{}
	this.Created = created
	this.Id = id
	this.LastUpdated = lastUpdated
	this.Name = name
	return &this
}

// NewMCPServerDiscoveredToolV2WithDefaults instantiates a new MCPServerDiscoveredToolV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerDiscoveredToolV2WithDefaults() *MCPServerDiscoveredToolV2 {
	this := MCPServerDiscoveredToolV2{}
	return &this
}

// GetCreated returns the Created field value
func (o *MCPServerDiscoveredToolV2) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveredToolV2) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *MCPServerDiscoveredToolV2) SetCreated(v time.Time) {
	o.Created = v
}

// GetCredential returns the Credential field value if set, zero value otherwise.
func (o *MCPServerDiscoveredToolV2) GetCredential() MCPServerDiscoveryCredentialV2 {
	if o == nil || IsNil(o.Credential) {
		var ret MCPServerDiscoveryCredentialV2
		return ret
	}
	return *o.Credential
}

// GetCredentialOk returns a tuple with the Credential field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveredToolV2) GetCredentialOk() (*MCPServerDiscoveryCredentialV2, bool) {
	if o == nil || IsNil(o.Credential) {
		return nil, false
	}
	return o.Credential, true
}

// HasCredential returns a boolean if a field has been set.
func (o *MCPServerDiscoveredToolV2) HasCredential() bool {
	if o != nil && !IsNil(o.Credential) {
		return true
	}

	return false
}

// SetCredential gets a reference to the given MCPServerDiscoveryCredentialV2 and assigns it to the Credential field.
func (o *MCPServerDiscoveredToolV2) SetCredential(v MCPServerDiscoveryCredentialV2) {
	o.Credential = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *MCPServerDiscoveredToolV2) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveredToolV2) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *MCPServerDiscoveredToolV2) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *MCPServerDiscoveredToolV2) SetDescription(v string) {
	o.Description = &v
}

// GetId returns the Id field value
func (o *MCPServerDiscoveredToolV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveredToolV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *MCPServerDiscoveredToolV2) SetId(v string) {
	o.Id = v
}

// GetInputSchema returns the InputSchema field value if set, zero value otherwise.
func (o *MCPServerDiscoveredToolV2) GetInputSchema() map[string]interface{} {
	if o == nil || IsNil(o.InputSchema) {
		var ret map[string]interface{}
		return ret
	}
	return o.InputSchema
}

// GetInputSchemaOk returns a tuple with the InputSchema field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveredToolV2) GetInputSchemaOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.InputSchema) {
		return map[string]interface{}{}, false
	}
	return o.InputSchema, true
}

// HasInputSchema returns a boolean if a field has been set.
func (o *MCPServerDiscoveredToolV2) HasInputSchema() bool {
	if o != nil && !IsNil(o.InputSchema) {
		return true
	}

	return false
}

// SetInputSchema gets a reference to the given map[string]interface{} and assigns it to the InputSchema field.
func (o *MCPServerDiscoveredToolV2) SetInputSchema(v map[string]interface{}) {
	o.InputSchema = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *MCPServerDiscoveredToolV2) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveredToolV2) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *MCPServerDiscoveredToolV2) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetName returns the Name field value
func (o *MCPServerDiscoveredToolV2) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveredToolV2) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value
func (o *MCPServerDiscoveredToolV2) SetName(v string) {
	o.Name = v
}

func (o MCPServerDiscoveredToolV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerDiscoveredToolV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsNil(o.Credential) {
		toSerialize["credential"] = o.Credential
	}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.InputSchema) {
		toSerialize["inputSchema"] = o.InputSchema
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	if !IsZero(o.Name) {
		toSerialize["name"] = o.Name
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerDiscoveredToolV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"created",
		"id",
		"lastUpdated",
		"name",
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

	varMCPServerDiscoveredToolV2 := _MCPServerDiscoveredToolV2{}

	err = json.Unmarshal(data, &varMCPServerDiscoveredToolV2)

	if err != nil {
		return err
	}

	*o = MCPServerDiscoveredToolV2(varMCPServerDiscoveredToolV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "created")
		delete(additionalProperties, "credential")
		delete(additionalProperties, "description")
		delete(additionalProperties, "id")
		delete(additionalProperties, "inputSchema")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "name")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerDiscoveredToolV2 struct {
	value *MCPServerDiscoveredToolV2
	isSet bool
}

func (v NullableMCPServerDiscoveredToolV2) Get() *MCPServerDiscoveredToolV2 {
	return v.value
}

func (v *NullableMCPServerDiscoveredToolV2) Set(val *MCPServerDiscoveredToolV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerDiscoveredToolV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerDiscoveredToolV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerDiscoveredToolV2(val *MCPServerDiscoveredToolV2) *NullableMCPServerDiscoveredToolV2 {
	return &NullableMCPServerDiscoveredToolV2{value: val, isSet: true}
}

func (v NullableMCPServerDiscoveredToolV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerDiscoveredToolV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
