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

// checks if the LinkMCPServerAuthorizationServerRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &LinkMCPServerAuthorizationServerRequestV2{}

// LinkMCPServerAuthorizationServerRequestV2 Request to link an existing authorization server to an MCP server
type LinkMCPServerAuthorizationServerRequestV2 struct {
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of an existing Okta custom or external authorization server
	Orn                    string                                                `json:"orn"`
	ProtocolConfigurations *MCPServerAuthorizationServerProtocolConfigurationsV2 `json:"protocolConfigurations,omitempty"`
	AdditionalProperties   map[string]interface{}
}

type _LinkMCPServerAuthorizationServerRequestV2 LinkMCPServerAuthorizationServerRequestV2

// NewLinkMCPServerAuthorizationServerRequestV2 instantiates a new LinkMCPServerAuthorizationServerRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewLinkMCPServerAuthorizationServerRequestV2(orn string) *LinkMCPServerAuthorizationServerRequestV2 {
	this := LinkMCPServerAuthorizationServerRequestV2{}
	this.Orn = orn
	return &this
}

// NewLinkMCPServerAuthorizationServerRequestV2WithDefaults instantiates a new LinkMCPServerAuthorizationServerRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewLinkMCPServerAuthorizationServerRequestV2WithDefaults() *LinkMCPServerAuthorizationServerRequestV2 {
	this := LinkMCPServerAuthorizationServerRequestV2{}
	return &this
}

// GetOrn returns the Orn field value
func (o *LinkMCPServerAuthorizationServerRequestV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *LinkMCPServerAuthorizationServerRequestV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *LinkMCPServerAuthorizationServerRequestV2) SetOrn(v string) {
	o.Orn = v
}

// GetProtocolConfigurations returns the ProtocolConfigurations field value if set, zero value otherwise.
func (o *LinkMCPServerAuthorizationServerRequestV2) GetProtocolConfigurations() MCPServerAuthorizationServerProtocolConfigurationsV2 {
	if o == nil || IsNil(o.ProtocolConfigurations) {
		var ret MCPServerAuthorizationServerProtocolConfigurationsV2
		return ret
	}
	return *o.ProtocolConfigurations
}

// GetProtocolConfigurationsOk returns a tuple with the ProtocolConfigurations field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LinkMCPServerAuthorizationServerRequestV2) GetProtocolConfigurationsOk() (*MCPServerAuthorizationServerProtocolConfigurationsV2, bool) {
	if o == nil || IsNil(o.ProtocolConfigurations) {
		return nil, false
	}
	return o.ProtocolConfigurations, true
}

// HasProtocolConfigurations returns a boolean if a field has been set.
func (o *LinkMCPServerAuthorizationServerRequestV2) HasProtocolConfigurations() bool {
	if o != nil && !IsNil(o.ProtocolConfigurations) {
		return true
	}

	return false
}

// SetProtocolConfigurations gets a reference to the given MCPServerAuthorizationServerProtocolConfigurationsV2 and assigns it to the ProtocolConfigurations field.
func (o *LinkMCPServerAuthorizationServerRequestV2) SetProtocolConfigurations(v MCPServerAuthorizationServerProtocolConfigurationsV2) {
	o.ProtocolConfigurations = &v
}

func (o LinkMCPServerAuthorizationServerRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o LinkMCPServerAuthorizationServerRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["orn"] = o.Orn
	if !IsNil(o.ProtocolConfigurations) {
		toSerialize["protocolConfigurations"] = o.ProtocolConfigurations
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *LinkMCPServerAuthorizationServerRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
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

	varLinkMCPServerAuthorizationServerRequestV2 := _LinkMCPServerAuthorizationServerRequestV2{}

	err = json.Unmarshal(data, &varLinkMCPServerAuthorizationServerRequestV2)

	if err != nil {
		return err
	}

	*o = LinkMCPServerAuthorizationServerRequestV2(varLinkMCPServerAuthorizationServerRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "orn")
		delete(additionalProperties, "protocolConfigurations")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableLinkMCPServerAuthorizationServerRequestV2 struct {
	value *LinkMCPServerAuthorizationServerRequestV2
	isSet bool
}

func (v NullableLinkMCPServerAuthorizationServerRequestV2) Get() *LinkMCPServerAuthorizationServerRequestV2 {
	return v.value
}

func (v *NullableLinkMCPServerAuthorizationServerRequestV2) Set(val *LinkMCPServerAuthorizationServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableLinkMCPServerAuthorizationServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableLinkMCPServerAuthorizationServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableLinkMCPServerAuthorizationServerRequestV2(val *LinkMCPServerAuthorizationServerRequestV2) *NullableLinkMCPServerAuthorizationServerRequestV2 {
	return &NullableLinkMCPServerAuthorizationServerRequestV2{value: val, isSet: true}
}

func (v NullableLinkMCPServerAuthorizationServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableLinkMCPServerAuthorizationServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
