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

// checks if the ApiServerAuthorizationServerLinkListV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ApiServerAuthorizationServerLinkListV2{}

// ApiServerAuthorizationServerLinkListV2 A page of authorization server links for an API server
type ApiServerAuthorizationServerLinkListV2 struct {
	Data                 []ApiServerAuthorizationServerLinkV2 `json:"data"`
	Links                LinksSelfAndNext                     `json:"_links"`
	AdditionalProperties map[string]interface{}
}

type _ApiServerAuthorizationServerLinkListV2 ApiServerAuthorizationServerLinkListV2

// NewApiServerAuthorizationServerLinkListV2 instantiates a new ApiServerAuthorizationServerLinkListV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApiServerAuthorizationServerLinkListV2(data []ApiServerAuthorizationServerLinkV2, links LinksSelfAndNext) *ApiServerAuthorizationServerLinkListV2 {
	this := ApiServerAuthorizationServerLinkListV2{}
	this.Data = data
	this.Links = links
	return &this
}

// NewApiServerAuthorizationServerLinkListV2WithDefaults instantiates a new ApiServerAuthorizationServerLinkListV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApiServerAuthorizationServerLinkListV2WithDefaults() *ApiServerAuthorizationServerLinkListV2 {
	this := ApiServerAuthorizationServerLinkListV2{}
	return &this
}

// GetData returns the Data field value
func (o *ApiServerAuthorizationServerLinkListV2) GetData() []ApiServerAuthorizationServerLinkV2 {
	if o == nil {
		var ret []ApiServerAuthorizationServerLinkV2
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ApiServerAuthorizationServerLinkListV2) GetDataOk() ([]ApiServerAuthorizationServerLinkV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *ApiServerAuthorizationServerLinkListV2) SetData(v []ApiServerAuthorizationServerLinkV2) {
	o.Data = v
}

// GetLinks returns the Links field value
func (o *ApiServerAuthorizationServerLinkListV2) GetLinks() LinksSelfAndNext {
	if o == nil {
		var ret LinksSelfAndNext
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *ApiServerAuthorizationServerLinkListV2) GetLinksOk() (*LinksSelfAndNext, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *ApiServerAuthorizationServerLinkListV2) SetLinks(v LinksSelfAndNext) {
	o.Links = v
}

func (o ApiServerAuthorizationServerLinkListV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ApiServerAuthorizationServerLinkListV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ApiServerAuthorizationServerLinkListV2) UnmarshalJSON(data []byte) (err error) {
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

	varApiServerAuthorizationServerLinkListV2 := _ApiServerAuthorizationServerLinkListV2{}

	err = json.Unmarshal(data, &varApiServerAuthorizationServerLinkListV2)

	if err != nil {
		return err
	}

	*o = ApiServerAuthorizationServerLinkListV2(varApiServerAuthorizationServerLinkListV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableApiServerAuthorizationServerLinkListV2 struct {
	value *ApiServerAuthorizationServerLinkListV2
	isSet bool
}

func (v NullableApiServerAuthorizationServerLinkListV2) Get() *ApiServerAuthorizationServerLinkListV2 {
	return v.value
}

func (v *NullableApiServerAuthorizationServerLinkListV2) Set(val *ApiServerAuthorizationServerLinkListV2) {
	v.value = val
	v.isSet = true
}

func (v NullableApiServerAuthorizationServerLinkListV2) IsSet() bool {
	return v.isSet
}

func (v *NullableApiServerAuthorizationServerLinkListV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableApiServerAuthorizationServerLinkListV2(val *ApiServerAuthorizationServerLinkListV2) *NullableApiServerAuthorizationServerLinkListV2 {
	return &NullableApiServerAuthorizationServerLinkListV2{value: val, isSet: true}
}

func (v NullableApiServerAuthorizationServerLinkListV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableApiServerAuthorizationServerLinkListV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
