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

// checks if the ResourceServerEmbeddedV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceServerEmbeddedV2{}

// ResourceServerEmbeddedV2 Related data for the resource server. Always returned.
type ResourceServerEmbeddedV2 struct {
	Counts               ResourceServerEmbeddedCountsV2 `json:"counts"`
	AdditionalProperties map[string]interface{}
}

type _ResourceServerEmbeddedV2 ResourceServerEmbeddedV2

// NewResourceServerEmbeddedV2 instantiates a new ResourceServerEmbeddedV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceServerEmbeddedV2(counts ResourceServerEmbeddedCountsV2) *ResourceServerEmbeddedV2 {
	this := ResourceServerEmbeddedV2{}
	this.Counts = counts
	return &this
}

// NewResourceServerEmbeddedV2WithDefaults instantiates a new ResourceServerEmbeddedV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceServerEmbeddedV2WithDefaults() *ResourceServerEmbeddedV2 {
	this := ResourceServerEmbeddedV2{}
	return &this
}

// GetCounts returns the Counts field value
func (o *ResourceServerEmbeddedV2) GetCounts() ResourceServerEmbeddedCountsV2 {
	if o == nil {
		var ret ResourceServerEmbeddedCountsV2
		return ret
	}

	return o.Counts
}

// GetCountsOk returns a tuple with the Counts field value
// and a boolean to check if the value has been set.
func (o *ResourceServerEmbeddedV2) GetCountsOk() (*ResourceServerEmbeddedCountsV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Counts, true
}

// SetCounts sets field value
func (o *ResourceServerEmbeddedV2) SetCounts(v ResourceServerEmbeddedCountsV2) {
	o.Counts = v
}

func (o ResourceServerEmbeddedV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceServerEmbeddedV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["counts"] = o.Counts

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceServerEmbeddedV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"counts",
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

	varResourceServerEmbeddedV2 := _ResourceServerEmbeddedV2{}

	err = json.Unmarshal(data, &varResourceServerEmbeddedV2)

	if err != nil {
		return err
	}

	*o = ResourceServerEmbeddedV2(varResourceServerEmbeddedV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "counts")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceServerEmbeddedV2 struct {
	value *ResourceServerEmbeddedV2
	isSet bool
}

func (v NullableResourceServerEmbeddedV2) Get() *ResourceServerEmbeddedV2 {
	return v.value
}

func (v *NullableResourceServerEmbeddedV2) Set(val *ResourceServerEmbeddedV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceServerEmbeddedV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceServerEmbeddedV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceServerEmbeddedV2(val *ResourceServerEmbeddedV2) *NullableResourceServerEmbeddedV2 {
	return &NullableResourceServerEmbeddedV2{value: val, isSet: true}
}

func (v NullableResourceServerEmbeddedV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceServerEmbeddedV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
