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

// checks if the MCPServerDiscoveredToolsListV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerDiscoveredToolsListV2{}

// MCPServerDiscoveredToolsListV2 Cursor-paginated list of tools discovered for an MCP server.
type MCPServerDiscoveredToolsListV2 struct {
	// The tools discovered for the MCP server.
	Data                 []MCPServerDiscoveredToolV2         `json:"data"`
	Links                MCPServerDiscoveredToolsListV2Links `json:"_links"`
	AdditionalProperties map[string]interface{}
}

type _MCPServerDiscoveredToolsListV2 MCPServerDiscoveredToolsListV2

// NewMCPServerDiscoveredToolsListV2 instantiates a new MCPServerDiscoveredToolsListV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerDiscoveredToolsListV2(data []MCPServerDiscoveredToolV2, links MCPServerDiscoveredToolsListV2Links) *MCPServerDiscoveredToolsListV2 {
	this := MCPServerDiscoveredToolsListV2{}
	this.Data = data
	this.Links = links
	return &this
}

// NewMCPServerDiscoveredToolsListV2WithDefaults instantiates a new MCPServerDiscoveredToolsListV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerDiscoveredToolsListV2WithDefaults() *MCPServerDiscoveredToolsListV2 {
	this := MCPServerDiscoveredToolsListV2{}
	return &this
}

// GetData returns the Data field value
func (o *MCPServerDiscoveredToolsListV2) GetData() []MCPServerDiscoveredToolV2 {
	if o == nil {
		var ret []MCPServerDiscoveredToolV2
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveredToolsListV2) GetDataOk() ([]MCPServerDiscoveredToolV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *MCPServerDiscoveredToolsListV2) SetData(v []MCPServerDiscoveredToolV2) {
	o.Data = v
}

// GetLinks returns the Links field value
func (o *MCPServerDiscoveredToolsListV2) GetLinks() MCPServerDiscoveredToolsListV2Links {
	if o == nil {
		var ret MCPServerDiscoveredToolsListV2Links
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *MCPServerDiscoveredToolsListV2) GetLinksOk() (*MCPServerDiscoveredToolsListV2Links, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *MCPServerDiscoveredToolsListV2) SetLinks(v MCPServerDiscoveredToolsListV2Links) {
	o.Links = v
}

func (o MCPServerDiscoveredToolsListV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerDiscoveredToolsListV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerDiscoveredToolsListV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"data",
		"_links",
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

	varMCPServerDiscoveredToolsListV2 := _MCPServerDiscoveredToolsListV2{}

	err = json.Unmarshal(data, &varMCPServerDiscoveredToolsListV2)

	if err != nil {
		return err
	}

	*o = MCPServerDiscoveredToolsListV2(varMCPServerDiscoveredToolsListV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerDiscoveredToolsListV2 struct {
	value *MCPServerDiscoveredToolsListV2
	isSet bool
}

func (v NullableMCPServerDiscoveredToolsListV2) Get() *MCPServerDiscoveredToolsListV2 {
	return v.value
}

func (v *NullableMCPServerDiscoveredToolsListV2) Set(val *MCPServerDiscoveredToolsListV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerDiscoveredToolsListV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerDiscoveredToolsListV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerDiscoveredToolsListV2(val *MCPServerDiscoveredToolsListV2) *NullableMCPServerDiscoveredToolsListV2 {
	return &NullableMCPServerDiscoveredToolsListV2{value: val, isSet: true}
}

func (v NullableMCPServerDiscoveredToolsListV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerDiscoveredToolsListV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
