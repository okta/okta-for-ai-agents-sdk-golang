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

// checks if the ListAgentGateways200Response type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ListAgentGateways200Response{}

// ListAgentGateways200Response struct for ListAgentGateways200Response
type ListAgentGateways200Response struct {
	Data                 []AgentGatewayServerResource `json:"data"`
	Links                LinksSelfAndNext             `json:"_links"`
	AdditionalProperties map[string]interface{}
}

type _ListAgentGateways200Response ListAgentGateways200Response

// NewListAgentGateways200Response instantiates a new ListAgentGateways200Response object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewListAgentGateways200Response(data []AgentGatewayServerResource, links LinksSelfAndNext) *ListAgentGateways200Response {
	this := ListAgentGateways200Response{}
	this.Data = data
	this.Links = links
	return &this
}

// NewListAgentGateways200ResponseWithDefaults instantiates a new ListAgentGateways200Response object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewListAgentGateways200ResponseWithDefaults() *ListAgentGateways200Response {
	this := ListAgentGateways200Response{}
	return &this
}

// GetData returns the Data field value
func (o *ListAgentGateways200Response) GetData() []AgentGatewayServerResource {
	if o == nil {
		var ret []AgentGatewayServerResource
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ListAgentGateways200Response) GetDataOk() ([]AgentGatewayServerResource, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *ListAgentGateways200Response) SetData(v []AgentGatewayServerResource) {
	o.Data = v
}

// GetLinks returns the Links field value
func (o *ListAgentGateways200Response) GetLinks() LinksSelfAndNext {
	if o == nil {
		var ret LinksSelfAndNext
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *ListAgentGateways200Response) GetLinksOk() (*LinksSelfAndNext, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *ListAgentGateways200Response) SetLinks(v LinksSelfAndNext) {
	o.Links = v
}

func (o ListAgentGateways200Response) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ListAgentGateways200Response) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ListAgentGateways200Response) UnmarshalJSON(data []byte) (err error) {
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

	varListAgentGateways200Response := _ListAgentGateways200Response{}

	err = json.Unmarshal(data, &varListAgentGateways200Response)

	if err != nil {
		return err
	}

	*o = ListAgentGateways200Response(varListAgentGateways200Response)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableListAgentGateways200Response struct {
	value *ListAgentGateways200Response
	isSet bool
}

func (v NullableListAgentGateways200Response) Get() *ListAgentGateways200Response {
	return v.value
}

func (v *NullableListAgentGateways200Response) Set(val *ListAgentGateways200Response) {
	v.value = val
	v.isSet = true
}

func (v NullableListAgentGateways200Response) IsSet() bool {
	return v.isSet
}

func (v *NullableListAgentGateways200Response) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableListAgentGateways200Response(val *ListAgentGateways200Response) *NullableListAgentGateways200Response {
	return &NullableListAgentGateways200Response{value: val, isSet: true}
}

func (v NullableListAgentGateways200Response) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableListAgentGateways200Response) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
