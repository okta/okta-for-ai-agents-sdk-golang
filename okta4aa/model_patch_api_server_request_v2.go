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

// checks if the PatchApiServerRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PatchApiServerRequestV2{}

// PatchApiServerRequestV2 JSON Merge Patch for an API server. Send only the fields to update. Use null to remove a value.
type PatchApiServerRequestV2 struct {
	Metadata             *PatchApiServerMetadataRequestV2 `json:"metadata,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _PatchApiServerRequestV2 PatchApiServerRequestV2

// NewPatchApiServerRequestV2 instantiates a new PatchApiServerRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPatchApiServerRequestV2() *PatchApiServerRequestV2 {
	this := PatchApiServerRequestV2{}
	return &this
}

// NewPatchApiServerRequestV2WithDefaults instantiates a new PatchApiServerRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPatchApiServerRequestV2WithDefaults() *PatchApiServerRequestV2 {
	this := PatchApiServerRequestV2{}
	return &this
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *PatchApiServerRequestV2) GetMetadata() PatchApiServerMetadataRequestV2 {
	if o == nil || IsNil(o.Metadata) {
		var ret PatchApiServerMetadataRequestV2
		return ret
	}
	return *o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchApiServerRequestV2) GetMetadataOk() (*PatchApiServerMetadataRequestV2, bool) {
	if o == nil || IsNil(o.Metadata) {
		return nil, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *PatchApiServerRequestV2) HasMetadata() bool {
	if o != nil && !IsNil(o.Metadata) {
		return true
	}

	return false
}

// SetMetadata gets a reference to the given PatchApiServerMetadataRequestV2 and assigns it to the Metadata field.
func (o *PatchApiServerRequestV2) SetMetadata(v PatchApiServerMetadataRequestV2) {
	o.Metadata = &v
}

func (o PatchApiServerRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PatchApiServerRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Metadata) {
		toSerialize["metadata"] = o.Metadata
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *PatchApiServerRequestV2) UnmarshalJSON(data []byte) (err error) {
	varPatchApiServerRequestV2 := _PatchApiServerRequestV2{}

	err = json.Unmarshal(data, &varPatchApiServerRequestV2)

	if err != nil {
		return err
	}

	*o = PatchApiServerRequestV2(varPatchApiServerRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "metadata")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullablePatchApiServerRequestV2 struct {
	value *PatchApiServerRequestV2
	isSet bool
}

func (v NullablePatchApiServerRequestV2) Get() *PatchApiServerRequestV2 {
	return v.value
}

func (v *NullablePatchApiServerRequestV2) Set(val *PatchApiServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchApiServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchApiServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchApiServerRequestV2(val *PatchApiServerRequestV2) *NullablePatchApiServerRequestV2 {
	return &NullablePatchApiServerRequestV2{value: val, isSet: true}
}

func (v NullablePatchApiServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchApiServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
