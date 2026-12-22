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

// checks if the ResourceServerResource type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceServerResource{}

// ResourceServerResource The resource server resource that's associated with the operation. These properties are available after the operation completes successfully.
type ResourceServerResource struct {
	// The ID of the resource server resource
	Id string `json:"id"`
	// The status of the resource server resource
	Status string `json:"status"`
	// The type of resource
	Type                 string    `json:"type"`
	Links                LinksSelf `json:"_links"`
	AdditionalProperties map[string]interface{}
}

type _ResourceServerResource ResourceServerResource

// NewResourceServerResource instantiates a new ResourceServerResource object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceServerResource(id string, status string, type_ string, links LinksSelf) *ResourceServerResource {
	this := ResourceServerResource{}
	this.Id = id
	this.Status = status
	this.Type = type_
	this.Links = links
	return &this
}

// NewResourceServerResourceWithDefaults instantiates a new ResourceServerResource object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceServerResourceWithDefaults() *ResourceServerResource {
	this := ResourceServerResource{}
	return &this
}

// GetId returns the Id field value
func (o *ResourceServerResource) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ResourceServerResource) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *ResourceServerResource) SetId(v string) {
	o.Id = v
}

// GetStatus returns the Status field value
func (o *ResourceServerResource) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *ResourceServerResource) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *ResourceServerResource) SetStatus(v string) {
	o.Status = v
}

// GetType returns the Type field value
func (o *ResourceServerResource) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ResourceServerResource) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *ResourceServerResource) SetType(v string) {
	o.Type = v
}

// GetLinks returns the Links field value
func (o *ResourceServerResource) GetLinks() LinksSelf {
	if o == nil {
		var ret LinksSelf
		return ret
	}

	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *ResourceServerResource) GetLinksOk() (*LinksSelf, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value
func (o *ResourceServerResource) SetLinks(v LinksSelf) {
	o.Links = v
}

func (o ResourceServerResource) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceServerResource) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.Id
	toSerialize["status"] = o.Status
	toSerialize["type"] = o.Type
	toSerialize["_links"] = o.Links

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceServerResource) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"id",
		"status",
		"type",
		"_links",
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

	varResourceServerResource := _ResourceServerResource{}

	err = json.Unmarshal(data, &varResourceServerResource)

	if err != nil {
		return err
	}

	*o = ResourceServerResource(varResourceServerResource)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "id")
		delete(additionalProperties, "status")
		delete(additionalProperties, "type")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceServerResource struct {
	value *ResourceServerResource
	isSet bool
}

func (v NullableResourceServerResource) Get() *ResourceServerResource {
	return v.value
}

func (v *NullableResourceServerResource) Set(val *ResourceServerResource) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceServerResource) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceServerResource) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceServerResource(val *ResourceServerResource) *NullableResourceServerResource {
	return &NullableResourceServerResource{value: val, isSet: true}
}

func (v NullableResourceServerResource) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceServerResource) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
