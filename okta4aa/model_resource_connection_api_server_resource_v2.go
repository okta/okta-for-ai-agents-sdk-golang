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

// checks if the ResourceConnectionApiServerResourceV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionApiServerResourceV2{}

// ResourceConnectionApiServerResourceV2 A third-party API server. For an `IDENTITY_ASSERTION` connection, the API server must be linked to an app instance.
type ResourceConnectionApiServerResourceV2 struct {
	AppInstance *ResourceConnectionAppInstanceV2 `json:"appInstance,omitempty"`
	// Display name of the API server
	DisplayName *string `json:"displayName,omitempty"`
	// URL of the API server. Derived by Okta from the resource server and read-only. It is different from `resourceIdentifier`, which is the token audience that clients can set on create and change with PATCH. Omitted for an API server that's registered for an app instance (when `appInstance` is returned).
	Location *string `json:"location,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the third-party API server
	Orn          string                                    `json:"orn"`
	ResourceType ResourceConnectionApiServerResourceTypeV2 `json:"resourceType"`
}

type _ResourceConnectionApiServerResourceV2 ResourceConnectionApiServerResourceV2

// NewResourceConnectionApiServerResourceV2 instantiates a new ResourceConnectionApiServerResourceV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionApiServerResourceV2(orn string, resourceType ResourceConnectionApiServerResourceTypeV2) *ResourceConnectionApiServerResourceV2 {
	this := ResourceConnectionApiServerResourceV2{}
	this.Orn = orn
	this.ResourceType = resourceType
	return &this
}

// NewResourceConnectionApiServerResourceV2WithDefaults instantiates a new ResourceConnectionApiServerResourceV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionApiServerResourceV2WithDefaults() *ResourceConnectionApiServerResourceV2 {
	this := ResourceConnectionApiServerResourceV2{}
	return &this
}

// GetAppInstance returns the AppInstance field value if set, zero value otherwise.
func (o *ResourceConnectionApiServerResourceV2) GetAppInstance() ResourceConnectionAppInstanceV2 {
	if o == nil || IsNil(o.AppInstance) {
		var ret ResourceConnectionAppInstanceV2
		return ret
	}
	return *o.AppInstance
}

// GetAppInstanceOk returns a tuple with the AppInstance field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionApiServerResourceV2) GetAppInstanceOk() (*ResourceConnectionAppInstanceV2, bool) {
	if o == nil || IsNil(o.AppInstance) {
		return nil, false
	}
	return o.AppInstance, true
}

// HasAppInstance returns a boolean if a field has been set.
func (o *ResourceConnectionApiServerResourceV2) HasAppInstance() bool {
	if o != nil && !IsNil(o.AppInstance) {
		return true
	}

	return false
}

// SetAppInstance gets a reference to the given ResourceConnectionAppInstanceV2 and assigns it to the AppInstance field.
func (o *ResourceConnectionApiServerResourceV2) SetAppInstance(v ResourceConnectionAppInstanceV2) {
	o.AppInstance = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ResourceConnectionApiServerResourceV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionApiServerResourceV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ResourceConnectionApiServerResourceV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ResourceConnectionApiServerResourceV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetLocation returns the Location field value if set, zero value otherwise.
func (o *ResourceConnectionApiServerResourceV2) GetLocation() string {
	if o == nil || IsNil(o.Location) {
		var ret string
		return ret
	}
	return *o.Location
}

// GetLocationOk returns a tuple with the Location field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionApiServerResourceV2) GetLocationOk() (*string, bool) {
	if o == nil || IsNil(o.Location) {
		return nil, false
	}
	return o.Location, true
}

// HasLocation returns a boolean if a field has been set.
func (o *ResourceConnectionApiServerResourceV2) HasLocation() bool {
	if o != nil && !IsNil(o.Location) {
		return true
	}

	return false
}

// SetLocation gets a reference to the given string and assigns it to the Location field.
func (o *ResourceConnectionApiServerResourceV2) SetLocation(v string) {
	o.Location = &v
}

// GetOrn returns the Orn field value
func (o *ResourceConnectionApiServerResourceV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionApiServerResourceV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceConnectionApiServerResourceV2) SetOrn(v string) {
	o.Orn = v
}

// GetResourceType returns the ResourceType field value
func (o *ResourceConnectionApiServerResourceV2) GetResourceType() ResourceConnectionApiServerResourceTypeV2 {
	if o == nil {
		var ret ResourceConnectionApiServerResourceTypeV2
		return ret
	}

	return o.ResourceType
}

// GetResourceTypeOk returns a tuple with the ResourceType field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionApiServerResourceV2) GetResourceTypeOk() (*ResourceConnectionApiServerResourceTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceType, true
}

// SetResourceType sets field value
func (o *ResourceConnectionApiServerResourceV2) SetResourceType(v ResourceConnectionApiServerResourceTypeV2) {
	o.ResourceType = v
}

func (o ResourceConnectionApiServerResourceV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionApiServerResourceV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AppInstance) {
		toSerialize["appInstance"] = o.AppInstance
	}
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

func (o *ResourceConnectionApiServerResourceV2) UnmarshalJSON(data []byte) (err error) {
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

	varResourceConnectionApiServerResourceV2 := _ResourceConnectionApiServerResourceV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varResourceConnectionApiServerResourceV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionApiServerResourceV2(varResourceConnectionApiServerResourceV2)

	return err
}

type NullableResourceConnectionApiServerResourceV2 struct {
	value *ResourceConnectionApiServerResourceV2
	isSet bool
}

func (v NullableResourceConnectionApiServerResourceV2) Get() *ResourceConnectionApiServerResourceV2 {
	return v.value
}

func (v *NullableResourceConnectionApiServerResourceV2) Set(val *ResourceConnectionApiServerResourceV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionApiServerResourceV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionApiServerResourceV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionApiServerResourceV2(val *ResourceConnectionApiServerResourceV2) *NullableResourceConnectionApiServerResourceV2 {
	return &NullableResourceConnectionApiServerResourceV2{value: val, isSet: true}
}

func (v NullableResourceConnectionApiServerResourceV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionApiServerResourceV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
