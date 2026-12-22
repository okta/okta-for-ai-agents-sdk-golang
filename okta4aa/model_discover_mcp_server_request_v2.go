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

// checks if the DiscoverMCPServerRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DiscoverMCPServerRequestV2{}

// DiscoverMCPServerRequestV2 Request to start tool discovery. `credential.authType` selects the flow: `BROKERED_CONSENT` to use an OAuth client Okta has registered at the resource server's authorization server, `IDENTITY_ASSERTION` for cross-app access (XAA).
type DiscoverMCPServerRequestV2 struct {
	Credential           MCPServerDiscoveryCredentialInputV2 `json:"credential"`
	AdditionalProperties map[string]interface{}
}

type _DiscoverMCPServerRequestV2 DiscoverMCPServerRequestV2

// NewDiscoverMCPServerRequestV2 instantiates a new DiscoverMCPServerRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDiscoverMCPServerRequestV2(credential MCPServerDiscoveryCredentialInputV2) *DiscoverMCPServerRequestV2 {
	this := DiscoverMCPServerRequestV2{}
	this.Credential = credential
	return &this
}

// NewDiscoverMCPServerRequestV2WithDefaults instantiates a new DiscoverMCPServerRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDiscoverMCPServerRequestV2WithDefaults() *DiscoverMCPServerRequestV2 {
	this := DiscoverMCPServerRequestV2{}
	return &this
}

// GetCredential returns the Credential field value
func (o *DiscoverMCPServerRequestV2) GetCredential() MCPServerDiscoveryCredentialInputV2 {
	if o == nil {
		var ret MCPServerDiscoveryCredentialInputV2
		return ret
	}

	return o.Credential
}

// GetCredentialOk returns a tuple with the Credential field value
// and a boolean to check if the value has been set.
func (o *DiscoverMCPServerRequestV2) GetCredentialOk() (*MCPServerDiscoveryCredentialInputV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Credential, true
}

// SetCredential sets field value
func (o *DiscoverMCPServerRequestV2) SetCredential(v MCPServerDiscoveryCredentialInputV2) {
	o.Credential = v
}

func (o DiscoverMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o DiscoverMCPServerRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["credential"] = o.Credential

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *DiscoverMCPServerRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"credential",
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

	varDiscoverMCPServerRequestV2 := _DiscoverMCPServerRequestV2{}

	err = json.Unmarshal(data, &varDiscoverMCPServerRequestV2)

	if err != nil {
		return err
	}

	*o = DiscoverMCPServerRequestV2(varDiscoverMCPServerRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "credential")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableDiscoverMCPServerRequestV2 struct {
	value *DiscoverMCPServerRequestV2
	isSet bool
}

func (v NullableDiscoverMCPServerRequestV2) Get() *DiscoverMCPServerRequestV2 {
	return v.value
}

func (v *NullableDiscoverMCPServerRequestV2) Set(val *DiscoverMCPServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDiscoverMCPServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDiscoverMCPServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDiscoverMCPServerRequestV2(val *DiscoverMCPServerRequestV2) *NullableDiscoverMCPServerRequestV2 {
	return &NullableDiscoverMCPServerRequestV2{value: val, isSet: true}
}

func (v NullableDiscoverMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDiscoverMCPServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
