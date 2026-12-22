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

// checks if the DelegationLinkCreatableV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DelegationLinkCreatableV2{}

// DelegationLinkCreatableV2 Create a new delegation link
type DelegationLinkCreatableV2 struct {
	From                 DelegationLinkFromCreatableV2 `json:"from"`
	To                   DelegationLinkToCreatableV2   `json:"to"`
	AdditionalProperties map[string]interface{}
}

type _DelegationLinkCreatableV2 DelegationLinkCreatableV2

// NewDelegationLinkCreatableV2 instantiates a new DelegationLinkCreatableV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDelegationLinkCreatableV2(from DelegationLinkFromCreatableV2, to DelegationLinkToCreatableV2) *DelegationLinkCreatableV2 {
	this := DelegationLinkCreatableV2{}
	this.From = from
	this.To = to
	return &this
}

// NewDelegationLinkCreatableV2WithDefaults instantiates a new DelegationLinkCreatableV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDelegationLinkCreatableV2WithDefaults() *DelegationLinkCreatableV2 {
	this := DelegationLinkCreatableV2{}
	return &this
}

// GetFrom returns the From field value
func (o *DelegationLinkCreatableV2) GetFrom() DelegationLinkFromCreatableV2 {
	if o == nil {
		var ret DelegationLinkFromCreatableV2
		return ret
	}

	return o.From
}

// GetFromOk returns a tuple with the From field value
// and a boolean to check if the value has been set.
func (o *DelegationLinkCreatableV2) GetFromOk() (*DelegationLinkFromCreatableV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.From, true
}

// SetFrom sets field value
func (o *DelegationLinkCreatableV2) SetFrom(v DelegationLinkFromCreatableV2) {
	o.From = v
}

// GetTo returns the To field value
func (o *DelegationLinkCreatableV2) GetTo() DelegationLinkToCreatableV2 {
	if o == nil {
		var ret DelegationLinkToCreatableV2
		return ret
	}

	return o.To
}

// GetToOk returns a tuple with the To field value
// and a boolean to check if the value has been set.
func (o *DelegationLinkCreatableV2) GetToOk() (*DelegationLinkToCreatableV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.To, true
}

// SetTo sets field value
func (o *DelegationLinkCreatableV2) SetTo(v DelegationLinkToCreatableV2) {
	o.To = v
}

func (o DelegationLinkCreatableV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o DelegationLinkCreatableV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["from"] = o.From
	toSerialize["to"] = o.To

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *DelegationLinkCreatableV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"from",
		"to",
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

	varDelegationLinkCreatableV2 := _DelegationLinkCreatableV2{}

	err = json.Unmarshal(data, &varDelegationLinkCreatableV2)

	if err != nil {
		return err
	}

	*o = DelegationLinkCreatableV2(varDelegationLinkCreatableV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "from")
		delete(additionalProperties, "to")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableDelegationLinkCreatableV2 struct {
	value *DelegationLinkCreatableV2
	isSet bool
}

func (v NullableDelegationLinkCreatableV2) Get() *DelegationLinkCreatableV2 {
	return v.value
}

func (v *NullableDelegationLinkCreatableV2) Set(val *DelegationLinkCreatableV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkCreatableV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkCreatableV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkCreatableV2(val *DelegationLinkCreatableV2) *NullableDelegationLinkCreatableV2 {
	return &NullableDelegationLinkCreatableV2{value: val, isSet: true}
}

func (v NullableDelegationLinkCreatableV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkCreatableV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
