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

// checks if the A2AServerV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &A2AServerV2{}

// A2AServerV2 An A2A server represents the resource server identity of an AI agent in agent-to-agent deployments, identified by a `resourceUrl` (resource URL). A2A servers are automatically created when an [AI agent](/openapi/okta-management/management/tag/AIAgentRegistration/) is registered with a `resourceUrl` and automatically deleted when the AI agent is deleted.
type A2AServerV2 struct {
	// Unique ID for the A2A server. This is the same as the associated AI agent ID.
	A2aServerId string `json:"a2aServerId"`
	// Timestamp when the A2A server was created
	Created time.Time `json:"created"`
	// Timestamp when the A2A server was last updated
	LastUpdated time.Time `json:"lastUpdated"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the A2A server. The A2A server shares the same primary key as its associated AI agent.
	Orn string `json:"orn"`
	// The resource URL for the A2A server
	ResourceUrl          string `json:"resourceUrl"`
	AdditionalProperties map[string]interface{}
}

type _A2AServerV2 A2AServerV2

// NewA2AServerV2 instantiates a new A2AServerV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewA2AServerV2(a2aServerId string, created time.Time, lastUpdated time.Time, orn string, resourceUrl string) *A2AServerV2 {
	this := A2AServerV2{}
	this.A2aServerId = a2aServerId
	this.Created = created
	this.LastUpdated = lastUpdated
	this.Orn = orn
	this.ResourceUrl = resourceUrl
	return &this
}

// NewA2AServerV2WithDefaults instantiates a new A2AServerV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewA2AServerV2WithDefaults() *A2AServerV2 {
	this := A2AServerV2{}
	return &this
}

// GetA2aServerId returns the A2aServerId field value
func (o *A2AServerV2) GetA2aServerId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.A2aServerId
}

// GetA2aServerIdOk returns a tuple with the A2aServerId field value
// and a boolean to check if the value has been set.
func (o *A2AServerV2) GetA2aServerIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.A2aServerId, true
}

// SetA2aServerId sets field value
func (o *A2AServerV2) SetA2aServerId(v string) {
	o.A2aServerId = v
}

// GetCreated returns the Created field value
func (o *A2AServerV2) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *A2AServerV2) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *A2AServerV2) SetCreated(v time.Time) {
	o.Created = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *A2AServerV2) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *A2AServerV2) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *A2AServerV2) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetOrn returns the Orn field value
func (o *A2AServerV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *A2AServerV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *A2AServerV2) SetOrn(v string) {
	o.Orn = v
}

// GetResourceUrl returns the ResourceUrl field value
func (o *A2AServerV2) GetResourceUrl() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceUrl
}

// GetResourceUrlOk returns a tuple with the ResourceUrl field value
// and a boolean to check if the value has been set.
func (o *A2AServerV2) GetResourceUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceUrl, true
}

// SetResourceUrl sets field value
func (o *A2AServerV2) SetResourceUrl(v string) {
	o.ResourceUrl = v
}

func (o A2AServerV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o A2AServerV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.A2aServerId) {
		toSerialize["a2aServerId"] = o.A2aServerId
	}
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	if !IsZero(o.Orn) {
		toSerialize["orn"] = o.Orn
	}
	if !IsZero(o.ResourceUrl) {
		toSerialize["resourceUrl"] = o.ResourceUrl
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *A2AServerV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"a2aServerId",
		"created",
		"lastUpdated",
		"orn",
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

	varA2AServerV2 := _A2AServerV2{}

	err = json.Unmarshal(data, &varA2AServerV2)

	if err != nil {
		return err
	}

	*o = A2AServerV2(varA2AServerV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "a2aServerId")
		delete(additionalProperties, "created")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "resourceUrl")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableA2AServerV2 struct {
	value *A2AServerV2
	isSet bool
}

func (v NullableA2AServerV2) Get() *A2AServerV2 {
	return v.value
}

func (v *NullableA2AServerV2) Set(val *A2AServerV2) {
	v.value = val
	v.isSet = true
}

func (v NullableA2AServerV2) IsSet() bool {
	return v.isSet
}

func (v *NullableA2AServerV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableA2AServerV2(val *A2AServerV2) *NullableA2AServerV2 {
	return &NullableA2AServerV2{value: val, isSet: true}
}

func (v NullableA2AServerV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableA2AServerV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
