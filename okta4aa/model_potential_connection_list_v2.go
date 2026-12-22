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

// checks if the PotentialConnectionListV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PotentialConnectionListV2{}

// PotentialConnectionListV2 struct for PotentialConnectionListV2
type PotentialConnectionListV2 struct {
	Data                 []PotentialConnectionV2 `json:"data"`
	Links                LinksSelfAndNext        `json:"_links"`
	AdditionalProperties map[string]interface{}
}

type _PotentialConnectionListV2 PotentialConnectionListV2

// NewPotentialConnectionListV2 instantiates a new PotentialConnectionListV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPotentialConnectionListV2(data []PotentialConnectionV2, links LinksSelfAndNext) *PotentialConnectionListV2 {
	this := PotentialConnectionListV2{}
	this.Data = data
	this.Links = links
	return &this
}

// NewPotentialConnectionListV2WithDefaults instantiates a new PotentialConnectionListV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPotentialConnectionListV2WithDefaults() *PotentialConnectionListV2 {
	this := PotentialConnectionListV2{}
	return &this
}

// GetData returns the Data field value
func (o *PotentialConnectionListV2) GetData() []PotentialConnectionV2 {
	if o == nil {
		var ret []PotentialConnectionV2
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *PotentialConnectionListV2) GetDataOk() ([]PotentialConnectionV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *PotentialConnectionListV2) SetData(v []PotentialConnectionV2) {
	o.Data = v
}

// GetLinks returns the Links field value
func (o *PotentialConnectionListV2) GetLinks() LinksSelfAndNext {
	if o == nil {
		var ret LinksSelfAndNext
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *PotentialConnectionListV2) GetLinksOk() (*LinksSelfAndNext, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *PotentialConnectionListV2) SetLinks(v LinksSelfAndNext) {
	o.Links = v
}

func (o PotentialConnectionListV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PotentialConnectionListV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *PotentialConnectionListV2) UnmarshalJSON(data []byte) (err error) {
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

	varPotentialConnectionListV2 := _PotentialConnectionListV2{}

	err = json.Unmarshal(data, &varPotentialConnectionListV2)

	if err != nil {
		return err
	}

	*o = PotentialConnectionListV2(varPotentialConnectionListV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullablePotentialConnectionListV2 struct {
	value *PotentialConnectionListV2
	isSet bool
}

func (v NullablePotentialConnectionListV2) Get() *PotentialConnectionListV2 {
	return v.value
}

func (v *NullablePotentialConnectionListV2) Set(val *PotentialConnectionListV2) {
	v.value = val
	v.isSet = true
}

func (v NullablePotentialConnectionListV2) IsSet() bool {
	return v.isSet
}

func (v *NullablePotentialConnectionListV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePotentialConnectionListV2(val *PotentialConnectionListV2) *NullablePotentialConnectionListV2 {
	return &NullablePotentialConnectionListV2{value: val, isSet: true}
}

func (v NullablePotentialConnectionListV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePotentialConnectionListV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
