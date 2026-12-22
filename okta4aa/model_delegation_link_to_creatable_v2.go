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
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the DelegationLinkToCreatableV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DelegationLinkToCreatableV2{}

// DelegationLinkToCreatableV2 The target resource for the delegation link
type DelegationLinkToCreatableV2 struct {
	// The [Okta Resource Name (ORN)](/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the target resource
	ResourceOrn string `json:"resourceOrn"`
}

type _DelegationLinkToCreatableV2 DelegationLinkToCreatableV2

// NewDelegationLinkToCreatableV2 instantiates a new DelegationLinkToCreatableV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDelegationLinkToCreatableV2(resourceOrn string) *DelegationLinkToCreatableV2 {
	this := DelegationLinkToCreatableV2{}
	this.ResourceOrn = resourceOrn
	return &this
}

// NewDelegationLinkToCreatableV2WithDefaults instantiates a new DelegationLinkToCreatableV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDelegationLinkToCreatableV2WithDefaults() *DelegationLinkToCreatableV2 {
	this := DelegationLinkToCreatableV2{}
	return &this
}

// GetResourceOrn returns the ResourceOrn field value
func (o *DelegationLinkToCreatableV2) GetResourceOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceOrn
}

// GetResourceOrnOk returns a tuple with the ResourceOrn field value
// and a boolean to check if the value has been set.
func (o *DelegationLinkToCreatableV2) GetResourceOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceOrn, true
}

// SetResourceOrn sets field value
func (o *DelegationLinkToCreatableV2) SetResourceOrn(v string) {
	o.ResourceOrn = v
}

func (o DelegationLinkToCreatableV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o DelegationLinkToCreatableV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["resourceOrn"] = o.ResourceOrn
	return toSerialize, nil
}

func (o *DelegationLinkToCreatableV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"resourceOrn",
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

	varDelegationLinkToCreatableV2 := _DelegationLinkToCreatableV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varDelegationLinkToCreatableV2)

	if err != nil {
		return err
	}

	*o = DelegationLinkToCreatableV2(varDelegationLinkToCreatableV2)

	return err
}

type NullableDelegationLinkToCreatableV2 struct {
	value *DelegationLinkToCreatableV2
	isSet bool
}

func (v NullableDelegationLinkToCreatableV2) Get() *DelegationLinkToCreatableV2 {
	return v.value
}

func (v *NullableDelegationLinkToCreatableV2) Set(val *DelegationLinkToCreatableV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkToCreatableV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkToCreatableV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkToCreatableV2(val *DelegationLinkToCreatableV2) *NullableDelegationLinkToCreatableV2 {
	return &NullableDelegationLinkToCreatableV2{value: val, isSet: true}
}

func (v NullableDelegationLinkToCreatableV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkToCreatableV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
