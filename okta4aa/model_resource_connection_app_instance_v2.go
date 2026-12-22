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

// checks if the ResourceConnectionAppInstanceV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionAppInstanceV2{}

// ResourceConnectionAppInstanceV2 The app instance that owns the resource. Resolved by Okta and returned in responses only.
type ResourceConnectionAppInstanceV2 struct {
	// Display name of the app instance
	DisplayName *string `json:"displayName,omitempty"`
	// Image URL for the app logo
	Logo *string `json:"logo,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the app instance
	Orn                  string                        `json:"orn"`
	Links                *ResourceConnectionWebLinksV2 `json:"_links,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ResourceConnectionAppInstanceV2 ResourceConnectionAppInstanceV2

// NewResourceConnectionAppInstanceV2 instantiates a new ResourceConnectionAppInstanceV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionAppInstanceV2(orn string) *ResourceConnectionAppInstanceV2 {
	this := ResourceConnectionAppInstanceV2{}
	this.Orn = orn
	return &this
}

// NewResourceConnectionAppInstanceV2WithDefaults instantiates a new ResourceConnectionAppInstanceV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionAppInstanceV2WithDefaults() *ResourceConnectionAppInstanceV2 {
	this := ResourceConnectionAppInstanceV2{}
	return &this
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ResourceConnectionAppInstanceV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionAppInstanceV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ResourceConnectionAppInstanceV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ResourceConnectionAppInstanceV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetLogo returns the Logo field value if set, zero value otherwise.
func (o *ResourceConnectionAppInstanceV2) GetLogo() string {
	if o == nil || IsNil(o.Logo) {
		var ret string
		return ret
	}
	return *o.Logo
}

// GetLogoOk returns a tuple with the Logo field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionAppInstanceV2) GetLogoOk() (*string, bool) {
	if o == nil || IsNil(o.Logo) {
		return nil, false
	}
	return o.Logo, true
}

// HasLogo returns a boolean if a field has been set.
func (o *ResourceConnectionAppInstanceV2) HasLogo() bool {
	if o != nil && !IsNil(o.Logo) {
		return true
	}

	return false
}

// SetLogo gets a reference to the given string and assigns it to the Logo field.
func (o *ResourceConnectionAppInstanceV2) SetLogo(v string) {
	o.Logo = &v
}

// GetOrn returns the Orn field value
func (o *ResourceConnectionAppInstanceV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionAppInstanceV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceConnectionAppInstanceV2) SetOrn(v string) {
	o.Orn = v
}

// GetLinks returns the Links field value if set, zero value otherwise.
func (o *ResourceConnectionAppInstanceV2) GetLinks() ResourceConnectionWebLinksV2 {
	if o == nil || IsNil(o.Links) {
		var ret ResourceConnectionWebLinksV2
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionAppInstanceV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}
	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *ResourceConnectionAppInstanceV2) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given ResourceConnectionWebLinksV2 and assigns it to the Links field.
func (o *ResourceConnectionAppInstanceV2) SetLinks(v ResourceConnectionWebLinksV2) {
	o.Links = &v
}

func (o ResourceConnectionAppInstanceV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionAppInstanceV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}
	if !IsNil(o.Logo) {
		toSerialize["logo"] = o.Logo
	}
	toSerialize["orn"] = o.Orn
	if !IsNil(o.Links) {
		toSerialize["_links"] = o.Links
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceConnectionAppInstanceV2) UnmarshalJSON(data []byte) (err error) {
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

	varResourceConnectionAppInstanceV2 := _ResourceConnectionAppInstanceV2{}

	err = json.Unmarshal(data, &varResourceConnectionAppInstanceV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionAppInstanceV2(varResourceConnectionAppInstanceV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "logo")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceConnectionAppInstanceV2 struct {
	value *ResourceConnectionAppInstanceV2
	isSet bool
}

func (v NullableResourceConnectionAppInstanceV2) Get() *ResourceConnectionAppInstanceV2 {
	return v.value
}

func (v *NullableResourceConnectionAppInstanceV2) Set(val *ResourceConnectionAppInstanceV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionAppInstanceV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionAppInstanceV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionAppInstanceV2(val *ResourceConnectionAppInstanceV2) *NullableResourceConnectionAppInstanceV2 {
	return &NullableResourceConnectionAppInstanceV2{value: val, isSet: true}
}

func (v NullableResourceConnectionAppInstanceV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionAppInstanceV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
