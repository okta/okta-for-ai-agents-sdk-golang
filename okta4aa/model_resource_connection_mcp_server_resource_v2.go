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

// checks if the ResourceConnectionMcpServerResourceV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionMcpServerResourceV2{}

// ResourceConnectionMcpServerResourceV2 A third-party MCP server
type ResourceConnectionMcpServerResourceV2 struct {
	// Display name of the MCP server
	DisplayName *string `json:"displayName,omitempty"`
	// URL of the MCP server. Derived by Okta from the resource server and read-only.
	Location *string `json:"location,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the third-party MCP server
	Orn          string                                    `json:"orn"`
	ResourceType ResourceConnectionMcpServerResourceTypeV2 `json:"resourceType"`
	Links        *ResourceConnectionWebLinksV2             `json:"_links,omitempty"`
}

type _ResourceConnectionMcpServerResourceV2 ResourceConnectionMcpServerResourceV2

// NewResourceConnectionMcpServerResourceV2 instantiates a new ResourceConnectionMcpServerResourceV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionMcpServerResourceV2(orn string, resourceType ResourceConnectionMcpServerResourceTypeV2) *ResourceConnectionMcpServerResourceV2 {
	this := ResourceConnectionMcpServerResourceV2{}
	this.Orn = orn
	this.ResourceType = resourceType
	return &this
}

// NewResourceConnectionMcpServerResourceV2WithDefaults instantiates a new ResourceConnectionMcpServerResourceV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionMcpServerResourceV2WithDefaults() *ResourceConnectionMcpServerResourceV2 {
	this := ResourceConnectionMcpServerResourceV2{}
	return &this
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ResourceConnectionMcpServerResourceV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionMcpServerResourceV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ResourceConnectionMcpServerResourceV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ResourceConnectionMcpServerResourceV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetLocation returns the Location field value if set, zero value otherwise.
func (o *ResourceConnectionMcpServerResourceV2) GetLocation() string {
	if o == nil || IsNil(o.Location) {
		var ret string
		return ret
	}
	return *o.Location
}

// GetLocationOk returns a tuple with the Location field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionMcpServerResourceV2) GetLocationOk() (*string, bool) {
	if o == nil || IsNil(o.Location) {
		return nil, false
	}
	return o.Location, true
}

// HasLocation returns a boolean if a field has been set.
func (o *ResourceConnectionMcpServerResourceV2) HasLocation() bool {
	if o != nil && !IsNil(o.Location) {
		return true
	}

	return false
}

// SetLocation gets a reference to the given string and assigns it to the Location field.
func (o *ResourceConnectionMcpServerResourceV2) SetLocation(v string) {
	o.Location = &v
}

// GetOrn returns the Orn field value
func (o *ResourceConnectionMcpServerResourceV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionMcpServerResourceV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceConnectionMcpServerResourceV2) SetOrn(v string) {
	o.Orn = v
}

// GetResourceType returns the ResourceType field value
func (o *ResourceConnectionMcpServerResourceV2) GetResourceType() ResourceConnectionMcpServerResourceTypeV2 {
	if o == nil {
		var ret ResourceConnectionMcpServerResourceTypeV2
		return ret
	}

	return o.ResourceType
}

// GetResourceTypeOk returns a tuple with the ResourceType field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionMcpServerResourceV2) GetResourceTypeOk() (*ResourceConnectionMcpServerResourceTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceType, true
}

// SetResourceType sets field value
func (o *ResourceConnectionMcpServerResourceV2) SetResourceType(v ResourceConnectionMcpServerResourceTypeV2) {
	o.ResourceType = v
}

// GetLinks returns the Links field value if set, zero value otherwise.
func (o *ResourceConnectionMcpServerResourceV2) GetLinks() ResourceConnectionWebLinksV2 {
	if o == nil || IsNil(o.Links) {
		var ret ResourceConnectionWebLinksV2
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionMcpServerResourceV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}
	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *ResourceConnectionMcpServerResourceV2) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given ResourceConnectionWebLinksV2 and assigns it to the Links field.
func (o *ResourceConnectionMcpServerResourceV2) SetLinks(v ResourceConnectionWebLinksV2) {
	o.Links = &v
}

func (o ResourceConnectionMcpServerResourceV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionMcpServerResourceV2) ToMap() (map[string]interface{}, error) {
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
	if !IsNil(o.Links) {
		toSerialize["_links"] = o.Links
	}
	return toSerialize, nil
}

func (o *ResourceConnectionMcpServerResourceV2) UnmarshalJSON(data []byte) (err error) {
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

	varResourceConnectionMcpServerResourceV2 := _ResourceConnectionMcpServerResourceV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varResourceConnectionMcpServerResourceV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionMcpServerResourceV2(varResourceConnectionMcpServerResourceV2)

	return err
}

type NullableResourceConnectionMcpServerResourceV2 struct {
	value *ResourceConnectionMcpServerResourceV2
	isSet bool
}

func (v NullableResourceConnectionMcpServerResourceV2) Get() *ResourceConnectionMcpServerResourceV2 {
	return v.value
}

func (v *NullableResourceConnectionMcpServerResourceV2) Set(val *ResourceConnectionMcpServerResourceV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionMcpServerResourceV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionMcpServerResourceV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionMcpServerResourceV2(val *ResourceConnectionMcpServerResourceV2) *NullableResourceConnectionMcpServerResourceV2 {
	return &NullableResourceConnectionMcpServerResourceV2{value: val, isSet: true}
}

func (v NullableResourceConnectionMcpServerResourceV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionMcpServerResourceV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
