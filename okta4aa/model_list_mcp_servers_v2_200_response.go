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

// checks if the ListMCPServersV2200Response type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ListMCPServersV2200Response{}

// ListMCPServersV2200Response struct for ListMCPServersV2200Response
type ListMCPServersV2200Response struct {
	Data                 []MCPServerV2    `json:"data"`
	Links                LinksSelfAndNext `json:"_links"`
	AdditionalProperties map[string]interface{}
}

type _ListMCPServersV2200Response ListMCPServersV2200Response

// NewListMCPServersV2200Response instantiates a new ListMCPServersV2200Response object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewListMCPServersV2200Response(data []MCPServerV2, links LinksSelfAndNext) *ListMCPServersV2200Response {
	this := ListMCPServersV2200Response{}
	this.Data = data
	this.Links = links
	return &this
}

// NewListMCPServersV2200ResponseWithDefaults instantiates a new ListMCPServersV2200Response object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewListMCPServersV2200ResponseWithDefaults() *ListMCPServersV2200Response {
	this := ListMCPServersV2200Response{}
	return &this
}

// GetData returns the Data field value
func (o *ListMCPServersV2200Response) GetData() []MCPServerV2 {
	if o == nil {
		var ret []MCPServerV2
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ListMCPServersV2200Response) GetDataOk() ([]MCPServerV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *ListMCPServersV2200Response) SetData(v []MCPServerV2) {
	o.Data = v
}

// GetLinks returns the Links field value
func (o *ListMCPServersV2200Response) GetLinks() LinksSelfAndNext {
	if o == nil {
		var ret LinksSelfAndNext
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *ListMCPServersV2200Response) GetLinksOk() (*LinksSelfAndNext, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *ListMCPServersV2200Response) SetLinks(v LinksSelfAndNext) {
	o.Links = v
}

func (o ListMCPServersV2200Response) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ListMCPServersV2200Response) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ListMCPServersV2200Response) UnmarshalJSON(data []byte) (err error) {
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

	varListMCPServersV2200Response := _ListMCPServersV2200Response{}

	err = json.Unmarshal(data, &varListMCPServersV2200Response)

	if err != nil {
		return err
	}

	*o = ListMCPServersV2200Response(varListMCPServersV2200Response)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableListMCPServersV2200Response struct {
	value *ListMCPServersV2200Response
	isSet bool
}

func (v NullableListMCPServersV2200Response) Get() *ListMCPServersV2200Response {
	return v.value
}

func (v *NullableListMCPServersV2200Response) Set(val *ListMCPServersV2200Response) {
	v.value = val
	v.isSet = true
}

func (v NullableListMCPServersV2200Response) IsSet() bool {
	return v.isSet
}

func (v *NullableListMCPServersV2200Response) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableListMCPServersV2200Response(val *ListMCPServersV2200Response) *NullableListMCPServersV2200Response {
	return &NullableListMCPServersV2200Response{value: val, isSet: true}
}

func (v NullableListMCPServersV2200Response) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableListMCPServersV2200Response) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
