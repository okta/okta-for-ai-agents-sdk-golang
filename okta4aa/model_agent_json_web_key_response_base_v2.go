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

// checks if the AgentJsonWebKeyResponseBaseV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentJsonWebKeyResponseBaseV2{}

// AgentJsonWebKeyResponseBaseV2 struct for AgentJsonWebKeyResponseBaseV2
type AgentJsonWebKeyResponseBaseV2 struct {
	// Timestamp of when the AI agent JSON Web Key was created
	Created *string `json:"created,omitempty"`
	// The unique identifier of the AI agent JSON Web Key
	Id *string `json:"id,omitempty"`
	// Timestamp of when the AI agent JSON Web Key was last updated
	LastUpdated          *string                 `json:"lastUpdated,omitempty"`
	Links                *AgentCredentialLinksV2 `json:"_links,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentJsonWebKeyResponseBaseV2 AgentJsonWebKeyResponseBaseV2

// NewAgentJsonWebKeyResponseBaseV2 instantiates a new AgentJsonWebKeyResponseBaseV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentJsonWebKeyResponseBaseV2() *AgentJsonWebKeyResponseBaseV2 {
	this := AgentJsonWebKeyResponseBaseV2{}
	return &this
}

// NewAgentJsonWebKeyResponseBaseV2WithDefaults instantiates a new AgentJsonWebKeyResponseBaseV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentJsonWebKeyResponseBaseV2WithDefaults() *AgentJsonWebKeyResponseBaseV2 {
	this := AgentJsonWebKeyResponseBaseV2{}
	return &this
}

// GetCreated returns the Created field value if set, zero value otherwise.
func (o *AgentJsonWebKeyResponseBaseV2) GetCreated() string {
	if o == nil || IsNil(o.Created) {
		var ret string
		return ret
	}
	return *o.Created
}

// GetCreatedOk returns a tuple with the Created field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentJsonWebKeyResponseBaseV2) GetCreatedOk() (*string, bool) {
	if o == nil || IsNil(o.Created) {
		return nil, false
	}
	return o.Created, true
}

// HasCreated returns a boolean if a field has been set.
func (o *AgentJsonWebKeyResponseBaseV2) HasCreated() bool {
	if o != nil && !IsNil(o.Created) {
		return true
	}

	return false
}

// SetCreated gets a reference to the given string and assigns it to the Created field.
func (o *AgentJsonWebKeyResponseBaseV2) SetCreated(v string) {
	o.Created = &v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *AgentJsonWebKeyResponseBaseV2) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentJsonWebKeyResponseBaseV2) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *AgentJsonWebKeyResponseBaseV2) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *AgentJsonWebKeyResponseBaseV2) SetId(v string) {
	o.Id = &v
}

// GetLastUpdated returns the LastUpdated field value if set, zero value otherwise.
func (o *AgentJsonWebKeyResponseBaseV2) GetLastUpdated() string {
	if o == nil || IsNil(o.LastUpdated) {
		var ret string
		return ret
	}
	return *o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentJsonWebKeyResponseBaseV2) GetLastUpdatedOk() (*string, bool) {
	if o == nil || IsNil(o.LastUpdated) {
		return nil, false
	}
	return o.LastUpdated, true
}

// HasLastUpdated returns a boolean if a field has been set.
func (o *AgentJsonWebKeyResponseBaseV2) HasLastUpdated() bool {
	if o != nil && !IsNil(o.LastUpdated) {
		return true
	}

	return false
}

// SetLastUpdated gets a reference to the given string and assigns it to the LastUpdated field.
func (o *AgentJsonWebKeyResponseBaseV2) SetLastUpdated(v string) {
	o.LastUpdated = &v
}

// GetLinks returns the Links field value if set, zero value otherwise.
func (o *AgentJsonWebKeyResponseBaseV2) GetLinks() AgentCredentialLinksV2 {
	if o == nil || IsNil(o.Links) {
		var ret AgentCredentialLinksV2
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentJsonWebKeyResponseBaseV2) GetLinksOk() (*AgentCredentialLinksV2, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}
	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *AgentJsonWebKeyResponseBaseV2) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given AgentCredentialLinksV2 and assigns it to the Links field.
func (o *AgentJsonWebKeyResponseBaseV2) SetLinks(v AgentCredentialLinksV2) {
	o.Links = &v
}

func (o AgentJsonWebKeyResponseBaseV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentJsonWebKeyResponseBaseV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	if !IsNil(o.Links) {
		toSerialize["_links"] = o.Links
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentJsonWebKeyResponseBaseV2) UnmarshalJSON(data []byte) (err error) {
	varAgentJsonWebKeyResponseBaseV2 := _AgentJsonWebKeyResponseBaseV2{}

	err = json.Unmarshal(data, &varAgentJsonWebKeyResponseBaseV2)

	if err != nil {
		return err
	}

	*o = AgentJsonWebKeyResponseBaseV2(varAgentJsonWebKeyResponseBaseV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "created")
		delete(additionalProperties, "id")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentJsonWebKeyResponseBaseV2 struct {
	value *AgentJsonWebKeyResponseBaseV2
	isSet bool
}

func (v NullableAgentJsonWebKeyResponseBaseV2) Get() *AgentJsonWebKeyResponseBaseV2 {
	return v.value
}

func (v *NullableAgentJsonWebKeyResponseBaseV2) Set(val *AgentJsonWebKeyResponseBaseV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentJsonWebKeyResponseBaseV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentJsonWebKeyResponseBaseV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentJsonWebKeyResponseBaseV2(val *AgentJsonWebKeyResponseBaseV2) *NullableAgentJsonWebKeyResponseBaseV2 {
	return &NullableAgentJsonWebKeyResponseBaseV2{value: val, isSet: true}
}

func (v NullableAgentJsonWebKeyResponseBaseV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentJsonWebKeyResponseBaseV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
