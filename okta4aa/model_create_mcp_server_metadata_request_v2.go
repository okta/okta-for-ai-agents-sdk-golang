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

// checks if the CreateMCPServerMetadataRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateMCPServerMetadataRequestV2{}

// CreateMCPServerMetadataRequestV2 Metadata for the MCP server
type CreateMCPServerMetadataRequestV2 struct {
	// Description of the MCP server
	Description *string `json:"description,omitempty"`
	// Human-readable display name for the MCP server
	DisplayName string `json:"displayName"`
	// OAuth scopes supported by the MCP server. Only accepted for `MANUAL` registrations.
	ScopesSupported      []string `json:"scopesSupported,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _CreateMCPServerMetadataRequestV2 CreateMCPServerMetadataRequestV2

// NewCreateMCPServerMetadataRequestV2 instantiates a new CreateMCPServerMetadataRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateMCPServerMetadataRequestV2(displayName string) *CreateMCPServerMetadataRequestV2 {
	this := CreateMCPServerMetadataRequestV2{}
	this.DisplayName = displayName
	return &this
}

// NewCreateMCPServerMetadataRequestV2WithDefaults instantiates a new CreateMCPServerMetadataRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateMCPServerMetadataRequestV2WithDefaults() *CreateMCPServerMetadataRequestV2 {
	this := CreateMCPServerMetadataRequestV2{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CreateMCPServerMetadataRequestV2) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateMCPServerMetadataRequestV2) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CreateMCPServerMetadataRequestV2) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CreateMCPServerMetadataRequestV2) SetDescription(v string) {
	o.Description = &v
}

// GetDisplayName returns the DisplayName field value
func (o *CreateMCPServerMetadataRequestV2) GetDisplayName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value
// and a boolean to check if the value has been set.
func (o *CreateMCPServerMetadataRequestV2) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DisplayName, true
}

// SetDisplayName sets field value
func (o *CreateMCPServerMetadataRequestV2) SetDisplayName(v string) {
	o.DisplayName = v
}

// GetScopesSupported returns the ScopesSupported field value if set, zero value otherwise.
func (o *CreateMCPServerMetadataRequestV2) GetScopesSupported() []string {
	if o == nil || IsNil(o.ScopesSupported) {
		var ret []string
		return ret
	}
	return o.ScopesSupported
}

// GetScopesSupportedOk returns a tuple with the ScopesSupported field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateMCPServerMetadataRequestV2) GetScopesSupportedOk() ([]string, bool) {
	if o == nil || IsNil(o.ScopesSupported) {
		return nil, false
	}
	return o.ScopesSupported, true
}

// HasScopesSupported returns a boolean if a field has been set.
func (o *CreateMCPServerMetadataRequestV2) HasScopesSupported() bool {
	if o != nil && !IsNil(o.ScopesSupported) {
		return true
	}

	return false
}

// SetScopesSupported gets a reference to the given []string and assigns it to the ScopesSupported field.
func (o *CreateMCPServerMetadataRequestV2) SetScopesSupported(v []string) {
	o.ScopesSupported = v
}

func (o CreateMCPServerMetadataRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateMCPServerMetadataRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	toSerialize["displayName"] = o.DisplayName
	if !IsNil(o.ScopesSupported) {
		toSerialize["scopesSupported"] = o.ScopesSupported
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CreateMCPServerMetadataRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"displayName",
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

	varCreateMCPServerMetadataRequestV2 := _CreateMCPServerMetadataRequestV2{}

	err = json.Unmarshal(data, &varCreateMCPServerMetadataRequestV2)

	if err != nil {
		return err
	}

	*o = CreateMCPServerMetadataRequestV2(varCreateMCPServerMetadataRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "description")
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "scopesSupported")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCreateMCPServerMetadataRequestV2 struct {
	value *CreateMCPServerMetadataRequestV2
	isSet bool
}

func (v NullableCreateMCPServerMetadataRequestV2) Get() *CreateMCPServerMetadataRequestV2 {
	return v.value
}

func (v *NullableCreateMCPServerMetadataRequestV2) Set(val *CreateMCPServerMetadataRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateMCPServerMetadataRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateMCPServerMetadataRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateMCPServerMetadataRequestV2(val *CreateMCPServerMetadataRequestV2) *NullableCreateMCPServerMetadataRequestV2 {
	return &NullableCreateMCPServerMetadataRequestV2{value: val, isSet: true}
}

func (v NullableCreateMCPServerMetadataRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateMCPServerMetadataRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
