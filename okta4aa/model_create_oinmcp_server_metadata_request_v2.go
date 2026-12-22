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

// checks if the CreateOINMCPServerMetadataRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateOINMCPServerMetadataRequestV2{}

// CreateOINMCPServerMetadataRequestV2 Metadata for the MCP server. Each property defaults to the OIN catalog entry's suggested value.
type CreateOINMCPServerMetadataRequestV2 struct {
	// Description of the MCP server
	Description *string `json:"description,omitempty"`
	// Human-readable display name for the MCP server
	DisplayName *string `json:"displayName,omitempty"`
}

// NewCreateOINMCPServerMetadataRequestV2 instantiates a new CreateOINMCPServerMetadataRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateOINMCPServerMetadataRequestV2() *CreateOINMCPServerMetadataRequestV2 {
	this := CreateOINMCPServerMetadataRequestV2{}
	return &this
}

// NewCreateOINMCPServerMetadataRequestV2WithDefaults instantiates a new CreateOINMCPServerMetadataRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateOINMCPServerMetadataRequestV2WithDefaults() *CreateOINMCPServerMetadataRequestV2 {
	this := CreateOINMCPServerMetadataRequestV2{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CreateOINMCPServerMetadataRequestV2) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateOINMCPServerMetadataRequestV2) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CreateOINMCPServerMetadataRequestV2) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CreateOINMCPServerMetadataRequestV2) SetDescription(v string) {
	o.Description = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *CreateOINMCPServerMetadataRequestV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateOINMCPServerMetadataRequestV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *CreateOINMCPServerMetadataRequestV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *CreateOINMCPServerMetadataRequestV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

func (o CreateOINMCPServerMetadataRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateOINMCPServerMetadataRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}
	return toSerialize, nil
}

type NullableCreateOINMCPServerMetadataRequestV2 struct {
	value *CreateOINMCPServerMetadataRequestV2
	isSet bool
}

func (v NullableCreateOINMCPServerMetadataRequestV2) Get() *CreateOINMCPServerMetadataRequestV2 {
	return v.value
}

func (v *NullableCreateOINMCPServerMetadataRequestV2) Set(val *CreateOINMCPServerMetadataRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateOINMCPServerMetadataRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateOINMCPServerMetadataRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateOINMCPServerMetadataRequestV2(val *CreateOINMCPServerMetadataRequestV2) *NullableCreateOINMCPServerMetadataRequestV2 {
	return &NullableCreateOINMCPServerMetadataRequestV2{value: val, isSet: true}
}

func (v NullableCreateOINMCPServerMetadataRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateOINMCPServerMetadataRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
