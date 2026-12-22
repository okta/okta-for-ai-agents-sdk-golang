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

// checks if the CreateApiServerRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateApiServerRequestV2{}

// CreateApiServerRequestV2 struct for CreateApiServerRequestV2
type CreateApiServerRequestV2 struct {
	Metadata *CreateApiServerMetadataRequestV2 `json:"metadata,omitempty"`
	// Specify how the API server's authorization server metadata is sourced. This parameter can't be modified after registration.
	RegistrationType *string `json:"registrationType,omitempty"`
	// The URL of the API server
	ResourceUrl          string `json:"resourceUrl"`
	AdditionalProperties map[string]interface{}
}

type _CreateApiServerRequestV2 CreateApiServerRequestV2

// NewCreateApiServerRequestV2 instantiates a new CreateApiServerRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateApiServerRequestV2(resourceUrl string) *CreateApiServerRequestV2 {
	this := CreateApiServerRequestV2{}
	this.ResourceUrl = resourceUrl
	var registrationType string = "MANUAL"
	this.RegistrationType = &registrationType
	return &this
}

// NewCreateApiServerRequestV2WithDefaults instantiates a new CreateApiServerRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateApiServerRequestV2WithDefaults() *CreateApiServerRequestV2 {
	this := CreateApiServerRequestV2{}
	var registrationType string = "MANUAL"
	this.RegistrationType = &registrationType
	return &this
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *CreateApiServerRequestV2) GetMetadata() CreateApiServerMetadataRequestV2 {
	if o == nil || IsNil(o.Metadata) {
		var ret CreateApiServerMetadataRequestV2
		return ret
	}
	return *o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateApiServerRequestV2) GetMetadataOk() (*CreateApiServerMetadataRequestV2, bool) {
	if o == nil || IsNil(o.Metadata) {
		return nil, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *CreateApiServerRequestV2) HasMetadata() bool {
	if o != nil && !IsNil(o.Metadata) {
		return true
	}

	return false
}

// SetMetadata gets a reference to the given CreateApiServerMetadataRequestV2 and assigns it to the Metadata field.
func (o *CreateApiServerRequestV2) SetMetadata(v CreateApiServerMetadataRequestV2) {
	o.Metadata = &v
}

// GetRegistrationType returns the RegistrationType field value if set, zero value otherwise.
func (o *CreateApiServerRequestV2) GetRegistrationType() string {
	if o == nil || IsNil(o.RegistrationType) {
		var ret string
		return ret
	}
	return *o.RegistrationType
}

// GetRegistrationTypeOk returns a tuple with the RegistrationType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateApiServerRequestV2) GetRegistrationTypeOk() (*string, bool) {
	if o == nil || IsNil(o.RegistrationType) {
		return nil, false
	}
	return o.RegistrationType, true
}

// HasRegistrationType returns a boolean if a field has been set.
func (o *CreateApiServerRequestV2) HasRegistrationType() bool {
	if o != nil && !IsNil(o.RegistrationType) {
		return true
	}

	return false
}

// SetRegistrationType gets a reference to the given string and assigns it to the RegistrationType field.
func (o *CreateApiServerRequestV2) SetRegistrationType(v string) {
	o.RegistrationType = &v
}

// GetResourceUrl returns the ResourceUrl field value
func (o *CreateApiServerRequestV2) GetResourceUrl() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceUrl
}

// GetResourceUrlOk returns a tuple with the ResourceUrl field value
// and a boolean to check if the value has been set.
func (o *CreateApiServerRequestV2) GetResourceUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceUrl, true
}

// SetResourceUrl sets field value
func (o *CreateApiServerRequestV2) SetResourceUrl(v string) {
	o.ResourceUrl = v
}

func (o CreateApiServerRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateApiServerRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Metadata) {
		toSerialize["metadata"] = o.Metadata
	}
	if !IsNil(o.RegistrationType) {
		toSerialize["registrationType"] = o.RegistrationType
	}
	toSerialize["resourceUrl"] = o.ResourceUrl

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CreateApiServerRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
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

	varCreateApiServerRequestV2 := _CreateApiServerRequestV2{}

	err = json.Unmarshal(data, &varCreateApiServerRequestV2)

	if err != nil {
		return err
	}

	*o = CreateApiServerRequestV2(varCreateApiServerRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "metadata")
		delete(additionalProperties, "registrationType")
		delete(additionalProperties, "resourceUrl")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCreateApiServerRequestV2 struct {
	value *CreateApiServerRequestV2
	isSet bool
}

func (v NullableCreateApiServerRequestV2) Get() *CreateApiServerRequestV2 {
	return v.value
}

func (v *NullableCreateApiServerRequestV2) Set(val *CreateApiServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateApiServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateApiServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateApiServerRequestV2(val *CreateApiServerRequestV2) *NullableCreateApiServerRequestV2 {
	return &NullableCreateApiServerRequestV2{value: val, isSet: true}
}

func (v NullableCreateApiServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateApiServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
