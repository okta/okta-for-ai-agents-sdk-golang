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

// checks if the DelegationLinkAppMetadataV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DelegationLinkAppMetadataV2{}

// DelegationLinkAppMetadataV2 Metadata about the OAuth 2.0 client referenced by `from.clientOrn`. Only present when the request includes `expand=appMetadata` and the `from` client is a publicly registered app. Individual fields are populated on a best-effort basis and may be absent when the underlying value is unknown or not publicly exposed for the given client.
type DelegationLinkAppMetadataV2 struct {
	ApplicationType *OktaAuthorizationServerApplicationTypeV2 `json:"applicationType,omitempty"`
	// The display name of the client application.
	ClientName *string `json:"clientName,omitempty"`
	// The OAuth 2.0 grant types supported by the client application. Omitted when no public grant types apply.
	GrantTypes []OktaAuthorizationServerGrantTypeV2 `json:"grantTypes,omitempty"`
}

// NewDelegationLinkAppMetadataV2 instantiates a new DelegationLinkAppMetadataV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDelegationLinkAppMetadataV2() *DelegationLinkAppMetadataV2 {
	this := DelegationLinkAppMetadataV2{}
	return &this
}

// NewDelegationLinkAppMetadataV2WithDefaults instantiates a new DelegationLinkAppMetadataV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDelegationLinkAppMetadataV2WithDefaults() *DelegationLinkAppMetadataV2 {
	this := DelegationLinkAppMetadataV2{}
	return &this
}

// GetApplicationType returns the ApplicationType field value if set, zero value otherwise.
func (o *DelegationLinkAppMetadataV2) GetApplicationType() OktaAuthorizationServerApplicationTypeV2 {
	if o == nil || IsNil(o.ApplicationType) {
		var ret OktaAuthorizationServerApplicationTypeV2
		return ret
	}
	return *o.ApplicationType
}

// GetApplicationTypeOk returns a tuple with the ApplicationType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkAppMetadataV2) GetApplicationTypeOk() (*OktaAuthorizationServerApplicationTypeV2, bool) {
	if o == nil || IsNil(o.ApplicationType) {
		return nil, false
	}
	return o.ApplicationType, true
}

// HasApplicationType returns a boolean if a field has been set.
func (o *DelegationLinkAppMetadataV2) HasApplicationType() bool {
	if o != nil && !IsNil(o.ApplicationType) {
		return true
	}

	return false
}

// SetApplicationType gets a reference to the given OktaAuthorizationServerApplicationTypeV2 and assigns it to the ApplicationType field.
func (o *DelegationLinkAppMetadataV2) SetApplicationType(v OktaAuthorizationServerApplicationTypeV2) {
	o.ApplicationType = &v
}

// GetClientName returns the ClientName field value if set, zero value otherwise.
func (o *DelegationLinkAppMetadataV2) GetClientName() string {
	if o == nil || IsNil(o.ClientName) {
		var ret string
		return ret
	}
	return *o.ClientName
}

// GetClientNameOk returns a tuple with the ClientName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkAppMetadataV2) GetClientNameOk() (*string, bool) {
	if o == nil || IsNil(o.ClientName) {
		return nil, false
	}
	return o.ClientName, true
}

// HasClientName returns a boolean if a field has been set.
func (o *DelegationLinkAppMetadataV2) HasClientName() bool {
	if o != nil && !IsNil(o.ClientName) {
		return true
	}

	return false
}

// SetClientName gets a reference to the given string and assigns it to the ClientName field.
func (o *DelegationLinkAppMetadataV2) SetClientName(v string) {
	o.ClientName = &v
}

// GetGrantTypes returns the GrantTypes field value if set, zero value otherwise.
func (o *DelegationLinkAppMetadataV2) GetGrantTypes() []OktaAuthorizationServerGrantTypeV2 {
	if o == nil || IsNil(o.GrantTypes) {
		var ret []OktaAuthorizationServerGrantTypeV2
		return ret
	}
	return o.GrantTypes
}

// GetGrantTypesOk returns a tuple with the GrantTypes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkAppMetadataV2) GetGrantTypesOk() ([]OktaAuthorizationServerGrantTypeV2, bool) {
	if o == nil || IsNil(o.GrantTypes) {
		return nil, false
	}
	return o.GrantTypes, true
}

// HasGrantTypes returns a boolean if a field has been set.
func (o *DelegationLinkAppMetadataV2) HasGrantTypes() bool {
	if o != nil && !IsNil(o.GrantTypes) {
		return true
	}

	return false
}

// SetGrantTypes gets a reference to the given []OktaAuthorizationServerGrantTypeV2 and assigns it to the GrantTypes field.
func (o *DelegationLinkAppMetadataV2) SetGrantTypes(v []OktaAuthorizationServerGrantTypeV2) {
	o.GrantTypes = v
}

func (o DelegationLinkAppMetadataV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o DelegationLinkAppMetadataV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ApplicationType) {
		toSerialize["applicationType"] = o.ApplicationType
	}
	if !IsNil(o.ClientName) {
		toSerialize["clientName"] = o.ClientName
	}
	if !IsNil(o.GrantTypes) {
		toSerialize["grantTypes"] = o.GrantTypes
	}
	return toSerialize, nil
}

type NullableDelegationLinkAppMetadataV2 struct {
	value *DelegationLinkAppMetadataV2
	isSet bool
}

func (v NullableDelegationLinkAppMetadataV2) Get() *DelegationLinkAppMetadataV2 {
	return v.value
}

func (v *NullableDelegationLinkAppMetadataV2) Set(val *DelegationLinkAppMetadataV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkAppMetadataV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkAppMetadataV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkAppMetadataV2(val *DelegationLinkAppMetadataV2) *NullableDelegationLinkAppMetadataV2 {
	return &NullableDelegationLinkAppMetadataV2{value: val, isSet: true}
}

func (v NullableDelegationLinkAppMetadataV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkAppMetadataV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
