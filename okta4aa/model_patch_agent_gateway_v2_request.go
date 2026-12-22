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

// checks if the PatchAgentGatewayV2Request type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PatchAgentGatewayV2Request{}

// PatchAgentGatewayV2Request JSON Merge Patch for an agent gateway.
type PatchAgentGatewayV2Request struct {
	Profile              *PatchAgentGatewayV2RequestProfile `json:"profile,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _PatchAgentGatewayV2Request PatchAgentGatewayV2Request

// NewPatchAgentGatewayV2Request instantiates a new PatchAgentGatewayV2Request object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPatchAgentGatewayV2Request() *PatchAgentGatewayV2Request {
	this := PatchAgentGatewayV2Request{}
	return &this
}

// NewPatchAgentGatewayV2RequestWithDefaults instantiates a new PatchAgentGatewayV2Request object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPatchAgentGatewayV2RequestWithDefaults() *PatchAgentGatewayV2Request {
	this := PatchAgentGatewayV2Request{}
	return &this
}

// GetProfile returns the Profile field value if set, zero value otherwise.
func (o *PatchAgentGatewayV2Request) GetProfile() PatchAgentGatewayV2RequestProfile {
	if o == nil || IsNil(o.Profile) {
		var ret PatchAgentGatewayV2RequestProfile
		return ret
	}
	return *o.Profile
}

// GetProfileOk returns a tuple with the Profile field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchAgentGatewayV2Request) GetProfileOk() (*PatchAgentGatewayV2RequestProfile, bool) {
	if o == nil || IsNil(o.Profile) {
		return nil, false
	}
	return o.Profile, true
}

// HasProfile returns a boolean if a field has been set.
func (o *PatchAgentGatewayV2Request) HasProfile() bool {
	if o != nil && !IsNil(o.Profile) {
		return true
	}

	return false
}

// SetProfile gets a reference to the given PatchAgentGatewayV2RequestProfile and assigns it to the Profile field.
func (o *PatchAgentGatewayV2Request) SetProfile(v PatchAgentGatewayV2RequestProfile) {
	o.Profile = &v
}

func (o PatchAgentGatewayV2Request) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PatchAgentGatewayV2Request) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Profile) {
		toSerialize["profile"] = o.Profile
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *PatchAgentGatewayV2Request) UnmarshalJSON(data []byte) (err error) {
	varPatchAgentGatewayV2Request := _PatchAgentGatewayV2Request{}

	err = json.Unmarshal(data, &varPatchAgentGatewayV2Request)

	if err != nil {
		return err
	}

	*o = PatchAgentGatewayV2Request(varPatchAgentGatewayV2Request)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "profile")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullablePatchAgentGatewayV2Request struct {
	value *PatchAgentGatewayV2Request
	isSet bool
}

func (v NullablePatchAgentGatewayV2Request) Get() *PatchAgentGatewayV2Request {
	return v.value
}

func (v *NullablePatchAgentGatewayV2Request) Set(val *PatchAgentGatewayV2Request) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchAgentGatewayV2Request) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchAgentGatewayV2Request) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchAgentGatewayV2Request(val *PatchAgentGatewayV2Request) *NullablePatchAgentGatewayV2Request {
	return &NullablePatchAgentGatewayV2Request{value: val, isSet: true}
}

func (v NullablePatchAgentGatewayV2Request) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchAgentGatewayV2Request) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
