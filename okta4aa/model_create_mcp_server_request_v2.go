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

// checks if the CreateMCPServerRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateMCPServerRequestV2{}

// CreateMCPServerRequestV2 Registers an MCP server from a resource URL that you supply
type CreateMCPServerRequestV2 struct {
	Metadata CreateMCPServerMetadataRequestV2 `json:"metadata"`
	// How the MCP server's metadata is sourced. `DISCOVERABLE` (default) auto-detects metadata from the server's `.well-known` endpoints. `MANUAL` requires the metadata to be supplied directly in this request and skips discovery. Immutable after creation.
	RegistrationType *string `json:"registrationType,omitempty"`
	// The URL of the MCP server resource
	ResourceUrl          string `json:"resourceUrl"`
	AdditionalProperties map[string]interface{}
}

type _CreateMCPServerRequestV2 CreateMCPServerRequestV2

// NewCreateMCPServerRequestV2 instantiates a new CreateMCPServerRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateMCPServerRequestV2(metadata CreateMCPServerMetadataRequestV2, resourceUrl string) *CreateMCPServerRequestV2 {
	this := CreateMCPServerRequestV2{}
	this.Metadata = metadata
	this.ResourceUrl = resourceUrl
	var registrationType string = "DISCOVERABLE"
	this.RegistrationType = &registrationType
	return &this
}

// NewCreateMCPServerRequestV2WithDefaults instantiates a new CreateMCPServerRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateMCPServerRequestV2WithDefaults() *CreateMCPServerRequestV2 {
	this := CreateMCPServerRequestV2{}
	var registrationType string = "DISCOVERABLE"
	this.RegistrationType = &registrationType
	return &this
}

// GetMetadata returns the Metadata field value
func (o *CreateMCPServerRequestV2) GetMetadata() CreateMCPServerMetadataRequestV2 {
	if o == nil {
		var ret CreateMCPServerMetadataRequestV2
		return ret
	}

	return o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value
// and a boolean to check if the value has been set.
func (o *CreateMCPServerRequestV2) GetMetadataOk() (*CreateMCPServerMetadataRequestV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Metadata, true
}

// SetMetadata sets field value
func (o *CreateMCPServerRequestV2) SetMetadata(v CreateMCPServerMetadataRequestV2) {
	o.Metadata = v
}

// GetRegistrationType returns the RegistrationType field value if set, zero value otherwise.
func (o *CreateMCPServerRequestV2) GetRegistrationType() string {
	if o == nil || IsNil(o.RegistrationType) {
		var ret string
		return ret
	}
	return *o.RegistrationType
}

// GetRegistrationTypeOk returns a tuple with the RegistrationType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateMCPServerRequestV2) GetRegistrationTypeOk() (*string, bool) {
	if o == nil || IsNil(o.RegistrationType) {
		return nil, false
	}
	return o.RegistrationType, true
}

// HasRegistrationType returns a boolean if a field has been set.
func (o *CreateMCPServerRequestV2) HasRegistrationType() bool {
	if o != nil && !IsNil(o.RegistrationType) {
		return true
	}

	return false
}

// SetRegistrationType gets a reference to the given string and assigns it to the RegistrationType field.
func (o *CreateMCPServerRequestV2) SetRegistrationType(v string) {
	o.RegistrationType = &v
}

// GetResourceUrl returns the ResourceUrl field value
func (o *CreateMCPServerRequestV2) GetResourceUrl() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceUrl
}

// GetResourceUrlOk returns a tuple with the ResourceUrl field value
// and a boolean to check if the value has been set.
func (o *CreateMCPServerRequestV2) GetResourceUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceUrl, true
}

// SetResourceUrl sets field value
func (o *CreateMCPServerRequestV2) SetResourceUrl(v string) {
	o.ResourceUrl = v
}

func (o CreateMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateMCPServerRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["metadata"] = o.Metadata
	if !IsNil(o.RegistrationType) {
		toSerialize["registrationType"] = o.RegistrationType
	}
	toSerialize["resourceUrl"] = o.ResourceUrl

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CreateMCPServerRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"metadata",
		"resourceUrl",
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

	varCreateMCPServerRequestV2 := _CreateMCPServerRequestV2{}

	err = json.Unmarshal(data, &varCreateMCPServerRequestV2)

	if err != nil {
		return err
	}

	*o = CreateMCPServerRequestV2(varCreateMCPServerRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "metadata")
		delete(additionalProperties, "registrationType")
		delete(additionalProperties, "resourceUrl")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCreateMCPServerRequestV2 struct {
	value *CreateMCPServerRequestV2
	isSet bool
}

func (v NullableCreateMCPServerRequestV2) Get() *CreateMCPServerRequestV2 {
	return v.value
}

func (v *NullableCreateMCPServerRequestV2) Set(val *CreateMCPServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateMCPServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateMCPServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateMCPServerRequestV2(val *CreateMCPServerRequestV2) *NullableCreateMCPServerRequestV2 {
	return &NullableCreateMCPServerRequestV2{value: val, isSet: true}
}

func (v NullableCreateMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateMCPServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
