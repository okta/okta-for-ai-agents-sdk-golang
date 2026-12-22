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

// checks if the DelegationLinkV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DelegationLinkV2{}

// DelegationLinkV2 A delegation link that defines a token source and target resource
type DelegationLinkV2 struct {
	From DelegationLinkFromV2 `json:"from"`
	// Unique ID for the delegation link
	Id                   string                    `json:"id"`
	To                   DelegationLinkToV2        `json:"to"`
	Embedded             *DelegationLinkEmbeddedV2 `json:"_embedded,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _DelegationLinkV2 DelegationLinkV2

// NewDelegationLinkV2 instantiates a new DelegationLinkV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDelegationLinkV2(from DelegationLinkFromV2, id string, to DelegationLinkToV2) *DelegationLinkV2 {
	this := DelegationLinkV2{}
	this.From = from
	this.Id = id
	this.To = to
	return &this
}

// NewDelegationLinkV2WithDefaults instantiates a new DelegationLinkV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDelegationLinkV2WithDefaults() *DelegationLinkV2 {
	this := DelegationLinkV2{}
	return &this
}

// GetFrom returns the From field value
func (o *DelegationLinkV2) GetFrom() DelegationLinkFromV2 {
	if o == nil {
		var ret DelegationLinkFromV2
		return ret
	}

	return o.From
}

// GetFromOk returns a tuple with the From field value
// and a boolean to check if the value has been set.
func (o *DelegationLinkV2) GetFromOk() (*DelegationLinkFromV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.From, true
}

// SetFrom sets field value
func (o *DelegationLinkV2) SetFrom(v DelegationLinkFromV2) {
	o.From = v
}

// GetId returns the Id field value
func (o *DelegationLinkV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *DelegationLinkV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *DelegationLinkV2) SetId(v string) {
	o.Id = v
}

// GetTo returns the To field value
func (o *DelegationLinkV2) GetTo() DelegationLinkToV2 {
	if o == nil {
		var ret DelegationLinkToV2
		return ret
	}

	return o.To
}

// GetToOk returns a tuple with the To field value
// and a boolean to check if the value has been set.
func (o *DelegationLinkV2) GetToOk() (*DelegationLinkToV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.To, true
}

// SetTo sets field value
func (o *DelegationLinkV2) SetTo(v DelegationLinkToV2) {
	o.To = v
}

// GetEmbedded returns the Embedded field value if set, zero value otherwise.
func (o *DelegationLinkV2) GetEmbedded() DelegationLinkEmbeddedV2 {
	if o == nil || IsNil(o.Embedded) {
		var ret DelegationLinkEmbeddedV2
		return ret
	}
	return *o.Embedded
}

// GetEmbeddedOk returns a tuple with the Embedded field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DelegationLinkV2) GetEmbeddedOk() (*DelegationLinkEmbeddedV2, bool) {
	if o == nil || IsNil(o.Embedded) {
		return nil, false
	}
	return o.Embedded, true
}

// HasEmbedded returns a boolean if a field has been set.
func (o *DelegationLinkV2) HasEmbedded() bool {
	if o != nil && !IsNil(o.Embedded) {
		return true
	}

	return false
}

// SetEmbedded gets a reference to the given DelegationLinkEmbeddedV2 and assigns it to the Embedded field.
func (o *DelegationLinkV2) SetEmbedded(v DelegationLinkEmbeddedV2) {
	o.Embedded = &v
}

func (o DelegationLinkV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o DelegationLinkV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["from"] = o.From
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	toSerialize["to"] = o.To
	if !IsNil(o.Embedded) {
		toSerialize["_embedded"] = o.Embedded
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *DelegationLinkV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"from",
		"id",
		"to",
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

	varDelegationLinkV2 := _DelegationLinkV2{}

	err = json.Unmarshal(data, &varDelegationLinkV2)

	if err != nil {
		return err
	}

	*o = DelegationLinkV2(varDelegationLinkV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "from")
		delete(additionalProperties, "id")
		delete(additionalProperties, "to")
		delete(additionalProperties, "_embedded")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableDelegationLinkV2 struct {
	value *DelegationLinkV2
	isSet bool
}

func (v NullableDelegationLinkV2) Get() *DelegationLinkV2 {
	return v.value
}

func (v *NullableDelegationLinkV2) Set(val *DelegationLinkV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkV2(val *DelegationLinkV2) *NullableDelegationLinkV2 {
	return &NullableDelegationLinkV2{value: val, isSet: true}
}

func (v NullableDelegationLinkV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
