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
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the ResourceConnectionIdentityAssertionProtocolV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionIdentityAssertionProtocolV2{}

// ResourceConnectionIdentityAssertionProtocolV2 Okta issues an identity assertion (ID-JAG) for the actor, which the actor redeems at `authorizationServer`. `scopeCondition` and `scopes` are required when you create a connection.
type ResourceConnectionIdentityAssertionProtocolV2 struct {
	// The OAuth client identifier that the actor is registered as at the external authorization server. Written to the `client_id` claim of the issued ID-JAG. Required for an `API_SERVER` resource. Optional for an `MCP_SERVER` resource protected by an external authorization server. Doesn't apply to an Okta custom authorization server, and is rejected with a `400` error for the org authorization server. Can't be updated.
	ClientIdAtResource *string                                           `json:"clientIdAtResource,omitempty"`
	ProtocolType       ResourceConnectionIdentityAssertionProtocolTypeV2 `json:"protocolType"`
	ScopeCondition     *ScopeCondition                                   `json:"scopeCondition,omitempty"`
	// Array of scopes. Required for all `scopeCondition` values.
	Scopes []string `json:"scopes,omitempty"`
}

type _ResourceConnectionIdentityAssertionProtocolV2 ResourceConnectionIdentityAssertionProtocolV2

// NewResourceConnectionIdentityAssertionProtocolV2 instantiates a new ResourceConnectionIdentityAssertionProtocolV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionIdentityAssertionProtocolV2(protocolType ResourceConnectionIdentityAssertionProtocolTypeV2) *ResourceConnectionIdentityAssertionProtocolV2 {
	this := ResourceConnectionIdentityAssertionProtocolV2{}
	this.ProtocolType = protocolType
	return &this
}

// NewResourceConnectionIdentityAssertionProtocolV2WithDefaults instantiates a new ResourceConnectionIdentityAssertionProtocolV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionIdentityAssertionProtocolV2WithDefaults() *ResourceConnectionIdentityAssertionProtocolV2 {
	this := ResourceConnectionIdentityAssertionProtocolV2{}
	return &this
}

// GetClientIdAtResource returns the ClientIdAtResource field value if set, zero value otherwise.
func (o *ResourceConnectionIdentityAssertionProtocolV2) GetClientIdAtResource() string {
	if o == nil || IsNil(o.ClientIdAtResource) {
		var ret string
		return ret
	}
	return *o.ClientIdAtResource
}

// GetClientIdAtResourceOk returns a tuple with the ClientIdAtResource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionIdentityAssertionProtocolV2) GetClientIdAtResourceOk() (*string, bool) {
	if o == nil || IsNil(o.ClientIdAtResource) {
		return nil, false
	}
	return o.ClientIdAtResource, true
}

// HasClientIdAtResource returns a boolean if a field has been set.
func (o *ResourceConnectionIdentityAssertionProtocolV2) HasClientIdAtResource() bool {
	if o != nil && !IsNil(o.ClientIdAtResource) {
		return true
	}

	return false
}

// SetClientIdAtResource gets a reference to the given string and assigns it to the ClientIdAtResource field.
func (o *ResourceConnectionIdentityAssertionProtocolV2) SetClientIdAtResource(v string) {
	o.ClientIdAtResource = &v
}

// GetProtocolType returns the ProtocolType field value
func (o *ResourceConnectionIdentityAssertionProtocolV2) GetProtocolType() ResourceConnectionIdentityAssertionProtocolTypeV2 {
	if o == nil {
		var ret ResourceConnectionIdentityAssertionProtocolTypeV2
		return ret
	}

	return o.ProtocolType
}

// GetProtocolTypeOk returns a tuple with the ProtocolType field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionIdentityAssertionProtocolV2) GetProtocolTypeOk() (*ResourceConnectionIdentityAssertionProtocolTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProtocolType, true
}

// SetProtocolType sets field value
func (o *ResourceConnectionIdentityAssertionProtocolV2) SetProtocolType(v ResourceConnectionIdentityAssertionProtocolTypeV2) {
	o.ProtocolType = v
}

// GetScopeCondition returns the ScopeCondition field value if set, zero value otherwise.
func (o *ResourceConnectionIdentityAssertionProtocolV2) GetScopeCondition() ScopeCondition {
	if o == nil || IsNil(o.ScopeCondition) {
		var ret ScopeCondition
		return ret
	}
	return *o.ScopeCondition
}

// GetScopeConditionOk returns a tuple with the ScopeCondition field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionIdentityAssertionProtocolV2) GetScopeConditionOk() (*ScopeCondition, bool) {
	if o == nil || IsNil(o.ScopeCondition) {
		return nil, false
	}
	return o.ScopeCondition, true
}

// HasScopeCondition returns a boolean if a field has been set.
func (o *ResourceConnectionIdentityAssertionProtocolV2) HasScopeCondition() bool {
	if o != nil && !IsNil(o.ScopeCondition) {
		return true
	}

	return false
}

// SetScopeCondition gets a reference to the given ScopeCondition and assigns it to the ScopeCondition field.
func (o *ResourceConnectionIdentityAssertionProtocolV2) SetScopeCondition(v ScopeCondition) {
	o.ScopeCondition = &v
}

// GetScopes returns the Scopes field value if set, zero value otherwise.
func (o *ResourceConnectionIdentityAssertionProtocolV2) GetScopes() []string {
	if o == nil || IsNil(o.Scopes) {
		var ret []string
		return ret
	}
	return o.Scopes
}

// GetScopesOk returns a tuple with the Scopes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionIdentityAssertionProtocolV2) GetScopesOk() ([]string, bool) {
	if o == nil || IsNil(o.Scopes) {
		return nil, false
	}
	return o.Scopes, true
}

// HasScopes returns a boolean if a field has been set.
func (o *ResourceConnectionIdentityAssertionProtocolV2) HasScopes() bool {
	if o != nil && !IsNil(o.Scopes) {
		return true
	}

	return false
}

// SetScopes gets a reference to the given []string and assigns it to the Scopes field.
func (o *ResourceConnectionIdentityAssertionProtocolV2) SetScopes(v []string) {
	o.Scopes = v
}

func (o ResourceConnectionIdentityAssertionProtocolV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionIdentityAssertionProtocolV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ClientIdAtResource) {
		toSerialize["clientIdAtResource"] = o.ClientIdAtResource
	}
	if !IsZero(o.ProtocolType) {
		toSerialize["protocolType"] = o.ProtocolType
	}
	if !IsNil(o.ScopeCondition) {
		toSerialize["scopeCondition"] = o.ScopeCondition
	}
	if !IsNil(o.Scopes) {
		toSerialize["scopes"] = o.Scopes
	}
	return toSerialize, nil
}

func (o *ResourceConnectionIdentityAssertionProtocolV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"protocolType",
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

	varResourceConnectionIdentityAssertionProtocolV2 := _ResourceConnectionIdentityAssertionProtocolV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varResourceConnectionIdentityAssertionProtocolV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionIdentityAssertionProtocolV2(varResourceConnectionIdentityAssertionProtocolV2)

	return err
}

type NullableResourceConnectionIdentityAssertionProtocolV2 struct {
	value *ResourceConnectionIdentityAssertionProtocolV2
	isSet bool
}

func (v NullableResourceConnectionIdentityAssertionProtocolV2) Get() *ResourceConnectionIdentityAssertionProtocolV2 {
	return v.value
}

func (v *NullableResourceConnectionIdentityAssertionProtocolV2) Set(val *ResourceConnectionIdentityAssertionProtocolV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionIdentityAssertionProtocolV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionIdentityAssertionProtocolV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionIdentityAssertionProtocolV2(val *ResourceConnectionIdentityAssertionProtocolV2) *NullableResourceConnectionIdentityAssertionProtocolV2 {
	return &NullableResourceConnectionIdentityAssertionProtocolV2{value: val, isSet: true}
}

func (v NullableResourceConnectionIdentityAssertionProtocolV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionIdentityAssertionProtocolV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
