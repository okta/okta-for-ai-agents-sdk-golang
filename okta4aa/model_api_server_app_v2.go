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

// checks if the ApiServerAppV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ApiServerAppV2{}

// ApiServerAppV2 The app instance that represents the API resource server in the Cross App Access (XAA) flow. If an app instance is specified, AI agents can request access to the associated API resource server using XAA. An app instance can be associated with only one API server. You can't edit the associated app instance after registration.
type ApiServerAppV2 struct {
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the app instance
	Orn                  string `json:"orn"`
	AdditionalProperties map[string]interface{}
}

type _ApiServerAppV2 ApiServerAppV2

// NewApiServerAppV2 instantiates a new ApiServerAppV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApiServerAppV2(orn string) *ApiServerAppV2 {
	this := ApiServerAppV2{}
	this.Orn = orn
	return &this
}

// NewApiServerAppV2WithDefaults instantiates a new ApiServerAppV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApiServerAppV2WithDefaults() *ApiServerAppV2 {
	this := ApiServerAppV2{}
	return &this
}

// GetOrn returns the Orn field value
func (o *ApiServerAppV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ApiServerAppV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ApiServerAppV2) SetOrn(v string) {
	o.Orn = v
}

func (o ApiServerAppV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ApiServerAppV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["orn"] = o.Orn

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ApiServerAppV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"orn",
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

	varApiServerAppV2 := _ApiServerAppV2{}

	err = json.Unmarshal(data, &varApiServerAppV2)

	if err != nil {
		return err
	}

	*o = ApiServerAppV2(varApiServerAppV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "orn")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableApiServerAppV2 struct {
	value *ApiServerAppV2
	isSet bool
}

func (v NullableApiServerAppV2) Get() *ApiServerAppV2 {
	return v.value
}

func (v *NullableApiServerAppV2) Set(val *ApiServerAppV2) {
	v.value = val
	v.isSet = true
}

func (v NullableApiServerAppV2) IsSet() bool {
	return v.isSet
}

func (v *NullableApiServerAppV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableApiServerAppV2(val *ApiServerAppV2) *NullableApiServerAppV2 {
	return &NullableApiServerAppV2{value: val, isSet: true}
}

func (v NullableApiServerAppV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableApiServerAppV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
