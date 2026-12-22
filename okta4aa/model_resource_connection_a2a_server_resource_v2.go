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

// checks if the ResourceConnectionA2aServerResourceV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionA2aServerResourceV2{}

// ResourceConnectionA2aServerResourceV2 An agent-to-agent (A2A) server
type ResourceConnectionA2aServerResourceV2 struct {
	// Display name of the A2A server
	DisplayName *string `json:"displayName,omitempty"`
	// URL of the A2A server. Derived by Okta from the resource server and read-only.
	Location *string `json:"location,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the A2A server
	Orn          string                                    `json:"orn"`
	ResourceType ResourceConnectionA2aServerResourceTypeV2 `json:"resourceType"`
}

type _ResourceConnectionA2aServerResourceV2 ResourceConnectionA2aServerResourceV2

// NewResourceConnectionA2aServerResourceV2 instantiates a new ResourceConnectionA2aServerResourceV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionA2aServerResourceV2(orn string, resourceType ResourceConnectionA2aServerResourceTypeV2) *ResourceConnectionA2aServerResourceV2 {
	this := ResourceConnectionA2aServerResourceV2{}
	this.Orn = orn
	this.ResourceType = resourceType
	return &this
}

// NewResourceConnectionA2aServerResourceV2WithDefaults instantiates a new ResourceConnectionA2aServerResourceV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionA2aServerResourceV2WithDefaults() *ResourceConnectionA2aServerResourceV2 {
	this := ResourceConnectionA2aServerResourceV2{}
	return &this
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ResourceConnectionA2aServerResourceV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionA2aServerResourceV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ResourceConnectionA2aServerResourceV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ResourceConnectionA2aServerResourceV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetLocation returns the Location field value if set, zero value otherwise.
func (o *ResourceConnectionA2aServerResourceV2) GetLocation() string {
	if o == nil || IsNil(o.Location) {
		var ret string
		return ret
	}
	return *o.Location
}

// GetLocationOk returns a tuple with the Location field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionA2aServerResourceV2) GetLocationOk() (*string, bool) {
	if o == nil || IsNil(o.Location) {
		return nil, false
	}
	return o.Location, true
}

// HasLocation returns a boolean if a field has been set.
func (o *ResourceConnectionA2aServerResourceV2) HasLocation() bool {
	if o != nil && !IsNil(o.Location) {
		return true
	}

	return false
}

// SetLocation gets a reference to the given string and assigns it to the Location field.
func (o *ResourceConnectionA2aServerResourceV2) SetLocation(v string) {
	o.Location = &v
}

// GetOrn returns the Orn field value
func (o *ResourceConnectionA2aServerResourceV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionA2aServerResourceV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceConnectionA2aServerResourceV2) SetOrn(v string) {
	o.Orn = v
}

// GetResourceType returns the ResourceType field value
func (o *ResourceConnectionA2aServerResourceV2) GetResourceType() ResourceConnectionA2aServerResourceTypeV2 {
	if o == nil {
		var ret ResourceConnectionA2aServerResourceTypeV2
		return ret
	}

	return o.ResourceType
}

// GetResourceTypeOk returns a tuple with the ResourceType field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionA2aServerResourceV2) GetResourceTypeOk() (*ResourceConnectionA2aServerResourceTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceType, true
}

// SetResourceType sets field value
func (o *ResourceConnectionA2aServerResourceV2) SetResourceType(v ResourceConnectionA2aServerResourceTypeV2) {
	o.ResourceType = v
}

func (o ResourceConnectionA2aServerResourceV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionA2aServerResourceV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}
	if !IsNil(o.Location) {
		toSerialize["location"] = o.Location
	}
	toSerialize["orn"] = o.Orn
	if !IsZero(o.ResourceType) {
		toSerialize["resourceType"] = o.ResourceType
	}
	return toSerialize, nil
}

func (o *ResourceConnectionA2aServerResourceV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"orn",
		"resourceType",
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

	varResourceConnectionA2aServerResourceV2 := _ResourceConnectionA2aServerResourceV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varResourceConnectionA2aServerResourceV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionA2aServerResourceV2(varResourceConnectionA2aServerResourceV2)

	return err
}

type NullableResourceConnectionA2aServerResourceV2 struct {
	value *ResourceConnectionA2aServerResourceV2
	isSet bool
}

func (v NullableResourceConnectionA2aServerResourceV2) Get() *ResourceConnectionA2aServerResourceV2 {
	return v.value
}

func (v *NullableResourceConnectionA2aServerResourceV2) Set(val *ResourceConnectionA2aServerResourceV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionA2aServerResourceV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionA2aServerResourceV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionA2aServerResourceV2(val *ResourceConnectionA2aServerResourceV2) *NullableResourceConnectionA2aServerResourceV2 {
	return &NullableResourceConnectionA2aServerResourceV2{value: val, isSet: true}
}

func (v NullableResourceConnectionA2aServerResourceV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionA2aServerResourceV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
