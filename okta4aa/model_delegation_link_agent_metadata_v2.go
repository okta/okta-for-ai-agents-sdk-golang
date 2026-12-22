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

// checks if the DelegationLinkAgentMetadataV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DelegationLinkAgentMetadataV2{}

// DelegationLinkAgentMetadataV2 Metadata about the AI agent referenced by `from.clientOrn`. Only present when the request includes `expand=agentMetadata` and the `from` client is an AI agent (workload principal).
type DelegationLinkAgentMetadataV2 struct {
	// The display name of the AI agent.
	Name *string `json:"name,omitempty"`
}

// NewDelegationLinkAgentMetadataV2 instantiates a new DelegationLinkAgentMetadataV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDelegationLinkAgentMetadataV2() *DelegationLinkAgentMetadataV2 {
	this := DelegationLinkAgentMetadataV2{}
	return &this
}

// NewDelegationLinkAgentMetadataV2WithDefaults instantiates a new DelegationLinkAgentMetadataV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDelegationLinkAgentMetadataV2WithDefaults() *DelegationLinkAgentMetadataV2 {
	this := DelegationLinkAgentMetadataV2{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *DelegationLinkAgentMetadataV2) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkAgentMetadataV2) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *DelegationLinkAgentMetadataV2) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *DelegationLinkAgentMetadataV2) SetName(v string) {
	o.Name = &v
}

func (o DelegationLinkAgentMetadataV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o DelegationLinkAgentMetadataV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	return toSerialize, nil
}

type NullableDelegationLinkAgentMetadataV2 struct {
	value *DelegationLinkAgentMetadataV2
	isSet bool
}

func (v NullableDelegationLinkAgentMetadataV2) Get() *DelegationLinkAgentMetadataV2 {
	return v.value
}

func (v *NullableDelegationLinkAgentMetadataV2) Set(val *DelegationLinkAgentMetadataV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkAgentMetadataV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkAgentMetadataV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkAgentMetadataV2(val *DelegationLinkAgentMetadataV2) *NullableDelegationLinkAgentMetadataV2 {
	return &NullableDelegationLinkAgentMetadataV2{value: val, isSet: true}
}

func (v NullableDelegationLinkAgentMetadataV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkAgentMetadataV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
