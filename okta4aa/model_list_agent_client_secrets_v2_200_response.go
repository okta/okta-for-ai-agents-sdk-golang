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

// checks if the ListAgentClientSecretsV2200Response type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ListAgentClientSecretsV2200Response{}

// ListAgentClientSecretsV2200Response struct for ListAgentClientSecretsV2200Response
type ListAgentClientSecretsV2200Response struct {
	Data                 []AgentClientSecretV2       `json:"data"`
	Links                *AgentCredentialListLinksV2 `json:"_links,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ListAgentClientSecretsV2200Response ListAgentClientSecretsV2200Response

// NewListAgentClientSecretsV2200Response instantiates a new ListAgentClientSecretsV2200Response object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewListAgentClientSecretsV2200Response(data []AgentClientSecretV2) *ListAgentClientSecretsV2200Response {
	this := ListAgentClientSecretsV2200Response{}
	this.Data = data
	return &this
}

// NewListAgentClientSecretsV2200ResponseWithDefaults instantiates a new ListAgentClientSecretsV2200Response object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewListAgentClientSecretsV2200ResponseWithDefaults() *ListAgentClientSecretsV2200Response {
	this := ListAgentClientSecretsV2200Response{}
	return &this
}

// GetData returns the Data field value
func (o *ListAgentClientSecretsV2200Response) GetData() []AgentClientSecretV2 {
	if o == nil {
		var ret []AgentClientSecretV2
		return ret
	}

	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ListAgentClientSecretsV2200Response) GetDataOk() ([]AgentClientSecretV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data, true
}

// SetData sets field value
func (o *ListAgentClientSecretsV2200Response) SetData(v []AgentClientSecretV2) {
	o.Data = v
}

// GetLinks returns the Links field value if set, zero value otherwise.
func (o *ListAgentClientSecretsV2200Response) GetLinks() AgentCredentialListLinksV2 {
	if o == nil || IsNil(o.Links) {
		var ret AgentCredentialListLinksV2
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ListAgentClientSecretsV2200Response) GetLinksOk() (*AgentCredentialListLinksV2, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}
	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *ListAgentClientSecretsV2200Response) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given AgentCredentialListLinksV2 and assigns it to the Links field.
func (o *ListAgentClientSecretsV2200Response) SetLinks(v AgentCredentialListLinksV2) {
	o.Links = &v
}

func (o ListAgentClientSecretsV2200Response) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ListAgentClientSecretsV2200Response) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["data"] = o.Data
	if !IsNil(o.Links) {
		toSerialize["_links"] = o.Links
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ListAgentClientSecretsV2200Response) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"data",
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

	varListAgentClientSecretsV2200Response := _ListAgentClientSecretsV2200Response{}

	err = json.Unmarshal(data, &varListAgentClientSecretsV2200Response)

	if err != nil {
		return err
	}

	*o = ListAgentClientSecretsV2200Response(varListAgentClientSecretsV2200Response)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "data")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableListAgentClientSecretsV2200Response struct {
	value *ListAgentClientSecretsV2200Response
	isSet bool
}

func (v NullableListAgentClientSecretsV2200Response) Get() *ListAgentClientSecretsV2200Response {
	return v.value
}

func (v *NullableListAgentClientSecretsV2200Response) Set(val *ListAgentClientSecretsV2200Response) {
	v.value = val
	v.isSet = true
}

func (v NullableListAgentClientSecretsV2200Response) IsSet() bool {
	return v.isSet
}

func (v *NullableListAgentClientSecretsV2200Response) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableListAgentClientSecretsV2200Response(val *ListAgentClientSecretsV2200Response) *NullableListAgentClientSecretsV2200Response {
	return &NullableListAgentClientSecretsV2200Response{value: val, isSet: true}
}

func (v NullableListAgentClientSecretsV2200Response) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableListAgentClientSecretsV2200Response) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
