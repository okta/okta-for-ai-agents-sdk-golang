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

// checks if the DelegationLinkToV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DelegationLinkToV2{}

// DelegationLinkToV2 The target resource for the delegation link
type DelegationLinkToV2 struct {
	// The [Okta Resource Name (ORN)](/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the custom authorization server that protects the target resource.
	AuthorizationServerOrn *string `json:"authorizationServerOrn,omitempty"`
	// The [Okta Resource Name (ORN)](/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the target resource
	ResourceOrn string `json:"resourceOrn"`
}

type _DelegationLinkToV2 DelegationLinkToV2

// NewDelegationLinkToV2 instantiates a new DelegationLinkToV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDelegationLinkToV2(resourceOrn string) *DelegationLinkToV2 {
	this := DelegationLinkToV2{}
	this.ResourceOrn = resourceOrn
	return &this
}

// NewDelegationLinkToV2WithDefaults instantiates a new DelegationLinkToV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDelegationLinkToV2WithDefaults() *DelegationLinkToV2 {
	this := DelegationLinkToV2{}
	return &this
}

// GetAuthorizationServerOrn returns the AuthorizationServerOrn field value if set, zero value otherwise.
func (o *DelegationLinkToV2) GetAuthorizationServerOrn() string {
	if o == nil || IsNil(o.AuthorizationServerOrn) {
		var ret string
		return ret
	}
	return *o.AuthorizationServerOrn
}

// GetAuthorizationServerOrnOk returns a tuple with the AuthorizationServerOrn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkToV2) GetAuthorizationServerOrnOk() (*string, bool) {
	if o == nil || IsNil(o.AuthorizationServerOrn) {
		return nil, false
	}
	return o.AuthorizationServerOrn, true
}

// HasAuthorizationServerOrn returns a boolean if a field has been set.
func (o *DelegationLinkToV2) HasAuthorizationServerOrn() bool {
	if o != nil && !IsNil(o.AuthorizationServerOrn) {
		return true
	}

	return false
}

// SetAuthorizationServerOrn gets a reference to the given string and assigns it to the AuthorizationServerOrn field.
func (o *DelegationLinkToV2) SetAuthorizationServerOrn(v string) {
	o.AuthorizationServerOrn = &v
}

// GetResourceOrn returns the ResourceOrn field value
func (o *DelegationLinkToV2) GetResourceOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceOrn
}

// GetResourceOrnOk returns a tuple with the ResourceOrn field value
// and a boolean to check if the value has been set.
func (o *DelegationLinkToV2) GetResourceOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceOrn, true
}

// SetResourceOrn sets field value
func (o *DelegationLinkToV2) SetResourceOrn(v string) {
	o.ResourceOrn = v
}

func (o DelegationLinkToV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o DelegationLinkToV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AuthorizationServerOrn) {
		toSerialize["authorizationServerOrn"] = o.AuthorizationServerOrn
	}
	toSerialize["resourceOrn"] = o.ResourceOrn
	return toSerialize, nil
}

func (o *DelegationLinkToV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"resourceOrn",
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

	varDelegationLinkToV2 := _DelegationLinkToV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varDelegationLinkToV2)

	if err != nil {
		return err
	}

	*o = DelegationLinkToV2(varDelegationLinkToV2)

	return err
}

type NullableDelegationLinkToV2 struct {
	value *DelegationLinkToV2
	isSet bool
}

func (v NullableDelegationLinkToV2) Get() *DelegationLinkToV2 {
	return v.value
}

func (v *NullableDelegationLinkToV2) Set(val *DelegationLinkToV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkToV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkToV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkToV2(val *DelegationLinkToV2) *NullableDelegationLinkToV2 {
	return &NullableDelegationLinkToV2{value: val, isSet: true}
}

func (v NullableDelegationLinkToV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkToV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
