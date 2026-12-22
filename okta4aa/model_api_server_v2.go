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
	"time"
)

// checks if the ApiServerV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ApiServerV2{}

// ApiServerV2 Third-party API server
type ApiServerV2 struct {
	// Timestamp when the API server was created
	Created time.Time `json:"created"`
	// Unique identifier for the API server
	Id string `json:"id"`
	// Timestamp when the API server was last updated
	LastUpdated time.Time           `json:"lastUpdated"`
	Metadata    ApiServerMetadataV2 `json:"metadata"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the API server
	Orn string `json:"orn"`
	// The URL of the API server. You can't change it after registration.
	ResourceUrl          string                   `json:"resourceUrl"`
	Status               ApiServerStatusV2        `json:"status"`
	Embedded             ResourceServerEmbeddedV2 `json:"_embedded"`
	AdditionalProperties map[string]interface{}
}

type _ApiServerV2 ApiServerV2

// NewApiServerV2 instantiates a new ApiServerV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApiServerV2(created time.Time, id string, lastUpdated time.Time, metadata ApiServerMetadataV2, orn string, resourceUrl string, status ApiServerStatusV2, embedded ResourceServerEmbeddedV2) *ApiServerV2 {
	this := ApiServerV2{}
	this.Created = created
	this.Id = id
	this.LastUpdated = lastUpdated
	this.Metadata = metadata
	this.Orn = orn
	this.ResourceUrl = resourceUrl
	this.Status = status
	this.Embedded = embedded
	return &this
}

// NewApiServerV2WithDefaults instantiates a new ApiServerV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApiServerV2WithDefaults() *ApiServerV2 {
	this := ApiServerV2{}
	return &this
}

// GetCreated returns the Created field value
func (o *ApiServerV2) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *ApiServerV2) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *ApiServerV2) SetCreated(v time.Time) {
	o.Created = v
}

// GetId returns the Id field value
func (o *ApiServerV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ApiServerV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *ApiServerV2) SetId(v string) {
	o.Id = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *ApiServerV2) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *ApiServerV2) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *ApiServerV2) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetMetadata returns the Metadata field value
func (o *ApiServerV2) GetMetadata() ApiServerMetadataV2 {
	if o == nil {
		var ret ApiServerMetadataV2
		return ret
	}

	return o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value
// and a boolean to check if the value has been set.
func (o *ApiServerV2) GetMetadataOk() (*ApiServerMetadataV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Metadata, true
}

// SetMetadata sets field value
func (o *ApiServerV2) SetMetadata(v ApiServerMetadataV2) {
	o.Metadata = v
}

// GetOrn returns the Orn field value
func (o *ApiServerV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ApiServerV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ApiServerV2) SetOrn(v string) {
	o.Orn = v
}

// GetResourceUrl returns the ResourceUrl field value
func (o *ApiServerV2) GetResourceUrl() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceUrl
}

// GetResourceUrlOk returns a tuple with the ResourceUrl field value
// and a boolean to check if the value has been set.
func (o *ApiServerV2) GetResourceUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceUrl, true
}

// SetResourceUrl sets field value
func (o *ApiServerV2) SetResourceUrl(v string) {
	o.ResourceUrl = v
}

// GetStatus returns the Status field value
func (o *ApiServerV2) GetStatus() ApiServerStatusV2 {
	if o == nil {
		var ret ApiServerStatusV2
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *ApiServerV2) GetStatusOk() (*ApiServerStatusV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *ApiServerV2) SetStatus(v ApiServerStatusV2) {
	o.Status = v
}

// GetEmbedded returns the Embedded field value
func (o *ApiServerV2) GetEmbedded() ResourceServerEmbeddedV2 {
	if o == nil {
		var ret ResourceServerEmbeddedV2
		return ret
	}

	return o.Embedded
}

// GetEmbeddedOk returns a tuple with the Embedded field value
// and a boolean to check if the value has been set.
func (o *ApiServerV2) GetEmbeddedOk() (*ResourceServerEmbeddedV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Embedded, true
}

// SetEmbedded sets field value
func (o *ApiServerV2) SetEmbedded(v ResourceServerEmbeddedV2) {
	o.Embedded = v
}

func (o ApiServerV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ApiServerV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	toSerialize["metadata"] = o.Metadata
	if !IsZero(o.Orn) {
		toSerialize["orn"] = o.Orn
	}
	if !IsZero(o.ResourceUrl) {
		toSerialize["resourceUrl"] = o.ResourceUrl
	}
	if !IsZero(o.Status) {
		toSerialize["status"] = o.Status
	}
	toSerialize["_embedded"] = o.Embedded

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ApiServerV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"created",
		"id",
		"lastUpdated",
		"metadata",
		"orn",
		"resourceUrl",
		"status",
		"_embedded",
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

	varApiServerV2 := _ApiServerV2{}

	err = json.Unmarshal(data, &varApiServerV2)

	if err != nil {
		return err
	}

	*o = ApiServerV2(varApiServerV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "created")
		delete(additionalProperties, "id")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "metadata")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "resourceUrl")
		delete(additionalProperties, "status")
		delete(additionalProperties, "_embedded")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableApiServerV2 struct {
	value *ApiServerV2
	isSet bool
}

func (v NullableApiServerV2) Get() *ApiServerV2 {
	return v.value
}

func (v *NullableApiServerV2) Set(val *ApiServerV2) {
	v.value = val
	v.isSet = true
}

func (v NullableApiServerV2) IsSet() bool {
	return v.isSet
}

func (v *NullableApiServerV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableApiServerV2(val *ApiServerV2) *NullableApiServerV2 {
	return &NullableApiServerV2{value: val, isSet: true}
}

func (v NullableApiServerV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableApiServerV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
