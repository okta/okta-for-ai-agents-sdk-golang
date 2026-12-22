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

// checks if the ClientAuthSettingsCreatableV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsCreatableV2{}

// ClientAuthSettingsCreatableV2 Create new client authentication settings
type ClientAuthSettingsCreatableV2 struct {
	AuthorizationServerConfiguration *ClientAuthSettingsAuthorizationServerConfigurationV2 `json:"authorizationServerConfiguration,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of an authorization server associated with the resource. This field is required for resources that may be associated with multiple authorization servers, such as MCP servers.
	AuthorizationServerOrn *string `json:"authorizationServerOrn,omitempty"`
	// A human-readable name for this client authentication settings connection. Once set, the name cannot be cleared or set to null. This is required for MCP server and API server resources.
	Name                     *string                                                `json:"name,omitempty"`
	OauthClientConfiguration *ClientAuthSettingsCreatableV2OauthClientConfiguration `json:"oauthClientConfiguration,omitempty"`
	Protocol                 ClientAuthSettingsProtocol                             `json:"protocol"`
	// The purpose of the client authentication settings. Currently constrained to a single value. This field is immutable and cannot be changed after creation. The chosen purpose determines which `grantTypes` values are valid in `oauthClientConfiguration`. See the `grantTypes` field for allowed combinations.
	Purposes []ClientAuthSettingsPurposeV2 `json:"purposes"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the target entity. This entity both provides authorization server resolution information and represents the consumer of the resultant OAuth tokens. Only entities which support STS connections or agent import may be referenced.
	ResourceOrn          string `json:"resourceOrn"`
	AdditionalProperties map[string]interface{}
}

type _ClientAuthSettingsCreatableV2 ClientAuthSettingsCreatableV2

// NewClientAuthSettingsCreatableV2 instantiates a new ClientAuthSettingsCreatableV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsCreatableV2(protocol ClientAuthSettingsProtocol, purposes []ClientAuthSettingsPurposeV2, resourceOrn string) *ClientAuthSettingsCreatableV2 {
	this := ClientAuthSettingsCreatableV2{}
	this.Protocol = protocol
	this.Purposes = purposes
	this.ResourceOrn = resourceOrn
	return &this
}

// NewClientAuthSettingsCreatableV2WithDefaults instantiates a new ClientAuthSettingsCreatableV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsCreatableV2WithDefaults() *ClientAuthSettingsCreatableV2 {
	this := ClientAuthSettingsCreatableV2{}
	return &this
}

// GetAuthorizationServerConfiguration returns the AuthorizationServerConfiguration field value if set, zero value otherwise.
func (o *ClientAuthSettingsCreatableV2) GetAuthorizationServerConfiguration() ClientAuthSettingsAuthorizationServerConfigurationV2 {
	if o == nil || IsNil(o.AuthorizationServerConfiguration) {
		var ret ClientAuthSettingsAuthorizationServerConfigurationV2
		return ret
	}
	return *o.AuthorizationServerConfiguration
}

// GetAuthorizationServerConfigurationOk returns a tuple with the AuthorizationServerConfiguration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2) GetAuthorizationServerConfigurationOk() (*ClientAuthSettingsAuthorizationServerConfigurationV2, bool) {
	if o == nil || IsNil(o.AuthorizationServerConfiguration) {
		return nil, false
	}
	return o.AuthorizationServerConfiguration, true
}

// HasAuthorizationServerConfiguration returns a boolean if a field has been set.
func (o *ClientAuthSettingsCreatableV2) HasAuthorizationServerConfiguration() bool {
	if o != nil && !IsNil(o.AuthorizationServerConfiguration) {
		return true
	}

	return false
}

// SetAuthorizationServerConfiguration gets a reference to the given ClientAuthSettingsAuthorizationServerConfigurationV2 and assigns it to the AuthorizationServerConfiguration field.
func (o *ClientAuthSettingsCreatableV2) SetAuthorizationServerConfiguration(v ClientAuthSettingsAuthorizationServerConfigurationV2) {
	o.AuthorizationServerConfiguration = &v
}

// GetAuthorizationServerOrn returns the AuthorizationServerOrn field value if set, zero value otherwise.
func (o *ClientAuthSettingsCreatableV2) GetAuthorizationServerOrn() string {
	if o == nil || IsNil(o.AuthorizationServerOrn) {
		var ret string
		return ret
	}
	return *o.AuthorizationServerOrn
}

// GetAuthorizationServerOrnOk returns a tuple with the AuthorizationServerOrn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2) GetAuthorizationServerOrnOk() (*string, bool) {
	if o == nil || IsNil(o.AuthorizationServerOrn) {
		return nil, false
	}
	return o.AuthorizationServerOrn, true
}

// HasAuthorizationServerOrn returns a boolean if a field has been set.
func (o *ClientAuthSettingsCreatableV2) HasAuthorizationServerOrn() bool {
	if o != nil && !IsNil(o.AuthorizationServerOrn) {
		return true
	}

	return false
}

// SetAuthorizationServerOrn gets a reference to the given string and assigns it to the AuthorizationServerOrn field.
func (o *ClientAuthSettingsCreatableV2) SetAuthorizationServerOrn(v string) {
	o.AuthorizationServerOrn = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ClientAuthSettingsCreatableV2) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ClientAuthSettingsCreatableV2) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ClientAuthSettingsCreatableV2) SetName(v string) {
	o.Name = &v
}

// GetOauthClientConfiguration returns the OauthClientConfiguration field value if set, zero value otherwise.
func (o *ClientAuthSettingsCreatableV2) GetOauthClientConfiguration() ClientAuthSettingsCreatableV2OauthClientConfiguration {
	if o == nil || IsNil(o.OauthClientConfiguration) {
		var ret ClientAuthSettingsCreatableV2OauthClientConfiguration
		return ret
	}
	return *o.OauthClientConfiguration
}

// GetOauthClientConfigurationOk returns a tuple with the OauthClientConfiguration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2) GetOauthClientConfigurationOk() (*ClientAuthSettingsCreatableV2OauthClientConfiguration, bool) {
	if o == nil || IsNil(o.OauthClientConfiguration) {
		return nil, false
	}
	return o.OauthClientConfiguration, true
}

// HasOauthClientConfiguration returns a boolean if a field has been set.
func (o *ClientAuthSettingsCreatableV2) HasOauthClientConfiguration() bool {
	if o != nil && !IsNil(o.OauthClientConfiguration) {
		return true
	}

	return false
}

// SetOauthClientConfiguration gets a reference to the given ClientAuthSettingsCreatableV2OauthClientConfiguration and assigns it to the OauthClientConfiguration field.
func (o *ClientAuthSettingsCreatableV2) SetOauthClientConfiguration(v ClientAuthSettingsCreatableV2OauthClientConfiguration) {
	o.OauthClientConfiguration = &v
}

// GetProtocol returns the Protocol field value
func (o *ClientAuthSettingsCreatableV2) GetProtocol() ClientAuthSettingsProtocol {
	if o == nil {
		var ret ClientAuthSettingsProtocol
		return ret
	}

	return o.Protocol
}

// GetProtocolOk returns a tuple with the Protocol field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2) GetProtocolOk() (*ClientAuthSettingsProtocol, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Protocol, true
}

// SetProtocol sets field value
func (o *ClientAuthSettingsCreatableV2) SetProtocol(v ClientAuthSettingsProtocol) {
	o.Protocol = v
}

// GetPurposes returns the Purposes field value
func (o *ClientAuthSettingsCreatableV2) GetPurposes() []ClientAuthSettingsPurposeV2 {
	if o == nil {
		var ret []ClientAuthSettingsPurposeV2
		return ret
	}

	return o.Purposes
}

// GetPurposesOk returns a tuple with the Purposes field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2) GetPurposesOk() ([]ClientAuthSettingsPurposeV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Purposes, true
}

// SetPurposes sets field value
func (o *ClientAuthSettingsCreatableV2) SetPurposes(v []ClientAuthSettingsPurposeV2) {
	o.Purposes = v
}

// GetResourceOrn returns the ResourceOrn field value
func (o *ClientAuthSettingsCreatableV2) GetResourceOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceOrn
}

// GetResourceOrnOk returns a tuple with the ResourceOrn field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsCreatableV2) GetResourceOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceOrn, true
}

// SetResourceOrn sets field value
func (o *ClientAuthSettingsCreatableV2) SetResourceOrn(v string) {
	o.ResourceOrn = v
}

func (o ClientAuthSettingsCreatableV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsCreatableV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AuthorizationServerConfiguration) {
		toSerialize["authorizationServerConfiguration"] = o.AuthorizationServerConfiguration
	}
	if !IsNil(o.AuthorizationServerOrn) {
		toSerialize["authorizationServerOrn"] = o.AuthorizationServerOrn
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !IsNil(o.OauthClientConfiguration) {
		toSerialize["oauthClientConfiguration"] = o.OauthClientConfiguration
	}
	if !IsZero(o.Protocol) {
		toSerialize["protocol"] = o.Protocol
	}
	toSerialize["purposes"] = o.Purposes
	toSerialize["resourceOrn"] = o.ResourceOrn

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ClientAuthSettingsCreatableV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"protocol",
		"purposes",
		"resourceOrn",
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

	varClientAuthSettingsCreatableV2 := _ClientAuthSettingsCreatableV2{}

	err = json.Unmarshal(data, &varClientAuthSettingsCreatableV2)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsCreatableV2(varClientAuthSettingsCreatableV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorizationServerConfiguration")
		delete(additionalProperties, "authorizationServerOrn")
		delete(additionalProperties, "name")
		delete(additionalProperties, "oauthClientConfiguration")
		delete(additionalProperties, "protocol")
		delete(additionalProperties, "purposes")
		delete(additionalProperties, "resourceOrn")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableClientAuthSettingsCreatableV2 struct {
	value *ClientAuthSettingsCreatableV2
	isSet bool
}

func (v NullableClientAuthSettingsCreatableV2) Get() *ClientAuthSettingsCreatableV2 {
	return v.value
}

func (v *NullableClientAuthSettingsCreatableV2) Set(val *ClientAuthSettingsCreatableV2) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsCreatableV2) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsCreatableV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsCreatableV2(val *ClientAuthSettingsCreatableV2) *NullableClientAuthSettingsCreatableV2 {
	return &NullableClientAuthSettingsCreatableV2{value: val, isSet: true}
}

func (v NullableClientAuthSettingsCreatableV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsCreatableV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
