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

// checks if the CreateAgentGatewayV2Request type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateAgentGatewayV2Request{}

// CreateAgentGatewayV2Request Request to create a new agent gateway
type CreateAgentGatewayV2Request struct {
	Profile CreateAgentGatewayV2RequestProfile `json:"profile"`
	// A URI path suffix that uniquely identifies this agent gateway
	ResourcePath         string `json:"resourcePath" validate:"regexp=^[a-zA-Z0-9\\\\-._~]+$"`
	AdditionalProperties map[string]interface{}
}

type _CreateAgentGatewayV2Request CreateAgentGatewayV2Request

// NewCreateAgentGatewayV2Request instantiates a new CreateAgentGatewayV2Request object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateAgentGatewayV2Request(profile CreateAgentGatewayV2RequestProfile, resourcePath string) *CreateAgentGatewayV2Request {
	this := CreateAgentGatewayV2Request{}
	this.Profile = profile
	this.ResourcePath = resourcePath
	return &this
}

// NewCreateAgentGatewayV2RequestWithDefaults instantiates a new CreateAgentGatewayV2Request object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateAgentGatewayV2RequestWithDefaults() *CreateAgentGatewayV2Request {
	this := CreateAgentGatewayV2Request{}
	return &this
}

// GetProfile returns the Profile field value
func (o *CreateAgentGatewayV2Request) GetProfile() CreateAgentGatewayV2RequestProfile {
	if o == nil {
		var ret CreateAgentGatewayV2RequestProfile
		return ret
	}

	return o.Profile
}

// GetProfileOk returns a tuple with the Profile field value
// and a boolean to check if the value has been set.
func (o *CreateAgentGatewayV2Request) GetProfileOk() (*CreateAgentGatewayV2RequestProfile, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Profile, true
}

// SetProfile sets field value
func (o *CreateAgentGatewayV2Request) SetProfile(v CreateAgentGatewayV2RequestProfile) {
	o.Profile = v
}

// GetResourcePath returns the ResourcePath field value
func (o *CreateAgentGatewayV2Request) GetResourcePath() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourcePath
}

// GetResourcePathOk returns a tuple with the ResourcePath field value
// and a boolean to check if the value has been set.
func (o *CreateAgentGatewayV2Request) GetResourcePathOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourcePath, true
}

// SetResourcePath sets field value
func (o *CreateAgentGatewayV2Request) SetResourcePath(v string) {
	o.ResourcePath = v
}

func (o CreateAgentGatewayV2Request) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateAgentGatewayV2Request) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["profile"] = o.Profile
	toSerialize["resourcePath"] = o.ResourcePath

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CreateAgentGatewayV2Request) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"profile",
		"resourcePath",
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

	varCreateAgentGatewayV2Request := _CreateAgentGatewayV2Request{}

	err = json.Unmarshal(data, &varCreateAgentGatewayV2Request)

	if err != nil {
		return err
	}

	*o = CreateAgentGatewayV2Request(varCreateAgentGatewayV2Request)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "profile")
		delete(additionalProperties, "resourcePath")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCreateAgentGatewayV2Request struct {
	value *CreateAgentGatewayV2Request
	isSet bool
}

func (v NullableCreateAgentGatewayV2Request) Get() *CreateAgentGatewayV2Request {
	return v.value
}

func (v *NullableCreateAgentGatewayV2Request) Set(val *CreateAgentGatewayV2Request) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateAgentGatewayV2Request) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateAgentGatewayV2Request) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateAgentGatewayV2Request(val *CreateAgentGatewayV2Request) *NullableCreateAgentGatewayV2Request {
	return &NullableCreateAgentGatewayV2Request{value: val, isSet: true}
}

func (v NullableCreateAgentGatewayV2Request) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateAgentGatewayV2Request) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
