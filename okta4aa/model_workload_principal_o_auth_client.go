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

// checks if the WorkloadPrincipalOAuthClient type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &WorkloadPrincipalOAuthClient{}

// WorkloadPrincipalOAuthClient The workload principal's OAuth client identity.
type WorkloadPrincipalOAuthClient struct {
	// The workload principal's OAuth `clientId`.
	ClientId string `json:"clientId"`
	// OAuth client type. The value is `CIMD` for CIMD-based agent registration.
	Type                 *string `json:"type,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _WorkloadPrincipalOAuthClient WorkloadPrincipalOAuthClient

// NewWorkloadPrincipalOAuthClient instantiates a new WorkloadPrincipalOAuthClient object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewWorkloadPrincipalOAuthClient(clientId string) *WorkloadPrincipalOAuthClient {
	this := WorkloadPrincipalOAuthClient{}
	this.ClientId = clientId
	return &this
}

// NewWorkloadPrincipalOAuthClientWithDefaults instantiates a new WorkloadPrincipalOAuthClient object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewWorkloadPrincipalOAuthClientWithDefaults() *WorkloadPrincipalOAuthClient {
	this := WorkloadPrincipalOAuthClient{}
	return &this
}

// GetClientId returns the ClientId field value
func (o *WorkloadPrincipalOAuthClient) GetClientId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ClientId
}

// GetClientIdOk returns a tuple with the ClientId field value
// and a boolean to check if the value has been set.
func (o *WorkloadPrincipalOAuthClient) GetClientIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClientId, true
}

// SetClientId sets field value
func (o *WorkloadPrincipalOAuthClient) SetClientId(v string) {
	o.ClientId = v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *WorkloadPrincipalOAuthClient) GetType() string {
	if o == nil || IsNil(o.Type) {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WorkloadPrincipalOAuthClient) GetTypeOk() (*string, bool) {
	if o == nil || IsNil(o.Type) {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *WorkloadPrincipalOAuthClient) HasType() bool {
	if o != nil && !IsNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *WorkloadPrincipalOAuthClient) SetType(v string) {
	o.Type = &v
}

func (o WorkloadPrincipalOAuthClient) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o WorkloadPrincipalOAuthClient) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.ClientId) {
		toSerialize["clientId"] = o.ClientId
	}
	if !IsNil(o.Type) {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *WorkloadPrincipalOAuthClient) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"clientId",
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

	varWorkloadPrincipalOAuthClient := _WorkloadPrincipalOAuthClient{}

	err = json.Unmarshal(data, &varWorkloadPrincipalOAuthClient)

	if err != nil {
		return err
	}

	*o = WorkloadPrincipalOAuthClient(varWorkloadPrincipalOAuthClient)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "clientId")
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableWorkloadPrincipalOAuthClient struct {
	value *WorkloadPrincipalOAuthClient
	isSet bool
}

func (v NullableWorkloadPrincipalOAuthClient) Get() *WorkloadPrincipalOAuthClient {
	return v.value
}

func (v *NullableWorkloadPrincipalOAuthClient) Set(val *WorkloadPrincipalOAuthClient) {
	v.value = val
	v.isSet = true
}

func (v NullableWorkloadPrincipalOAuthClient) IsSet() bool {
	return v.isSet
}

func (v *NullableWorkloadPrincipalOAuthClient) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableWorkloadPrincipalOAuthClient(val *WorkloadPrincipalOAuthClient) *NullableWorkloadPrincipalOAuthClient {
	return &NullableWorkloadPrincipalOAuthClient{value: val, isSet: true}
}

func (v NullableWorkloadPrincipalOAuthClient) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableWorkloadPrincipalOAuthClient) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
