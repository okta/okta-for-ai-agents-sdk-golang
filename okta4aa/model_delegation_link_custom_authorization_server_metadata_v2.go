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
)

// checks if the DelegationLinkCustomAuthorizationServerMetadataV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DelegationLinkCustomAuthorizationServerMetadataV2{}

// DelegationLinkCustomAuthorizationServerMetadataV2 Metadata about the custom authorization server referenced by `to.authorizationServerOrn`. Only present when the request includes `expand=customAuthorizationServerMetadata` and the link uses a custom authorization server (i.e. `to.authorizationServerOrn` is set).
type DelegationLinkCustomAuthorizationServerMetadataV2 struct {
	// The issuer URL of the custom authorization server.
	Issuer *string `json:"issuer,omitempty"`
	// The display name of the custom authorization server.
	Name *string `json:"name,omitempty"`
}

// NewDelegationLinkCustomAuthorizationServerMetadataV2 instantiates a new DelegationLinkCustomAuthorizationServerMetadataV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDelegationLinkCustomAuthorizationServerMetadataV2() *DelegationLinkCustomAuthorizationServerMetadataV2 {
	this := DelegationLinkCustomAuthorizationServerMetadataV2{}
	return &this
}

// NewDelegationLinkCustomAuthorizationServerMetadataV2WithDefaults instantiates a new DelegationLinkCustomAuthorizationServerMetadataV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDelegationLinkCustomAuthorizationServerMetadataV2WithDefaults() *DelegationLinkCustomAuthorizationServerMetadataV2 {
	this := DelegationLinkCustomAuthorizationServerMetadataV2{}
	return &this
}

// GetIssuer returns the Issuer field value if set, zero value otherwise.
func (o *DelegationLinkCustomAuthorizationServerMetadataV2) GetIssuer() string {
	if o == nil || IsNil(o.Issuer) {
		var ret string
		return ret
	}
	return *o.Issuer
}

// GetIssuerOk returns a tuple with the Issuer field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkCustomAuthorizationServerMetadataV2) GetIssuerOk() (*string, bool) {
	if o == nil || IsNil(o.Issuer) {
		return nil, false
	}
	return o.Issuer, true
}

// HasIssuer returns a boolean if a field has been set.
func (o *DelegationLinkCustomAuthorizationServerMetadataV2) HasIssuer() bool {
	if o != nil && !IsNil(o.Issuer) {
		return true
	}

	return false
}

// SetIssuer gets a reference to the given string and assigns it to the Issuer field.
func (o *DelegationLinkCustomAuthorizationServerMetadataV2) SetIssuer(v string) {
	o.Issuer = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *DelegationLinkCustomAuthorizationServerMetadataV2) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkCustomAuthorizationServerMetadataV2) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *DelegationLinkCustomAuthorizationServerMetadataV2) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *DelegationLinkCustomAuthorizationServerMetadataV2) SetName(v string) {
	o.Name = &v
}

func (o DelegationLinkCustomAuthorizationServerMetadataV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o DelegationLinkCustomAuthorizationServerMetadataV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Issuer) {
		toSerialize["issuer"] = o.Issuer
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	return toSerialize, nil
}

type NullableDelegationLinkCustomAuthorizationServerMetadataV2 struct {
	value *DelegationLinkCustomAuthorizationServerMetadataV2
	isSet bool
}

func (v NullableDelegationLinkCustomAuthorizationServerMetadataV2) Get() *DelegationLinkCustomAuthorizationServerMetadataV2 {
	return v.value
}

func (v *NullableDelegationLinkCustomAuthorizationServerMetadataV2) Set(val *DelegationLinkCustomAuthorizationServerMetadataV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkCustomAuthorizationServerMetadataV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkCustomAuthorizationServerMetadataV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkCustomAuthorizationServerMetadataV2(val *DelegationLinkCustomAuthorizationServerMetadataV2) *NullableDelegationLinkCustomAuthorizationServerMetadataV2 {
	return &NullableDelegationLinkCustomAuthorizationServerMetadataV2{value: val, isSet: true}
}

func (v NullableDelegationLinkCustomAuthorizationServerMetadataV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkCustomAuthorizationServerMetadataV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
