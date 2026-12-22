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

// checks if the DelegationLinkEmbeddedV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DelegationLinkEmbeddedV2{}

// DelegationLinkEmbeddedV2 Additional data embedded on a delegation link via the `expand` query parameter. Each property is only present when the corresponding `expand` value was requested and the underlying data exists for the link.
type DelegationLinkEmbeddedV2 struct {
	AgentMetadata                     *DelegationLinkAgentMetadataV2                     `json:"agentMetadata,omitempty"`
	AppMetadata                       *DelegationLinkAppMetadataV2                       `json:"appMetadata,omitempty"`
	CustomAuthorizationServerMetadata *DelegationLinkCustomAuthorizationServerMetadataV2 `json:"customAuthorizationServerMetadata,omitempty"`
}

// NewDelegationLinkEmbeddedV2 instantiates a new DelegationLinkEmbeddedV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDelegationLinkEmbeddedV2() *DelegationLinkEmbeddedV2 {
	this := DelegationLinkEmbeddedV2{}
	return &this
}

// NewDelegationLinkEmbeddedV2WithDefaults instantiates a new DelegationLinkEmbeddedV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDelegationLinkEmbeddedV2WithDefaults() *DelegationLinkEmbeddedV2 {
	this := DelegationLinkEmbeddedV2{}
	return &this
}

// GetAgentMetadata returns the AgentMetadata field value if set, zero value otherwise.
func (o *DelegationLinkEmbeddedV2) GetAgentMetadata() DelegationLinkAgentMetadataV2 {
	if o == nil || IsNil(o.AgentMetadata) {
		var ret DelegationLinkAgentMetadataV2
		return ret
	}
	return *o.AgentMetadata
}

// GetAgentMetadataOk returns a tuple with the AgentMetadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkEmbeddedV2) GetAgentMetadataOk() (*DelegationLinkAgentMetadataV2, bool) {
	if o == nil || IsNil(o.AgentMetadata) {
		return nil, false
	}
	return o.AgentMetadata, true
}

// HasAgentMetadata returns a boolean if a field has been set.
func (o *DelegationLinkEmbeddedV2) HasAgentMetadata() bool {
	if o != nil && !IsNil(o.AgentMetadata) {
		return true
	}

	return false
}

// SetAgentMetadata gets a reference to the given DelegationLinkAgentMetadataV2 and assigns it to the AgentMetadata field.
func (o *DelegationLinkEmbeddedV2) SetAgentMetadata(v DelegationLinkAgentMetadataV2) {
	o.AgentMetadata = &v
}

// GetAppMetadata returns the AppMetadata field value if set, zero value otherwise.
func (o *DelegationLinkEmbeddedV2) GetAppMetadata() DelegationLinkAppMetadataV2 {
	if o == nil || IsNil(o.AppMetadata) {
		var ret DelegationLinkAppMetadataV2
		return ret
	}
	return *o.AppMetadata
}

// GetAppMetadataOk returns a tuple with the AppMetadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkEmbeddedV2) GetAppMetadataOk() (*DelegationLinkAppMetadataV2, bool) {
	if o == nil || IsNil(o.AppMetadata) {
		return nil, false
	}
	return o.AppMetadata, true
}

// HasAppMetadata returns a boolean if a field has been set.
func (o *DelegationLinkEmbeddedV2) HasAppMetadata() bool {
	if o != nil && !IsNil(o.AppMetadata) {
		return true
	}

	return false
}

// SetAppMetadata gets a reference to the given DelegationLinkAppMetadataV2 and assigns it to the AppMetadata field.
func (o *DelegationLinkEmbeddedV2) SetAppMetadata(v DelegationLinkAppMetadataV2) {
	o.AppMetadata = &v
}

// GetCustomAuthorizationServerMetadata returns the CustomAuthorizationServerMetadata field value if set, zero value otherwise.
func (o *DelegationLinkEmbeddedV2) GetCustomAuthorizationServerMetadata() DelegationLinkCustomAuthorizationServerMetadataV2 {
	if o == nil || IsNil(o.CustomAuthorizationServerMetadata) {
		var ret DelegationLinkCustomAuthorizationServerMetadataV2
		return ret
	}
	return *o.CustomAuthorizationServerMetadata
}

// GetCustomAuthorizationServerMetadataOk returns a tuple with the CustomAuthorizationServerMetadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkEmbeddedV2) GetCustomAuthorizationServerMetadataOk() (*DelegationLinkCustomAuthorizationServerMetadataV2, bool) {
	if o == nil || IsNil(o.CustomAuthorizationServerMetadata) {
		return nil, false
	}
	return o.CustomAuthorizationServerMetadata, true
}

// HasCustomAuthorizationServerMetadata returns a boolean if a field has been set.
func (o *DelegationLinkEmbeddedV2) HasCustomAuthorizationServerMetadata() bool {
	if o != nil && !IsNil(o.CustomAuthorizationServerMetadata) {
		return true
	}

	return false
}

// SetCustomAuthorizationServerMetadata gets a reference to the given DelegationLinkCustomAuthorizationServerMetadataV2 and assigns it to the CustomAuthorizationServerMetadata field.
func (o *DelegationLinkEmbeddedV2) SetCustomAuthorizationServerMetadata(v DelegationLinkCustomAuthorizationServerMetadataV2) {
	o.CustomAuthorizationServerMetadata = &v
}

func (o DelegationLinkEmbeddedV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o DelegationLinkEmbeddedV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AgentMetadata) {
		toSerialize["agentMetadata"] = o.AgentMetadata
	}
	if !IsNil(o.AppMetadata) {
		toSerialize["appMetadata"] = o.AppMetadata
	}
	if !IsNil(o.CustomAuthorizationServerMetadata) {
		toSerialize["customAuthorizationServerMetadata"] = o.CustomAuthorizationServerMetadata
	}
	return toSerialize, nil
}

type NullableDelegationLinkEmbeddedV2 struct {
	value *DelegationLinkEmbeddedV2
	isSet bool
}

func (v NullableDelegationLinkEmbeddedV2) Get() *DelegationLinkEmbeddedV2 {
	return v.value
}

func (v *NullableDelegationLinkEmbeddedV2) Set(val *DelegationLinkEmbeddedV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkEmbeddedV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkEmbeddedV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkEmbeddedV2(val *DelegationLinkEmbeddedV2) *NullableDelegationLinkEmbeddedV2 {
	return &NullableDelegationLinkEmbeddedV2{value: val, isSet: true}
}

func (v NullableDelegationLinkEmbeddedV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkEmbeddedV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
