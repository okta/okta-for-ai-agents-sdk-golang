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

// checks if the PatchMCPServerMetadataRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PatchMCPServerMetadataRequestV2{}

// PatchMCPServerMetadataRequestV2 Metadata fields to update
type PatchMCPServerMetadataRequestV2 struct {
	// Description of the MCP server
	Description NullableString `json:"description,omitempty"`
	// Human-readable display name for the MCP server
	DisplayName NullableString `json:"displayName,omitempty"`
	// OAuth scopes supported by the MCP server. Only accepted for `MANUAL` registrations.
	ScopesSupported      []string `json:"scopesSupported,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _PatchMCPServerMetadataRequestV2 PatchMCPServerMetadataRequestV2

// NewPatchMCPServerMetadataRequestV2 instantiates a new PatchMCPServerMetadataRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPatchMCPServerMetadataRequestV2() *PatchMCPServerMetadataRequestV2 {
	this := PatchMCPServerMetadataRequestV2{}
	return &this
}

// NewPatchMCPServerMetadataRequestV2WithDefaults instantiates a new PatchMCPServerMetadataRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPatchMCPServerMetadataRequestV2WithDefaults() *PatchMCPServerMetadataRequestV2 {
	this := PatchMCPServerMetadataRequestV2{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *PatchMCPServerMetadataRequestV2) GetDescription() string {
	if o == nil || IsNil(o.Description.Get()) {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *PatchMCPServerMetadataRequestV2) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *PatchMCPServerMetadataRequestV2) HasDescription() bool {
	if o != nil && o.Description.IsSet() {
		return true
	}

	return false
}

// SetDescription gets a reference to the given NullableString and assigns it to the Description field.
func (o *PatchMCPServerMetadataRequestV2) SetDescription(v string) {
	o.Description.Set(&v)
}

// SetDescriptionNil sets the value for Description to be an explicit nil
func (o *PatchMCPServerMetadataRequestV2) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil
func (o *PatchMCPServerMetadataRequestV2) UnsetDescription() {
	o.Description.Unset()
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *PatchMCPServerMetadataRequestV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName.Get()) {
		var ret string
		return ret
	}
	return *o.DisplayName.Get()
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *PatchMCPServerMetadataRequestV2) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.DisplayName.Get(), o.DisplayName.IsSet()
}

// HasDisplayName returns a boolean if a field has been set.
func (o *PatchMCPServerMetadataRequestV2) HasDisplayName() bool {
	if o != nil && o.DisplayName.IsSet() {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given NullableString and assigns it to the DisplayName field.
func (o *PatchMCPServerMetadataRequestV2) SetDisplayName(v string) {
	o.DisplayName.Set(&v)
}

// SetDisplayNameNil sets the value for DisplayName to be an explicit nil
func (o *PatchMCPServerMetadataRequestV2) SetDisplayNameNil() {
	o.DisplayName.Set(nil)
}

// UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
func (o *PatchMCPServerMetadataRequestV2) UnsetDisplayName() {
	o.DisplayName.Unset()
}

// GetScopesSupported returns the ScopesSupported field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *PatchMCPServerMetadataRequestV2) GetScopesSupported() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.ScopesSupported
}

// GetScopesSupportedOk returns a tuple with the ScopesSupported field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *PatchMCPServerMetadataRequestV2) GetScopesSupportedOk() ([]string, bool) {
	if o == nil || IsNil(o.ScopesSupported) {
		return nil, false
	}
	return o.ScopesSupported, true
}

// HasScopesSupported returns a boolean if a field has been set.
func (o *PatchMCPServerMetadataRequestV2) HasScopesSupported() bool {
	if o != nil && !IsNil(o.ScopesSupported) {
		return true
	}

	return false
}

// SetScopesSupported gets a reference to the given []string and assigns it to the ScopesSupported field.
func (o *PatchMCPServerMetadataRequestV2) SetScopesSupported(v []string) {
	o.ScopesSupported = v
}

func (o PatchMCPServerMetadataRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PatchMCPServerMetadataRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}
	if o.DisplayName.IsSet() {
		toSerialize["displayName"] = o.DisplayName.Get()
	}
	if o.ScopesSupported != nil {
		toSerialize["scopesSupported"] = o.ScopesSupported
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *PatchMCPServerMetadataRequestV2) UnmarshalJSON(data []byte) (err error) {
	varPatchMCPServerMetadataRequestV2 := _PatchMCPServerMetadataRequestV2{}

	err = json.Unmarshal(data, &varPatchMCPServerMetadataRequestV2)

	if err != nil {
		return err
	}

	*o = PatchMCPServerMetadataRequestV2(varPatchMCPServerMetadataRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "description")
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "scopesSupported")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullablePatchMCPServerMetadataRequestV2 struct {
	value *PatchMCPServerMetadataRequestV2
	isSet bool
}

func (v NullablePatchMCPServerMetadataRequestV2) Get() *PatchMCPServerMetadataRequestV2 {
	return v.value
}

func (v *NullablePatchMCPServerMetadataRequestV2) Set(val *PatchMCPServerMetadataRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchMCPServerMetadataRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchMCPServerMetadataRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchMCPServerMetadataRequestV2(val *PatchMCPServerMetadataRequestV2) *NullablePatchMCPServerMetadataRequestV2 {
	return &NullablePatchMCPServerMetadataRequestV2{value: val, isSet: true}
}

func (v NullablePatchMCPServerMetadataRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchMCPServerMetadataRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
