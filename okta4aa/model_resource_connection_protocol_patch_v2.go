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

// checks if the ResourceConnectionProtocolPatchV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionProtocolPatchV2{}

// ResourceConnectionProtocolPatchV2 Scope settings to update. Valid only for `IDENTITY_ASSERTION` connections. Returns a `400` error for `STS` connections. If you specify `scopeCondition`, you must also specify `scopes`, and vice versa.
type ResourceConnectionProtocolPatchV2 struct {
	ScopeCondition *ScopeCondition `json:"scopeCondition,omitempty"`
	// Array of scopes. Required for all `scopeCondition` values.
	Scopes []string `json:"scopes,omitempty"`
}

// NewResourceConnectionProtocolPatchV2 instantiates a new ResourceConnectionProtocolPatchV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionProtocolPatchV2() *ResourceConnectionProtocolPatchV2 {
	this := ResourceConnectionProtocolPatchV2{}
	return &this
}

// NewResourceConnectionProtocolPatchV2WithDefaults instantiates a new ResourceConnectionProtocolPatchV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionProtocolPatchV2WithDefaults() *ResourceConnectionProtocolPatchV2 {
	this := ResourceConnectionProtocolPatchV2{}
	return &this
}

// GetScopeCondition returns the ScopeCondition field value if set, zero value otherwise.
func (o *ResourceConnectionProtocolPatchV2) GetScopeCondition() ScopeCondition {
	if o == nil || IsNil(o.ScopeCondition) {
		var ret ScopeCondition
		return ret
	}
	return *o.ScopeCondition
}

// GetScopeConditionOk returns a tuple with the ScopeCondition field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionProtocolPatchV2) GetScopeConditionOk() (*ScopeCondition, bool) {
	if o == nil || IsNil(o.ScopeCondition) {
		return nil, false
	}
	return o.ScopeCondition, true
}

// HasScopeCondition returns a boolean if a field has been set.
func (o *ResourceConnectionProtocolPatchV2) HasScopeCondition() bool {
	if o != nil && !IsNil(o.ScopeCondition) {
		return true
	}

	return false
}

// SetScopeCondition gets a reference to the given ScopeCondition and assigns it to the ScopeCondition field.
func (o *ResourceConnectionProtocolPatchV2) SetScopeCondition(v ScopeCondition) {
	o.ScopeCondition = &v
}

// GetScopes returns the Scopes field value if set, zero value otherwise.
func (o *ResourceConnectionProtocolPatchV2) GetScopes() []string {
	if o == nil || IsNil(o.Scopes) {
		var ret []string
		return ret
	}
	return o.Scopes
}

// GetScopesOk returns a tuple with the Scopes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionProtocolPatchV2) GetScopesOk() ([]string, bool) {
	if o == nil || IsNil(o.Scopes) {
		return nil, false
	}
	return o.Scopes, true
}

// HasScopes returns a boolean if a field has been set.
func (o *ResourceConnectionProtocolPatchV2) HasScopes() bool {
	if o != nil && !IsNil(o.Scopes) {
		return true
	}

	return false
}

// SetScopes gets a reference to the given []string and assigns it to the Scopes field.
func (o *ResourceConnectionProtocolPatchV2) SetScopes(v []string) {
	o.Scopes = v
}

func (o ResourceConnectionProtocolPatchV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionProtocolPatchV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ScopeCondition) {
		toSerialize["scopeCondition"] = o.ScopeCondition
	}
	if !IsNil(o.Scopes) {
		toSerialize["scopes"] = o.Scopes
	}
	return toSerialize, nil
}

type NullableResourceConnectionProtocolPatchV2 struct {
	value *ResourceConnectionProtocolPatchV2
	isSet bool
}

func (v NullableResourceConnectionProtocolPatchV2) Get() *ResourceConnectionProtocolPatchV2 {
	return v.value
}

func (v *NullableResourceConnectionProtocolPatchV2) Set(val *ResourceConnectionProtocolPatchV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionProtocolPatchV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionProtocolPatchV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionProtocolPatchV2(val *ResourceConnectionProtocolPatchV2) *NullableResourceConnectionProtocolPatchV2 {
	return &NullableResourceConnectionProtocolPatchV2{value: val, isSet: true}
}

func (v NullableResourceConnectionProtocolPatchV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionProtocolPatchV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
