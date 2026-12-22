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

// checks if the ResourceConnectionCredentialV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionCredentialV2{}

// ResourceConnectionCredentialV2 The credential that the STS uses to obtain a token for the resource. `orn` references client auth settings: * For an `MCP_SERVER` resource, or an `API_SERVER` resource that isn't registered for an app instance: the client auth settings of the resource * For an `API_SERVER` resource that's registered for an app instance: the client auth settings of the app instance. The response returns the app instance in `resource.appInstance`.
type ResourceConnectionCredentialV2 struct {
	CredentialType ResourceConnectionCredentialTypeV2 `json:"credentialType"`
	// Display name of the credential
	DisplayName *string `json:"displayName,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the client authentication settings
	Orn string `json:"orn"`
	// The OAuth scopes configured on the client auth settings that back this credential. Derived by Okta and returned only in responses. Omitted when no scopes are set. This isn't `protocol.scopes`, which applies only to `IDENTITY_ASSERTION` connections.
	Scopes               []string `json:"scopes,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ResourceConnectionCredentialV2 ResourceConnectionCredentialV2

// NewResourceConnectionCredentialV2 instantiates a new ResourceConnectionCredentialV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionCredentialV2(credentialType ResourceConnectionCredentialTypeV2, orn string) *ResourceConnectionCredentialV2 {
	this := ResourceConnectionCredentialV2{}
	this.CredentialType = credentialType
	this.Orn = orn
	return &this
}

// NewResourceConnectionCredentialV2WithDefaults instantiates a new ResourceConnectionCredentialV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionCredentialV2WithDefaults() *ResourceConnectionCredentialV2 {
	this := ResourceConnectionCredentialV2{}
	return &this
}

// GetCredentialType returns the CredentialType field value
func (o *ResourceConnectionCredentialV2) GetCredentialType() ResourceConnectionCredentialTypeV2 {
	if o == nil {
		var ret ResourceConnectionCredentialTypeV2
		return ret
	}

	return o.CredentialType
}

// GetCredentialTypeOk returns a tuple with the CredentialType field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionCredentialV2) GetCredentialTypeOk() (*ResourceConnectionCredentialTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CredentialType, true
}

// SetCredentialType sets field value
func (o *ResourceConnectionCredentialV2) SetCredentialType(v ResourceConnectionCredentialTypeV2) {
	o.CredentialType = v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ResourceConnectionCredentialV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionCredentialV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ResourceConnectionCredentialV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ResourceConnectionCredentialV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetOrn returns the Orn field value
func (o *ResourceConnectionCredentialV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionCredentialV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceConnectionCredentialV2) SetOrn(v string) {
	o.Orn = v
}

// GetScopes returns the Scopes field value if set, zero value otherwise.
func (o *ResourceConnectionCredentialV2) GetScopes() []string {
	if o == nil || IsNil(o.Scopes) {
		var ret []string
		return ret
	}
	return o.Scopes
}

// GetScopesOk returns a tuple with the Scopes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionCredentialV2) GetScopesOk() ([]string, bool) {
	if o == nil || IsNil(o.Scopes) {
		return nil, false
	}
	return o.Scopes, true
}

// HasScopes returns a boolean if a field has been set.
func (o *ResourceConnectionCredentialV2) HasScopes() bool {
	if o != nil && !IsNil(o.Scopes) {
		return true
	}

	return false
}

// SetScopes gets a reference to the given []string and assigns it to the Scopes field.
func (o *ResourceConnectionCredentialV2) SetScopes(v []string) {
	o.Scopes = v
}

func (o ResourceConnectionCredentialV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionCredentialV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.CredentialType) {
		toSerialize["credentialType"] = o.CredentialType
	}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}
	toSerialize["orn"] = o.Orn
	if !IsNil(o.Scopes) {
		toSerialize["scopes"] = o.Scopes
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceConnectionCredentialV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"credentialType",
		"orn",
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

	varResourceConnectionCredentialV2 := _ResourceConnectionCredentialV2{}

	err = json.Unmarshal(data, &varResourceConnectionCredentialV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionCredentialV2(varResourceConnectionCredentialV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "credentialType")
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "scopes")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceConnectionCredentialV2 struct {
	value *ResourceConnectionCredentialV2
	isSet bool
}

func (v NullableResourceConnectionCredentialV2) Get() *ResourceConnectionCredentialV2 {
	return v.value
}

func (v *NullableResourceConnectionCredentialV2) Set(val *ResourceConnectionCredentialV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionCredentialV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionCredentialV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionCredentialV2(val *ResourceConnectionCredentialV2) *NullableResourceConnectionCredentialV2 {
	return &NullableResourceConnectionCredentialV2{value: val, isSet: true}
}

func (v NullableResourceConnectionCredentialV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionCredentialV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
