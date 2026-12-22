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

// checks if the PatchMCPServerRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PatchMCPServerRequestV2{}

// PatchMCPServerRequestV2 JSON Merge Patch for an MCP server. Send only the fields to update. Use null to remove a value.
type PatchMCPServerRequestV2 struct {
	Metadata *PatchMCPServerMetadataRequestV2 `json:"metadata,omitempty"`
	// The URL of the MCP server resource. This property can't be updated for MCP servers that are registered from an Okta Integration Network (OIN) catalog entry.  > **Note:** If you update this property, Okta detects the metadata again asynchronously and overwrites the auto-detected `metadata` properties.
	ResourceUrl          *string `json:"resourceUrl,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _PatchMCPServerRequestV2 PatchMCPServerRequestV2

// NewPatchMCPServerRequestV2 instantiates a new PatchMCPServerRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPatchMCPServerRequestV2() *PatchMCPServerRequestV2 {
	this := PatchMCPServerRequestV2{}
	return &this
}

// NewPatchMCPServerRequestV2WithDefaults instantiates a new PatchMCPServerRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPatchMCPServerRequestV2WithDefaults() *PatchMCPServerRequestV2 {
	this := PatchMCPServerRequestV2{}
	return &this
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *PatchMCPServerRequestV2) GetMetadata() PatchMCPServerMetadataRequestV2 {
	if o == nil || IsNil(o.Metadata) {
		var ret PatchMCPServerMetadataRequestV2
		return ret
	}
	return *o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchMCPServerRequestV2) GetMetadataOk() (*PatchMCPServerMetadataRequestV2, bool) {
	if o == nil || IsNil(o.Metadata) {
		return nil, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *PatchMCPServerRequestV2) HasMetadata() bool {
	if o != nil && !IsNil(o.Metadata) {
		return true
	}

	return false
}

// SetMetadata gets a reference to the given PatchMCPServerMetadataRequestV2 and assigns it to the Metadata field.
func (o *PatchMCPServerRequestV2) SetMetadata(v PatchMCPServerMetadataRequestV2) {
	o.Metadata = &v
}

// GetResourceUrl returns the ResourceUrl field value if set, zero value otherwise.
func (o *PatchMCPServerRequestV2) GetResourceUrl() string {
	if o == nil || IsNil(o.ResourceUrl) {
		var ret string
		return ret
	}
	return *o.ResourceUrl
}

// GetResourceUrlOk returns a tuple with the ResourceUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchMCPServerRequestV2) GetResourceUrlOk() (*string, bool) {
	if o == nil || IsNil(o.ResourceUrl) {
		return nil, false
	}
	return o.ResourceUrl, true
}

// HasResourceUrl returns a boolean if a field has been set.
func (o *PatchMCPServerRequestV2) HasResourceUrl() bool {
	if o != nil && !IsNil(o.ResourceUrl) {
		return true
	}

	return false
}

// SetResourceUrl gets a reference to the given string and assigns it to the ResourceUrl field.
func (o *PatchMCPServerRequestV2) SetResourceUrl(v string) {
	o.ResourceUrl = &v
}

func (o PatchMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PatchMCPServerRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Metadata) {
		toSerialize["metadata"] = o.Metadata
	}
	if !IsNil(o.ResourceUrl) {
		toSerialize["resourceUrl"] = o.ResourceUrl
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *PatchMCPServerRequestV2) UnmarshalJSON(data []byte) (err error) {
	varPatchMCPServerRequestV2 := _PatchMCPServerRequestV2{}

	err = json.Unmarshal(data, &varPatchMCPServerRequestV2)

	if err != nil {
		return err
	}

	*o = PatchMCPServerRequestV2(varPatchMCPServerRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "metadata")
		delete(additionalProperties, "resourceUrl")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullablePatchMCPServerRequestV2 struct {
	value *PatchMCPServerRequestV2
	isSet bool
}

func (v NullablePatchMCPServerRequestV2) Get() *PatchMCPServerRequestV2 {
	return v.value
}

func (v *NullablePatchMCPServerRequestV2) Set(val *PatchMCPServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchMCPServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchMCPServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchMCPServerRequestV2(val *PatchMCPServerRequestV2) *NullablePatchMCPServerRequestV2 {
	return &NullablePatchMCPServerRequestV2{value: val, isSet: true}
}

func (v NullablePatchMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchMCPServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
