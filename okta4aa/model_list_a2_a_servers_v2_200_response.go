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

// checks if the ListA2AServersV2200Response type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ListA2AServersV2200Response{}

// ListA2AServersV2200Response struct for ListA2AServersV2200Response
type ListA2AServersV2200Response struct {
	Data                 []A2AServerV2    `json:"data"`
	Links                LinksSelfAndNext `json:"_links"`
	AdditionalProperties map[string]interface{}
}

type _ListA2AServersV2200Response ListA2AServersV2200Response

// NewListA2AServersV2200Response instantiates a new ListA2AServersV2200Response object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewListA2AServersV2200Response(data []A2AServerV2, links LinksSelfAndNext) *ListA2AServersV2200Response {
	this := ListA2AServersV2200Response{}
	this.Data = data
	this.Links = links
	return &this
}

// NewListA2AServersV2200ResponseWithDefaults instantiates a new ListA2AServersV2200Response object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewListA2AServersV2200ResponseWithDefaults() *ListA2AServersV2200Response {
	this := ListA2AServersV2200Response{}
	return &this
}

// GetData returns the Data field value
func (o *ListA2AServersV2200Response) GetData() []A2AServerV2 {
	if o == nil {
		var ret []A2AServerV2
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ListA2AServersV2200Response) GetDataOk() ([]A2AServerV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *ListA2AServersV2200Response) SetData(v []A2AServerV2) {
	o.Data = v
}

// GetLinks returns the Links field value
func (o *ListA2AServersV2200Response) GetLinks() LinksSelfAndNext {
	if o == nil {
		var ret LinksSelfAndNext
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *ListA2AServersV2200Response) GetLinksOk() (*LinksSelfAndNext, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *ListA2AServersV2200Response) SetLinks(v LinksSelfAndNext) {
	o.Links = v
}

func (o ListA2AServersV2200Response) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ListA2AServersV2200Response) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ListA2AServersV2200Response) UnmarshalJSON(data []byte) (err error) {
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

	varListA2AServersV2200Response := _ListA2AServersV2200Response{}

	err = json.Unmarshal(data, &varListA2AServersV2200Response)

	if err != nil {
		return err
	}

	*o = ListA2AServersV2200Response(varListA2AServersV2200Response)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableListA2AServersV2200Response struct {
	value *ListA2AServersV2200Response
	isSet bool
}

func (v NullableListA2AServersV2200Response) Get() *ListA2AServersV2200Response {
	return v.value
}

func (v *NullableListA2AServersV2200Response) Set(val *ListA2AServersV2200Response) {
	v.value = val
	v.isSet = true
}

func (v NullableListA2AServersV2200Response) IsSet() bool {
	return v.isSet
}

func (v *NullableListA2AServersV2200Response) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableListA2AServersV2200Response(val *ListA2AServersV2200Response) *NullableListA2AServersV2200Response {
	return &NullableListA2AServersV2200Response{value: val, isSet: true}
}

func (v NullableListA2AServersV2200Response) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableListA2AServersV2200Response) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
