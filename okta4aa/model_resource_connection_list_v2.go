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

// checks if the ResourceConnectionListV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionListV2{}

// ResourceConnectionListV2 struct for ResourceConnectionListV2
type ResourceConnectionListV2 struct {
	Data                 []ResourceConnectionV2 `json:"data"`
	Links                LinksSelfAndNext       `json:"_links"`
	AdditionalProperties map[string]interface{}
}

type _ResourceConnectionListV2 ResourceConnectionListV2

// NewResourceConnectionListV2 instantiates a new ResourceConnectionListV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionListV2(data []ResourceConnectionV2, links LinksSelfAndNext) *ResourceConnectionListV2 {
	this := ResourceConnectionListV2{}
	this.Data = data
	this.Links = links
	return &this
}

// NewResourceConnectionListV2WithDefaults instantiates a new ResourceConnectionListV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionListV2WithDefaults() *ResourceConnectionListV2 {
	this := ResourceConnectionListV2{}
	return &this
}

// GetData returns the Data field value
func (o *ResourceConnectionListV2) GetData() []ResourceConnectionV2 {
	if o == nil {
		var ret []ResourceConnectionV2
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionListV2) GetDataOk() ([]ResourceConnectionV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *ResourceConnectionListV2) SetData(v []ResourceConnectionV2) {
	o.Data = v
}

// GetLinks returns the Links field value
func (o *ResourceConnectionListV2) GetLinks() LinksSelfAndNext {
	if o == nil {
		var ret LinksSelfAndNext
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionListV2) GetLinksOk() (*LinksSelfAndNext, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *ResourceConnectionListV2) SetLinks(v LinksSelfAndNext) {
	o.Links = v
}

func (o ResourceConnectionListV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionListV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceConnectionListV2) UnmarshalJSON(data []byte) (err error) {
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

	varResourceConnectionListV2 := _ResourceConnectionListV2{}

	err = json.Unmarshal(data, &varResourceConnectionListV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionListV2(varResourceConnectionListV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceConnectionListV2 struct {
	value *ResourceConnectionListV2
	isSet bool
}

func (v NullableResourceConnectionListV2) Get() *ResourceConnectionListV2 {
	return v.value
}

func (v *NullableResourceConnectionListV2) Set(val *ResourceConnectionListV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionListV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionListV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionListV2(val *ResourceConnectionListV2) *NullableResourceConnectionListV2 {
	return &NullableResourceConnectionListV2{value: val, isSet: true}
}

func (v NullableResourceConnectionListV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionListV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
