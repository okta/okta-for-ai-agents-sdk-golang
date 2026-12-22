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

// checks if the ListAgentGatewayTools200ResponseLinks type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ListAgentGatewayTools200ResponseLinks{}

// ListAgentGatewayTools200ResponseLinks struct for ListAgentGatewayTools200ResponseLinks
type ListAgentGatewayTools200ResponseLinks struct {
	// Specifies link relations (see [Web Linking](https://www.rfc-editor.org/rfc/rfc8288)) available for the current status of an application using the [JSON Hypertext Application Language](https://datatracker.ietf.org/doc/html/draft-kelly-json-hal-06) specification.
	Next *string `json:"next,omitempty"`
	// Specifies link relations (see [Web Linking](https://www.rfc-editor.org/rfc/rfc8288)) available using the [JSON Hypertext Application Language](https://datatracker.ietf.org/doc/html/draft-kelly-json-hal-06) specification. This object is used for dynamic discovery of related resources and lifecycle operations.
	Self string `json:"self"`
	// Link to the parent agent gateway resource.
	Parent               *string `json:"parent,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ListAgentGatewayTools200ResponseLinks ListAgentGatewayTools200ResponseLinks

// NewListAgentGatewayTools200ResponseLinks instantiates a new ListAgentGatewayTools200ResponseLinks object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewListAgentGatewayTools200ResponseLinks(self string) *ListAgentGatewayTools200ResponseLinks {
	this := ListAgentGatewayTools200ResponseLinks{}
	this.Self = self
	return &this
}

// NewListAgentGatewayTools200ResponseLinksWithDefaults instantiates a new ListAgentGatewayTools200ResponseLinks object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewListAgentGatewayTools200ResponseLinksWithDefaults() *ListAgentGatewayTools200ResponseLinks {
	this := ListAgentGatewayTools200ResponseLinks{}
	return &this
}

// GetNext returns the Next field value if set, zero value otherwise.
func (o *ListAgentGatewayTools200ResponseLinks) GetNext() string {
	if o == nil || IsNil(o.Next) {
		var ret string
		return ret
	}
	return *o.Next
}

// GetNextOk returns a tuple with the Next field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ListAgentGatewayTools200ResponseLinks) GetNextOk() (*string, bool) {
	if o == nil || IsNil(o.Next) {
		return nil, false
	}
	return o.Next, true
}

// HasNext returns a boolean if a field has been set.
func (o *ListAgentGatewayTools200ResponseLinks) HasNext() bool {
	if o != nil && !IsNil(o.Next) {
		return true
	}

	return false
}

// SetNext gets a reference to the given string and assigns it to the Next field.
func (o *ListAgentGatewayTools200ResponseLinks) SetNext(v string) {
	o.Next = &v
}

// GetSelf returns the Self field value
func (o *ListAgentGatewayTools200ResponseLinks) GetSelf() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Self
}

// GetSelfOk returns a tuple with the Self field value
// and a boolean to check if the value has been set.
func (o *ListAgentGatewayTools200ResponseLinks) GetSelfOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Self, true
}

// SetSelf sets field value
func (o *ListAgentGatewayTools200ResponseLinks) SetSelf(v string) {
	o.Self = v
}

// GetParent returns the Parent field value if set, zero value otherwise.
func (o *ListAgentGatewayTools200ResponseLinks) GetParent() string {
	if o == nil || IsNil(o.Parent) {
		var ret string
		return ret
	}
	return *o.Parent
}

// GetParentOk returns a tuple with the Parent field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ListAgentGatewayTools200ResponseLinks) GetParentOk() (*string, bool) {
	if o == nil || IsNil(o.Parent) {
		return nil, false
	}
	return o.Parent, true
}

// HasParent returns a boolean if a field has been set.
func (o *ListAgentGatewayTools200ResponseLinks) HasParent() bool {
	if o != nil && !IsNil(o.Parent) {
		return true
	}

	return false
}

// SetParent gets a reference to the given string and assigns it to the Parent field.
func (o *ListAgentGatewayTools200ResponseLinks) SetParent(v string) {
	o.Parent = &v
}

func (o ListAgentGatewayTools200ResponseLinks) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ListAgentGatewayTools200ResponseLinks) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Next) {
		toSerialize["next"] = o.Next
	}
	toSerialize["self"] = o.Self
	if !IsNil(o.Parent) {
		toSerialize["parent"] = o.Parent
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ListAgentGatewayTools200ResponseLinks) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"self",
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

	varListAgentGatewayTools200ResponseLinks := _ListAgentGatewayTools200ResponseLinks{}

	err = json.Unmarshal(data, &varListAgentGatewayTools200ResponseLinks)

	if err != nil {
		return err
	}

	*o = ListAgentGatewayTools200ResponseLinks(varListAgentGatewayTools200ResponseLinks)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "next")
		delete(additionalProperties, "self")
		delete(additionalProperties, "parent")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableListAgentGatewayTools200ResponseLinks struct {
	value *ListAgentGatewayTools200ResponseLinks
	isSet bool
}

func (v NullableListAgentGatewayTools200ResponseLinks) Get() *ListAgentGatewayTools200ResponseLinks {
	return v.value
}

func (v *NullableListAgentGatewayTools200ResponseLinks) Set(val *ListAgentGatewayTools200ResponseLinks) {
	v.value = val
	v.isSet = true
}

func (v NullableListAgentGatewayTools200ResponseLinks) IsSet() bool {
	return v.isSet
}

func (v *NullableListAgentGatewayTools200ResponseLinks) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableListAgentGatewayTools200ResponseLinks(val *ListAgentGatewayTools200ResponseLinks) *NullableListAgentGatewayTools200ResponseLinks {
	return &NullableListAgentGatewayTools200ResponseLinks{value: val, isSet: true}
}

func (v NullableListAgentGatewayTools200ResponseLinks) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableListAgentGatewayTools200ResponseLinks) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
