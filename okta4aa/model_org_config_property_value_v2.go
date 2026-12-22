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

// checks if the OrgConfigPropertyValueV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &OrgConfigPropertyValueV2{}

// OrgConfigPropertyValueV2 Value for an org-configured property that an OIN catalog entry defines
type OrgConfigPropertyValueV2 struct {
	// Name of the org-configured property, as defined by the OIN catalog entry
	Name string `json:"name"`
	// Value for the org-configured property
	Value                string `json:"value"`
	AdditionalProperties map[string]interface{}
}

type _OrgConfigPropertyValueV2 OrgConfigPropertyValueV2

// NewOrgConfigPropertyValueV2 instantiates a new OrgConfigPropertyValueV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOrgConfigPropertyValueV2(name string, value string) *OrgConfigPropertyValueV2 {
	this := OrgConfigPropertyValueV2{}
	this.Name = name
	this.Value = value
	return &this
}

// NewOrgConfigPropertyValueV2WithDefaults instantiates a new OrgConfigPropertyValueV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOrgConfigPropertyValueV2WithDefaults() *OrgConfigPropertyValueV2 {
	this := OrgConfigPropertyValueV2{}
	return &this
}

// GetName returns the Name field value
func (o *OrgConfigPropertyValueV2) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *OrgConfigPropertyValueV2) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value
func (o *OrgConfigPropertyValueV2) SetName(v string) {
	o.Name = v
}

// GetValue returns the Value field value
func (o *OrgConfigPropertyValueV2) GetValue() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *OrgConfigPropertyValueV2) GetValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value
func (o *OrgConfigPropertyValueV2) SetValue(v string) {
	o.Value = v
}

func (o OrgConfigPropertyValueV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o OrgConfigPropertyValueV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["name"] = o.Name
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *OrgConfigPropertyValueV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"name",
		"value",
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

	varOrgConfigPropertyValueV2 := _OrgConfigPropertyValueV2{}

	err = json.Unmarshal(data, &varOrgConfigPropertyValueV2)

	if err != nil {
		return err
	}

	*o = OrgConfigPropertyValueV2(varOrgConfigPropertyValueV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "name")
		delete(additionalProperties, "value")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableOrgConfigPropertyValueV2 struct {
	value *OrgConfigPropertyValueV2
	isSet bool
}

func (v NullableOrgConfigPropertyValueV2) Get() *OrgConfigPropertyValueV2 {
	return v.value
}

func (v *NullableOrgConfigPropertyValueV2) Set(val *OrgConfigPropertyValueV2) {
	v.value = val
	v.isSet = true
}

func (v NullableOrgConfigPropertyValueV2) IsSet() bool {
	return v.isSet
}

func (v *NullableOrgConfigPropertyValueV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOrgConfigPropertyValueV2(val *OrgConfigPropertyValueV2) *NullableOrgConfigPropertyValueV2 {
	return &NullableOrgConfigPropertyValueV2{value: val, isSet: true}
}

func (v NullableOrgConfigPropertyValueV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOrgConfigPropertyValueV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
