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

// checks if the PatchAgentGatewayV2RequestProfile type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PatchAgentGatewayV2RequestProfile{}

// PatchAgentGatewayV2RequestProfile struct for PatchAgentGatewayV2RequestProfile
type PatchAgentGatewayV2RequestProfile struct {
	// Human-readable display name for the agent gateway
	DisplayName *string `json:"displayName,omitempty"`
	// Description of the agent gateway
	Description          NullableString `json:"description,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _PatchAgentGatewayV2RequestProfile PatchAgentGatewayV2RequestProfile

// NewPatchAgentGatewayV2RequestProfile instantiates a new PatchAgentGatewayV2RequestProfile object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPatchAgentGatewayV2RequestProfile() *PatchAgentGatewayV2RequestProfile {
	this := PatchAgentGatewayV2RequestProfile{}
	return &this
}

// NewPatchAgentGatewayV2RequestProfileWithDefaults instantiates a new PatchAgentGatewayV2RequestProfile object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPatchAgentGatewayV2RequestProfileWithDefaults() *PatchAgentGatewayV2RequestProfile {
	this := PatchAgentGatewayV2RequestProfile{}
	return &this
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *PatchAgentGatewayV2RequestProfile) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchAgentGatewayV2RequestProfile) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *PatchAgentGatewayV2RequestProfile) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *PatchAgentGatewayV2RequestProfile) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *PatchAgentGatewayV2RequestProfile) GetDescription() string {
	if o == nil || IsNil(o.Description.Get()) {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *PatchAgentGatewayV2RequestProfile) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *PatchAgentGatewayV2RequestProfile) HasDescription() bool {
	if o != nil && o.Description.IsSet() {
		return true
	}

	return false
}

// SetDescription gets a reference to the given NullableString and assigns it to the Description field.
func (o *PatchAgentGatewayV2RequestProfile) SetDescription(v string) {
	o.Description.Set(&v)
}

// SetDescriptionNil sets the value for Description to be an explicit nil
func (o *PatchAgentGatewayV2RequestProfile) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil
func (o *PatchAgentGatewayV2RequestProfile) UnsetDescription() {
	o.Description.Unset()
}

func (o PatchAgentGatewayV2RequestProfile) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PatchAgentGatewayV2RequestProfile) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *PatchAgentGatewayV2RequestProfile) UnmarshalJSON(data []byte) (err error) {
	varPatchAgentGatewayV2RequestProfile := _PatchAgentGatewayV2RequestProfile{}

	err = json.Unmarshal(data, &varPatchAgentGatewayV2RequestProfile)

	if err != nil {
		return err
	}

	*o = PatchAgentGatewayV2RequestProfile(varPatchAgentGatewayV2RequestProfile)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "description")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullablePatchAgentGatewayV2RequestProfile struct {
	value *PatchAgentGatewayV2RequestProfile
	isSet bool
}

func (v NullablePatchAgentGatewayV2RequestProfile) Get() *PatchAgentGatewayV2RequestProfile {
	return v.value
}

func (v *NullablePatchAgentGatewayV2RequestProfile) Set(val *PatchAgentGatewayV2RequestProfile) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchAgentGatewayV2RequestProfile) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchAgentGatewayV2RequestProfile) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchAgentGatewayV2RequestProfile(val *PatchAgentGatewayV2RequestProfile) *NullablePatchAgentGatewayV2RequestProfile {
	return &NullablePatchAgentGatewayV2RequestProfile{value: val, isSet: true}
}

func (v NullablePatchAgentGatewayV2RequestProfile) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchAgentGatewayV2RequestProfile) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
