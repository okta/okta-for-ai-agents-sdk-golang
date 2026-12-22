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

// checks if the ResourceConnectionStsProtocolV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionStsProtocolV2{}

// ResourceConnectionStsProtocolV2 The Okta Security Token Service (STS) vends a credential to the actor. For `SERVICE_ACCOUNT` and `VAULT_SECRET` resources, the resource itself is the credential and `credential` is omitted. For `API_SERVER` and `MCP_SERVER` resources, `credential` is required.
type ResourceConnectionStsProtocolV2 struct {
	Credential   *ResourceConnectionCredentialV2     `json:"credential,omitempty"`
	ProtocolType ResourceConnectionStsProtocolTypeV2 `json:"protocolType"`
}

type _ResourceConnectionStsProtocolV2 ResourceConnectionStsProtocolV2

// NewResourceConnectionStsProtocolV2 instantiates a new ResourceConnectionStsProtocolV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionStsProtocolV2(protocolType ResourceConnectionStsProtocolTypeV2) *ResourceConnectionStsProtocolV2 {
	this := ResourceConnectionStsProtocolV2{}
	this.ProtocolType = protocolType
	return &this
}

// NewResourceConnectionStsProtocolV2WithDefaults instantiates a new ResourceConnectionStsProtocolV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionStsProtocolV2WithDefaults() *ResourceConnectionStsProtocolV2 {
	this := ResourceConnectionStsProtocolV2{}
	return &this
}

// GetCredential returns the Credential field value if set, zero value otherwise.
func (o *ResourceConnectionStsProtocolV2) GetCredential() ResourceConnectionCredentialV2 {
	if o == nil || IsNil(o.Credential) {
		var ret ResourceConnectionCredentialV2
		return ret
	}
	return *o.Credential
}

// GetCredentialOk returns a tuple with the Credential field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionStsProtocolV2) GetCredentialOk() (*ResourceConnectionCredentialV2, bool) {
	if o == nil || IsNil(o.Credential) {
		return nil, false
	}
	return o.Credential, true
}

// HasCredential returns a boolean if a field has been set.
func (o *ResourceConnectionStsProtocolV2) HasCredential() bool {
	if o != nil && !IsNil(o.Credential) {
		return true
	}

	return false
}

// SetCredential gets a reference to the given ResourceConnectionCredentialV2 and assigns it to the Credential field.
func (o *ResourceConnectionStsProtocolV2) SetCredential(v ResourceConnectionCredentialV2) {
	o.Credential = &v
}

// GetProtocolType returns the ProtocolType field value
func (o *ResourceConnectionStsProtocolV2) GetProtocolType() ResourceConnectionStsProtocolTypeV2 {
	if o == nil {
		var ret ResourceConnectionStsProtocolTypeV2
		return ret
	}

	return o.ProtocolType
}

// GetProtocolTypeOk returns a tuple with the ProtocolType field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionStsProtocolV2) GetProtocolTypeOk() (*ResourceConnectionStsProtocolTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProtocolType, true
}

// SetProtocolType sets field value
func (o *ResourceConnectionStsProtocolV2) SetProtocolType(v ResourceConnectionStsProtocolTypeV2) {
	o.ProtocolType = v
}

func (o ResourceConnectionStsProtocolV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionStsProtocolV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Credential) {
		toSerialize["credential"] = o.Credential
	}
	if !IsZero(o.ProtocolType) {
		toSerialize["protocolType"] = o.ProtocolType
	}
	return toSerialize, nil
}

func (o *ResourceConnectionStsProtocolV2) UnmarshalJSON(data []byte) (err error) {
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

	varResourceConnectionStsProtocolV2 := _ResourceConnectionStsProtocolV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varResourceConnectionStsProtocolV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionStsProtocolV2(varResourceConnectionStsProtocolV2)

	return err
}

type NullableResourceConnectionStsProtocolV2 struct {
	value *ResourceConnectionStsProtocolV2
	isSet bool
}

func (v NullableResourceConnectionStsProtocolV2) Get() *ResourceConnectionStsProtocolV2 {
	return v.value
}

func (v *NullableResourceConnectionStsProtocolV2) Set(val *ResourceConnectionStsProtocolV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionStsProtocolV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionStsProtocolV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionStsProtocolV2(val *ResourceConnectionStsProtocolV2) *NullableResourceConnectionStsProtocolV2 {
	return &NullableResourceConnectionStsProtocolV2{value: val, isSet: true}
}

func (v NullableResourceConnectionStsProtocolV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionStsProtocolV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
