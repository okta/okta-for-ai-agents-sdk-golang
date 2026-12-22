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

// checks if the ResourceConnectionServiceAccountResourceV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionServiceAccountResourceV2{}

// ResourceConnectionServiceAccountResourceV2 A service account. Okta derives the owning app instance from the service account ORN.
type ResourceConnectionServiceAccountResourceV2 struct {
	AppInstance *ResourceConnectionAppInstanceV2 `json:"appInstance,omitempty"`
	// Display name of the service account
	DisplayName *string `json:"displayName,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the service account
	Orn          string                                         `json:"orn"`
	ResourceType ResourceConnectionServiceAccountResourceTypeV2 `json:"resourceType"`
	Links        *ResourceConnectionWebLinksV2                  `json:"_links,omitempty"`
}

type _ResourceConnectionServiceAccountResourceV2 ResourceConnectionServiceAccountResourceV2

// NewResourceConnectionServiceAccountResourceV2 instantiates a new ResourceConnectionServiceAccountResourceV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionServiceAccountResourceV2(orn string, resourceType ResourceConnectionServiceAccountResourceTypeV2) *ResourceConnectionServiceAccountResourceV2 {
	this := ResourceConnectionServiceAccountResourceV2{}
	this.Orn = orn
	this.ResourceType = resourceType
	return &this
}

// NewResourceConnectionServiceAccountResourceV2WithDefaults instantiates a new ResourceConnectionServiceAccountResourceV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionServiceAccountResourceV2WithDefaults() *ResourceConnectionServiceAccountResourceV2 {
	this := ResourceConnectionServiceAccountResourceV2{}
	return &this
}

// GetAppInstance returns the AppInstance field value if set, zero value otherwise.
func (o *ResourceConnectionServiceAccountResourceV2) GetAppInstance() ResourceConnectionAppInstanceV2 {
	if o == nil || IsNil(o.AppInstance) {
		var ret ResourceConnectionAppInstanceV2
		return ret
	}
	return *o.AppInstance
}

// GetAppInstanceOk returns a tuple with the AppInstance field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionServiceAccountResourceV2) GetAppInstanceOk() (*ResourceConnectionAppInstanceV2, bool) {
	if o == nil || IsNil(o.AppInstance) {
		return nil, false
	}
	return o.AppInstance, true
}

// HasAppInstance returns a boolean if a field has been set.
func (o *ResourceConnectionServiceAccountResourceV2) HasAppInstance() bool {
	if o != nil && !IsNil(o.AppInstance) {
		return true
	}

	return false
}

// SetAppInstance gets a reference to the given ResourceConnectionAppInstanceV2 and assigns it to the AppInstance field.
func (o *ResourceConnectionServiceAccountResourceV2) SetAppInstance(v ResourceConnectionAppInstanceV2) {
	o.AppInstance = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ResourceConnectionServiceAccountResourceV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionServiceAccountResourceV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ResourceConnectionServiceAccountResourceV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ResourceConnectionServiceAccountResourceV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetOrn returns the Orn field value
func (o *ResourceConnectionServiceAccountResourceV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionServiceAccountResourceV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceConnectionServiceAccountResourceV2) SetOrn(v string) {
	o.Orn = v
}

// GetResourceType returns the ResourceType field value
func (o *ResourceConnectionServiceAccountResourceV2) GetResourceType() ResourceConnectionServiceAccountResourceTypeV2 {
	if o == nil {
		var ret ResourceConnectionServiceAccountResourceTypeV2
		return ret
	}

	return o.ResourceType
}

// GetResourceTypeOk returns a tuple with the ResourceType field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionServiceAccountResourceV2) GetResourceTypeOk() (*ResourceConnectionServiceAccountResourceTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceType, true
}

// SetResourceType sets field value
func (o *ResourceConnectionServiceAccountResourceV2) SetResourceType(v ResourceConnectionServiceAccountResourceTypeV2) {
	o.ResourceType = v
}

// GetLinks returns the Links field value if set, zero value otherwise.
func (o *ResourceConnectionServiceAccountResourceV2) GetLinks() ResourceConnectionWebLinksV2 {
	if o == nil || IsNil(o.Links) {
		var ret ResourceConnectionWebLinksV2
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionServiceAccountResourceV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}
	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *ResourceConnectionServiceAccountResourceV2) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given ResourceConnectionWebLinksV2 and assigns it to the Links field.
func (o *ResourceConnectionServiceAccountResourceV2) SetLinks(v ResourceConnectionWebLinksV2) {
	o.Links = &v
}

func (o ResourceConnectionServiceAccountResourceV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionServiceAccountResourceV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AppInstance) {
		toSerialize["appInstance"] = o.AppInstance
	}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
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

func (o *ResourceConnectionServiceAccountResourceV2) UnmarshalJSON(data []byte) (err error) {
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

	varResourceConnectionServiceAccountResourceV2 := _ResourceConnectionServiceAccountResourceV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varResourceConnectionServiceAccountResourceV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionServiceAccountResourceV2(varResourceConnectionServiceAccountResourceV2)

	return err
}

type NullableResourceConnectionServiceAccountResourceV2 struct {
	value *ResourceConnectionServiceAccountResourceV2
	isSet bool
}

func (v NullableResourceConnectionServiceAccountResourceV2) Get() *ResourceConnectionServiceAccountResourceV2 {
	return v.value
}

func (v *NullableResourceConnectionServiceAccountResourceV2) Set(val *ResourceConnectionServiceAccountResourceV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionServiceAccountResourceV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionServiceAccountResourceV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionServiceAccountResourceV2(val *ResourceConnectionServiceAccountResourceV2) *NullableResourceConnectionServiceAccountResourceV2 {
	return &NullableResourceConnectionServiceAccountResourceV2{value: val, isSet: true}
}

func (v NullableResourceConnectionServiceAccountResourceV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionServiceAccountResourceV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
