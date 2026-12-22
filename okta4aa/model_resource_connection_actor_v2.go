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

// checks if the ResourceConnectionActorV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionActorV2{}

// ResourceConnectionActorV2 The workload principal that uses the connection to reach the resource
type ResourceConnectionActorV2 struct {
	// Display name of the workload principal
	DisplayName *string `json:"displayName,omitempty"`
	// ID of the workload principal (for example, an AI agent or an MCP server)
	WlpId                string                         `json:"wlpId"`
	WlpType              *ResourceConnectionActorTypeV2 `json:"wlpType,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ResourceConnectionActorV2 ResourceConnectionActorV2

// NewResourceConnectionActorV2 instantiates a new ResourceConnectionActorV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionActorV2(wlpId string) *ResourceConnectionActorV2 {
	this := ResourceConnectionActorV2{}
	this.WlpId = wlpId
	return &this
}

// NewResourceConnectionActorV2WithDefaults instantiates a new ResourceConnectionActorV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionActorV2WithDefaults() *ResourceConnectionActorV2 {
	this := ResourceConnectionActorV2{}
	return &this
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ResourceConnectionActorV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionActorV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ResourceConnectionActorV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ResourceConnectionActorV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetWlpId returns the WlpId field value
func (o *ResourceConnectionActorV2) GetWlpId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.WlpId
}

// GetWlpIdOk returns a tuple with the WlpId field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionActorV2) GetWlpIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.WlpId, true
}

// SetWlpId sets field value
func (o *ResourceConnectionActorV2) SetWlpId(v string) {
	o.WlpId = v
}

// GetWlpType returns the WlpType field value if set, zero value otherwise.
func (o *ResourceConnectionActorV2) GetWlpType() ResourceConnectionActorTypeV2 {
	if o == nil || IsNil(o.WlpType) {
		var ret ResourceConnectionActorTypeV2
		return ret
	}
	return *o.WlpType
}

// GetWlpTypeOk returns a tuple with the WlpType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionActorV2) GetWlpTypeOk() (*ResourceConnectionActorTypeV2, bool) {
	if o == nil || IsNil(o.WlpType) {
		return nil, false
	}
	return o.WlpType, true
}

// HasWlpType returns a boolean if a field has been set.
func (o *ResourceConnectionActorV2) HasWlpType() bool {
	if o != nil && !IsNil(o.WlpType) {
		return true
	}

	return false
}

// SetWlpType gets a reference to the given ResourceConnectionActorTypeV2 and assigns it to the WlpType field.
func (o *ResourceConnectionActorV2) SetWlpType(v ResourceConnectionActorTypeV2) {
	o.WlpType = &v
}

func (o ResourceConnectionActorV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionActorV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}
	toSerialize["wlpId"] = o.WlpId
	if !IsNil(o.WlpType) {
		toSerialize["wlpType"] = o.WlpType
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceConnectionActorV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"wlpId",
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

	varResourceConnectionActorV2 := _ResourceConnectionActorV2{}

	err = json.Unmarshal(data, &varResourceConnectionActorV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionActorV2(varResourceConnectionActorV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "wlpId")
		delete(additionalProperties, "wlpType")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceConnectionActorV2 struct {
	value *ResourceConnectionActorV2
	isSet bool
}

func (v NullableResourceConnectionActorV2) Get() *ResourceConnectionActorV2 {
	return v.value
}

func (v *NullableResourceConnectionActorV2) Set(val *ResourceConnectionActorV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionActorV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionActorV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionActorV2(val *ResourceConnectionActorV2) *NullableResourceConnectionActorV2 {
	return &NullableResourceConnectionActorV2{value: val, isSet: true}
}

func (v NullableResourceConnectionActorV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionActorV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
