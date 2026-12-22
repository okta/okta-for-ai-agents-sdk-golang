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

// checks if the ResourceConnectionVaultSecretResourceV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionVaultSecretResourceV2{}

// ResourceConnectionVaultSecretResourceV2 A vaulted secret
type ResourceConnectionVaultSecretResourceV2 struct {
	// Description of the vaulted secret
	Description *string `json:"description,omitempty"`
	// Display name of the vaulted secret
	DisplayName *string `json:"displayName,omitempty"`
	// Path of the secret in Okta Privileged Access. Derived by Okta from the resource server and read-only. It is different from `resourceIdentifier`, which is the token audience that clients can set on create and change with PATCH.
	Location *string `json:"location,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the vaulted secret
	Orn          string                                      `json:"orn"`
	ResourceType ResourceConnectionVaultSecretResourceTypeV2 `json:"resourceType"`
	Links        *ResourceConnectionWebLinksV2               `json:"_links,omitempty"`
}

type _ResourceConnectionVaultSecretResourceV2 ResourceConnectionVaultSecretResourceV2

// NewResourceConnectionVaultSecretResourceV2 instantiates a new ResourceConnectionVaultSecretResourceV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionVaultSecretResourceV2(orn string, resourceType ResourceConnectionVaultSecretResourceTypeV2) *ResourceConnectionVaultSecretResourceV2 {
	this := ResourceConnectionVaultSecretResourceV2{}
	this.Orn = orn
	this.ResourceType = resourceType
	return &this
}

// NewResourceConnectionVaultSecretResourceV2WithDefaults instantiates a new ResourceConnectionVaultSecretResourceV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionVaultSecretResourceV2WithDefaults() *ResourceConnectionVaultSecretResourceV2 {
	this := ResourceConnectionVaultSecretResourceV2{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ResourceConnectionVaultSecretResourceV2) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionVaultSecretResourceV2) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ResourceConnectionVaultSecretResourceV2) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ResourceConnectionVaultSecretResourceV2) SetDescription(v string) {
	o.Description = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ResourceConnectionVaultSecretResourceV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionVaultSecretResourceV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ResourceConnectionVaultSecretResourceV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ResourceConnectionVaultSecretResourceV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetLocation returns the Location field value if set, zero value otherwise.
func (o *ResourceConnectionVaultSecretResourceV2) GetLocation() string {
	if o == nil || IsNil(o.Location) {
		var ret string
		return ret
	}
	return *o.Location
}

// GetLocationOk returns a tuple with the Location field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionVaultSecretResourceV2) GetLocationOk() (*string, bool) {
	if o == nil || IsNil(o.Location) {
		return nil, false
	}
	return o.Location, true
}

// HasLocation returns a boolean if a field has been set.
func (o *ResourceConnectionVaultSecretResourceV2) HasLocation() bool {
	if o != nil && !IsNil(o.Location) {
		return true
	}

	return false
}

// SetLocation gets a reference to the given string and assigns it to the Location field.
func (o *ResourceConnectionVaultSecretResourceV2) SetLocation(v string) {
	o.Location = &v
}

// GetOrn returns the Orn field value
func (o *ResourceConnectionVaultSecretResourceV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionVaultSecretResourceV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceConnectionVaultSecretResourceV2) SetOrn(v string) {
	o.Orn = v
}

// GetResourceType returns the ResourceType field value
func (o *ResourceConnectionVaultSecretResourceV2) GetResourceType() ResourceConnectionVaultSecretResourceTypeV2 {
	if o == nil {
		var ret ResourceConnectionVaultSecretResourceTypeV2
		return ret
	}

	return o.ResourceType
}

// GetResourceTypeOk returns a tuple with the ResourceType field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionVaultSecretResourceV2) GetResourceTypeOk() (*ResourceConnectionVaultSecretResourceTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceType, true
}

// SetResourceType sets field value
func (o *ResourceConnectionVaultSecretResourceV2) SetResourceType(v ResourceConnectionVaultSecretResourceTypeV2) {
	o.ResourceType = v
}

// GetLinks returns the Links field value if set, zero value otherwise.
func (o *ResourceConnectionVaultSecretResourceV2) GetLinks() ResourceConnectionWebLinksV2 {
	if o == nil || IsNil(o.Links) {
		var ret ResourceConnectionWebLinksV2
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionVaultSecretResourceV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}
	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *ResourceConnectionVaultSecretResourceV2) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given ResourceConnectionWebLinksV2 and assigns it to the Links field.
func (o *ResourceConnectionVaultSecretResourceV2) SetLinks(v ResourceConnectionWebLinksV2) {
	o.Links = &v
}

func (o ResourceConnectionVaultSecretResourceV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionVaultSecretResourceV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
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
	if !IsNil(o.Links) {
		toSerialize["_links"] = o.Links
	}
	return toSerialize, nil
}

func (o *ResourceConnectionVaultSecretResourceV2) UnmarshalJSON(data []byte) (err error) {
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

	varResourceConnectionVaultSecretResourceV2 := _ResourceConnectionVaultSecretResourceV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varResourceConnectionVaultSecretResourceV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionVaultSecretResourceV2(varResourceConnectionVaultSecretResourceV2)

	return err
}

type NullableResourceConnectionVaultSecretResourceV2 struct {
	value *ResourceConnectionVaultSecretResourceV2
	isSet bool
}

func (v NullableResourceConnectionVaultSecretResourceV2) Get() *ResourceConnectionVaultSecretResourceV2 {
	return v.value
}

func (v *NullableResourceConnectionVaultSecretResourceV2) Set(val *ResourceConnectionVaultSecretResourceV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionVaultSecretResourceV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionVaultSecretResourceV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionVaultSecretResourceV2(val *ResourceConnectionVaultSecretResourceV2) *NullableResourceConnectionVaultSecretResourceV2 {
	return &NullableResourceConnectionVaultSecretResourceV2{value: val, isSet: true}
}

func (v NullableResourceConnectionVaultSecretResourceV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionVaultSecretResourceV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
