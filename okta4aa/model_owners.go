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
)

// checks if the Owners type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &Owners{}

// Owners struct for Owners
type Owners struct {
	// The resource-owner group [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn)
	GroupOrn *string `json:"groupOrn,omitempty"`
	// List of resource-owner user [ORNs](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn)
	UserOrns             []string `json:"userOrns,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _Owners Owners

// NewOwners instantiates a new Owners object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOwners() *Owners {
	this := Owners{}
	return &this
}

// NewOwnersWithDefaults instantiates a new Owners object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOwnersWithDefaults() *Owners {
	this := Owners{}
	return &this
}

// GetGroupOrn returns the GroupOrn field value if set, zero value otherwise.
func (o *Owners) GetGroupOrn() string {
	if o == nil || IsNil(o.GroupOrn) {
		var ret string
		return ret
	}
	return *o.GroupOrn
}

// GetGroupOrnOk returns a tuple with the GroupOrn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Owners) GetGroupOrnOk() (*string, bool) {
	if o == nil || IsNil(o.GroupOrn) {
		return nil, false
	}
	return o.GroupOrn, true
}

// HasGroupOrn returns a boolean if a field has been set.
func (o *Owners) HasGroupOrn() bool {
	if o != nil && !IsNil(o.GroupOrn) {
		return true
	}

	return false
}

// SetGroupOrn gets a reference to the given string and assigns it to the GroupOrn field.
func (o *Owners) SetGroupOrn(v string) {
	o.GroupOrn = &v
}

// GetUserOrns returns the UserOrns field value if set, zero value otherwise.
func (o *Owners) GetUserOrns() []string {
	if o == nil || IsNil(o.UserOrns) {
		var ret []string
		return ret
	}
	return o.UserOrns
}

// GetUserOrnsOk returns a tuple with the UserOrns field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Owners) GetUserOrnsOk() ([]string, bool) {
	if o == nil || IsNil(o.UserOrns) {
		return nil, false
	}
	return o.UserOrns, true
}

// HasUserOrns returns a boolean if a field has been set.
func (o *Owners) HasUserOrns() bool {
	if o != nil && !IsNil(o.UserOrns) {
		return true
	}

	return false
}

// SetUserOrns gets a reference to the given []string and assigns it to the UserOrns field.
func (o *Owners) SetUserOrns(v []string) {
	o.UserOrns = v
}

func (o Owners) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o Owners) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.GroupOrn) {
		toSerialize["groupOrn"] = o.GroupOrn
	}
	if !IsNil(o.UserOrns) {
		toSerialize["userOrns"] = o.UserOrns
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *Owners) UnmarshalJSON(data []byte) (err error) {
	varOwners := _Owners{}

	err = json.Unmarshal(data, &varOwners)

	if err != nil {
		return err
	}

	*o = Owners(varOwners)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "groupOrn")
		delete(additionalProperties, "userOrns")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableOwners struct {
	value *Owners
	isSet bool
}

func (v NullableOwners) Get() *Owners {
	return v.value
}

func (v *NullableOwners) Set(val *Owners) {
	v.value = val
	v.isSet = true
}

func (v NullableOwners) IsSet() bool {
	return v.isSet
}

func (v *NullableOwners) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOwners(val *Owners) *NullableOwners {
	return &NullableOwners{value: val, isSet: true}
}

func (v NullableOwners) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOwners) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
