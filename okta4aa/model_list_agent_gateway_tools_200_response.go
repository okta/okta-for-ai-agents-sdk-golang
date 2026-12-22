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

// checks if the ListAgentGatewayTools200Response type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ListAgentGatewayTools200Response{}

// ListAgentGatewayTools200Response struct for ListAgentGatewayTools200Response
type ListAgentGatewayTools200Response struct {
	Data                 []AgentGatewaySelectedTool            `json:"data"`
	Links                ListAgentGatewayTools200ResponseLinks `json:"_links"`
	AdditionalProperties map[string]interface{}
}

type _ListAgentGatewayTools200Response ListAgentGatewayTools200Response

// NewListAgentGatewayTools200Response instantiates a new ListAgentGatewayTools200Response object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewListAgentGatewayTools200Response(data []AgentGatewaySelectedTool, links ListAgentGatewayTools200ResponseLinks) *ListAgentGatewayTools200Response {
	this := ListAgentGatewayTools200Response{}
	this.Data = data
	this.Links = links
	return &this
}

// NewListAgentGatewayTools200ResponseWithDefaults instantiates a new ListAgentGatewayTools200Response object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewListAgentGatewayTools200ResponseWithDefaults() *ListAgentGatewayTools200Response {
	this := ListAgentGatewayTools200Response{}
	return &this
}

// GetData returns the Data field value
func (o *ListAgentGatewayTools200Response) GetData() []AgentGatewaySelectedTool {
	if o == nil {
		var ret []AgentGatewaySelectedTool
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ListAgentGatewayTools200Response) GetDataOk() ([]AgentGatewaySelectedTool, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *ListAgentGatewayTools200Response) SetData(v []AgentGatewaySelectedTool) {
	o.Data = v
}

// GetLinks returns the Links field value
func (o *ListAgentGatewayTools200Response) GetLinks() ListAgentGatewayTools200ResponseLinks {
	if o == nil {
		var ret ListAgentGatewayTools200ResponseLinks
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *ListAgentGatewayTools200Response) GetLinksOk() (*ListAgentGatewayTools200ResponseLinks, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *ListAgentGatewayTools200Response) SetLinks(v ListAgentGatewayTools200ResponseLinks) {
	o.Links = v
}

func (o ListAgentGatewayTools200Response) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ListAgentGatewayTools200Response) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ListAgentGatewayTools200Response) UnmarshalJSON(data []byte) (err error) {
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

	varListAgentGatewayTools200Response := _ListAgentGatewayTools200Response{}

	err = json.Unmarshal(data, &varListAgentGatewayTools200Response)

	if err != nil {
		return err
	}

	*o = ListAgentGatewayTools200Response(varListAgentGatewayTools200Response)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableListAgentGatewayTools200Response struct {
	value *ListAgentGatewayTools200Response
	isSet bool
}

func (v NullableListAgentGatewayTools200Response) Get() *ListAgentGatewayTools200Response {
	return v.value
}

func (v *NullableListAgentGatewayTools200Response) Set(val *ListAgentGatewayTools200Response) {
	v.value = val
	v.isSet = true
}

func (v NullableListAgentGatewayTools200Response) IsSet() bool {
	return v.isSet
}

func (v *NullableListAgentGatewayTools200Response) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableListAgentGatewayTools200Response(val *ListAgentGatewayTools200Response) *NullableListAgentGatewayTools200Response {
	return &NullableListAgentGatewayTools200Response{value: val, isSet: true}
}

func (v NullableListAgentGatewayTools200Response) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableListAgentGatewayTools200Response) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
