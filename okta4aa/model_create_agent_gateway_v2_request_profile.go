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

// checks if the CreateAgentGatewayV2RequestProfile type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateAgentGatewayV2RequestProfile{}

// CreateAgentGatewayV2RequestProfile struct for CreateAgentGatewayV2RequestProfile
type CreateAgentGatewayV2RequestProfile struct {
	// Human-readable display name for the agent gateway
	DisplayName string `json:"displayName"`
	// Description of the agent gateway
	Description          *string `json:"description,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _CreateAgentGatewayV2RequestProfile CreateAgentGatewayV2RequestProfile

// NewCreateAgentGatewayV2RequestProfile instantiates a new CreateAgentGatewayV2RequestProfile object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateAgentGatewayV2RequestProfile(displayName string) *CreateAgentGatewayV2RequestProfile {
	this := CreateAgentGatewayV2RequestProfile{}
	this.DisplayName = displayName
	return &this
}

// NewCreateAgentGatewayV2RequestProfileWithDefaults instantiates a new CreateAgentGatewayV2RequestProfile object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateAgentGatewayV2RequestProfileWithDefaults() *CreateAgentGatewayV2RequestProfile {
	this := CreateAgentGatewayV2RequestProfile{}
	return &this
}

// GetDisplayName returns the DisplayName field value
func (o *CreateAgentGatewayV2RequestProfile) GetDisplayName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value
// and a boolean to check if the value has been set.
func (o *CreateAgentGatewayV2RequestProfile) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DisplayName, true
}

// SetDisplayName sets field value
func (o *CreateAgentGatewayV2RequestProfile) SetDisplayName(v string) {
	o.DisplayName = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CreateAgentGatewayV2RequestProfile) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateAgentGatewayV2RequestProfile) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CreateAgentGatewayV2RequestProfile) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CreateAgentGatewayV2RequestProfile) SetDescription(v string) {
	o.Description = &v
}

func (o CreateAgentGatewayV2RequestProfile) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateAgentGatewayV2RequestProfile) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["displayName"] = o.DisplayName
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CreateAgentGatewayV2RequestProfile) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"displayName",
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

	varCreateAgentGatewayV2RequestProfile := _CreateAgentGatewayV2RequestProfile{}

	err = json.Unmarshal(data, &varCreateAgentGatewayV2RequestProfile)

	if err != nil {
		return err
	}

	*o = CreateAgentGatewayV2RequestProfile(varCreateAgentGatewayV2RequestProfile)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "description")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCreateAgentGatewayV2RequestProfile struct {
	value *CreateAgentGatewayV2RequestProfile
	isSet bool
}

func (v NullableCreateAgentGatewayV2RequestProfile) Get() *CreateAgentGatewayV2RequestProfile {
	return v.value
}

func (v *NullableCreateAgentGatewayV2RequestProfile) Set(val *CreateAgentGatewayV2RequestProfile) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateAgentGatewayV2RequestProfile) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateAgentGatewayV2RequestProfile) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateAgentGatewayV2RequestProfile(val *CreateAgentGatewayV2RequestProfile) *NullableCreateAgentGatewayV2RequestProfile {
	return &NullableCreateAgentGatewayV2RequestProfile{value: val, isSet: true}
}

func (v NullableCreateAgentGatewayV2RequestProfile) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateAgentGatewayV2RequestProfile) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
