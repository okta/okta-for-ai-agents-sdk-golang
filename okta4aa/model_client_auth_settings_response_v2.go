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
	"time"
)

// checks if the ClientAuthSettingsResponseV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ClientAuthSettingsResponseV2{}

// ClientAuthSettingsResponseV2 Client authentication settings for resource servers
type ClientAuthSettingsResponseV2 struct {
	AuthorizationServerConfiguration *ClientAuthSettingsAuthorizationServerConfigurationV2 `json:"authorizationServerConfiguration,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of an authorization server associated with the resource. This field is required for resources that may be associated with multiple authorization servers, such as MCP servers.
	AuthorizationServerOrn *string `json:"authorizationServerOrn,omitempty"`
	// Timestamp when the client authentication settings were created
	Created time.Time `json:"created"`
	// Unique identifier for the client authentication settings
	Id string `json:"id"`
	// Timestamp when the client authentication settings were last updated
	LastUpdated time.Time `json:"lastUpdated"`
	// A human-readable name for this client authentication settings connection. Once set, the name cannot be cleared or set to null. This is required for MCP server and API server resources.
	Name                     *string                                               `json:"name,omitempty"`
	OauthClientConfiguration *ClientAuthSettingsResponseV2OauthClientConfiguration `json:"oauthClientConfiguration,omitempty"`
	Protocol                 ClientAuthSettingsProtocol                            `json:"protocol"`
	// The purpose of the client authentication settings. Currently constrained to a single value. This field is immutable and cannot be changed after creation. The chosen purpose determines which `grantTypes` values are valid in `oauthClientConfiguration`. See the `grantTypes` field for allowed combinations.
	Purposes []ClientAuthSettingsPurposeV2 `json:"purposes"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the target entity. This entity both provides authorization server resolution information and represents the consumer of the resultant OAuth tokens. Only entities which support STS connections or agent import may be referenced.
	ResourceOrn string `json:"resourceOrn"`
}

type _ClientAuthSettingsResponseV2 ClientAuthSettingsResponseV2

// NewClientAuthSettingsResponseV2 instantiates a new ClientAuthSettingsResponseV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClientAuthSettingsResponseV2(created time.Time, id string, lastUpdated time.Time, protocol ClientAuthSettingsProtocol, purposes []ClientAuthSettingsPurposeV2, resourceOrn string) *ClientAuthSettingsResponseV2 {
	this := ClientAuthSettingsResponseV2{}
	this.Created = created
	this.Id = id
	this.LastUpdated = lastUpdated
	this.Protocol = protocol
	this.Purposes = purposes
	this.ResourceOrn = resourceOrn
	return &this
}

// NewClientAuthSettingsResponseV2WithDefaults instantiates a new ClientAuthSettingsResponseV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClientAuthSettingsResponseV2WithDefaults() *ClientAuthSettingsResponseV2 {
	this := ClientAuthSettingsResponseV2{}
	return &this
}

// GetAuthorizationServerConfiguration returns the AuthorizationServerConfiguration field value if set, zero value otherwise.
func (o *ClientAuthSettingsResponseV2) GetAuthorizationServerConfiguration() ClientAuthSettingsAuthorizationServerConfigurationV2 {
	if o == nil || IsNil(o.AuthorizationServerConfiguration) {
		var ret ClientAuthSettingsAuthorizationServerConfigurationV2
		return ret
	}
	return *o.AuthorizationServerConfiguration
}

// GetAuthorizationServerConfigurationOk returns a tuple with the AuthorizationServerConfiguration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetAuthorizationServerConfigurationOk() (*ClientAuthSettingsAuthorizationServerConfigurationV2, bool) {
	if o == nil || IsNil(o.AuthorizationServerConfiguration) {
		return nil, false
	}
	return o.AuthorizationServerConfiguration, true
}

// HasAuthorizationServerConfiguration returns a boolean if a field has been set.
func (o *ClientAuthSettingsResponseV2) HasAuthorizationServerConfiguration() bool {
	if o != nil && !IsNil(o.AuthorizationServerConfiguration) {
		return true
	}

	return false
}

// SetAuthorizationServerConfiguration gets a reference to the given ClientAuthSettingsAuthorizationServerConfigurationV2 and assigns it to the AuthorizationServerConfiguration field.
func (o *ClientAuthSettingsResponseV2) SetAuthorizationServerConfiguration(v ClientAuthSettingsAuthorizationServerConfigurationV2) {
	o.AuthorizationServerConfiguration = &v
}

// GetAuthorizationServerOrn returns the AuthorizationServerOrn field value if set, zero value otherwise.
func (o *ClientAuthSettingsResponseV2) GetAuthorizationServerOrn() string {
	if o == nil || IsNil(o.AuthorizationServerOrn) {
		var ret string
		return ret
	}
	return *o.AuthorizationServerOrn
}

// GetAuthorizationServerOrnOk returns a tuple with the AuthorizationServerOrn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetAuthorizationServerOrnOk() (*string, bool) {
	if o == nil || IsNil(o.AuthorizationServerOrn) {
		return nil, false
	}
	return o.AuthorizationServerOrn, true
}

// HasAuthorizationServerOrn returns a boolean if a field has been set.
func (o *ClientAuthSettingsResponseV2) HasAuthorizationServerOrn() bool {
	if o != nil && !IsNil(o.AuthorizationServerOrn) {
		return true
	}

	return false
}

// SetAuthorizationServerOrn gets a reference to the given string and assigns it to the AuthorizationServerOrn field.
func (o *ClientAuthSettingsResponseV2) SetAuthorizationServerOrn(v string) {
	o.AuthorizationServerOrn = &v
}

// GetCreated returns the Created field value
func (o *ClientAuthSettingsResponseV2) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *ClientAuthSettingsResponseV2) SetCreated(v time.Time) {
	o.Created = v
}

// GetId returns the Id field value
func (o *ClientAuthSettingsResponseV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *ClientAuthSettingsResponseV2) SetId(v string) {
	o.Id = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *ClientAuthSettingsResponseV2) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *ClientAuthSettingsResponseV2) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ClientAuthSettingsResponseV2) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ClientAuthSettingsResponseV2) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ClientAuthSettingsResponseV2) SetName(v string) {
	o.Name = &v
}

// GetOauthClientConfiguration returns the OauthClientConfiguration field value if set, zero value otherwise.
func (o *ClientAuthSettingsResponseV2) GetOauthClientConfiguration() ClientAuthSettingsResponseV2OauthClientConfiguration {
	if o == nil || IsNil(o.OauthClientConfiguration) {
		var ret ClientAuthSettingsResponseV2OauthClientConfiguration
		return ret
	}
	return *o.OauthClientConfiguration
}

// GetOauthClientConfigurationOk returns a tuple with the OauthClientConfiguration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetOauthClientConfigurationOk() (*ClientAuthSettingsResponseV2OauthClientConfiguration, bool) {
	if o == nil || IsNil(o.OauthClientConfiguration) {
		return nil, false
	}
	return o.OauthClientConfiguration, true
}

// HasOauthClientConfiguration returns a boolean if a field has been set.
func (o *ClientAuthSettingsResponseV2) HasOauthClientConfiguration() bool {
	if o != nil && !IsNil(o.OauthClientConfiguration) {
		return true
	}

	return false
}

// SetOauthClientConfiguration gets a reference to the given ClientAuthSettingsResponseV2OauthClientConfiguration and assigns it to the OauthClientConfiguration field.
func (o *ClientAuthSettingsResponseV2) SetOauthClientConfiguration(v ClientAuthSettingsResponseV2OauthClientConfiguration) {
	o.OauthClientConfiguration = &v
}

// GetProtocol returns the Protocol field value
func (o *ClientAuthSettingsResponseV2) GetProtocol() ClientAuthSettingsProtocol {
	if o == nil {
		var ret ClientAuthSettingsProtocol
		return ret
	}

	return o.Protocol
}

// GetProtocolOk returns a tuple with the Protocol field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetProtocolOk() (*ClientAuthSettingsProtocol, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Protocol, true
}

// SetProtocol sets field value
func (o *ClientAuthSettingsResponseV2) SetProtocol(v ClientAuthSettingsProtocol) {
	o.Protocol = v
}

// GetPurposes returns the Purposes field value
func (o *ClientAuthSettingsResponseV2) GetPurposes() []ClientAuthSettingsPurposeV2 {
	if o == nil {
		var ret []ClientAuthSettingsPurposeV2
		return ret
	}

	return o.Purposes
}

// GetPurposesOk returns a tuple with the Purposes field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetPurposesOk() ([]ClientAuthSettingsPurposeV2, bool) {
	if o == nil {
		return nil, false
	}
	return o.Purposes, true
}

// SetPurposes sets field value
func (o *ClientAuthSettingsResponseV2) SetPurposes(v []ClientAuthSettingsPurposeV2) {
	o.Purposes = v
}

// GetResourceOrn returns the ResourceOrn field value
func (o *ClientAuthSettingsResponseV2) GetResourceOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceOrn
}

// GetResourceOrnOk returns a tuple with the ResourceOrn field value
// and a boolean to check if the value has been set.
func (o *ClientAuthSettingsResponseV2) GetResourceOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceOrn, true
}

// SetResourceOrn sets field value
func (o *ClientAuthSettingsResponseV2) SetResourceOrn(v string) {
	o.ResourceOrn = v
}

func (o ClientAuthSettingsResponseV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ClientAuthSettingsResponseV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.AuthorizationServerConfiguration) {
		toSerialize["authorizationServerConfiguration"] = o.AuthorizationServerConfiguration
	}
	if !IsNil(o.AuthorizationServerOrn) {
		toSerialize["authorizationServerOrn"] = o.AuthorizationServerOrn
	}
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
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
	return toSerialize, nil
}

func (o *ClientAuthSettingsResponseV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"created",
		"id",
		"lastUpdated",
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

	varClientAuthSettingsResponseV2 := _ClientAuthSettingsResponseV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varClientAuthSettingsResponseV2)

	if err != nil {
		return err
	}

	*o = ClientAuthSettingsResponseV2(varClientAuthSettingsResponseV2)

	return err
}

type NullableClientAuthSettingsResponseV2 struct {
	value *ClientAuthSettingsResponseV2
	isSet bool
}

func (v NullableClientAuthSettingsResponseV2) Get() *ClientAuthSettingsResponseV2 {
	return v.value
}

func (v *NullableClientAuthSettingsResponseV2) Set(val *ClientAuthSettingsResponseV2) {
	v.value = val
	v.isSet = true
}

func (v NullableClientAuthSettingsResponseV2) IsSet() bool {
	return v.isSet
}

func (v *NullableClientAuthSettingsResponseV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableClientAuthSettingsResponseV2(val *ClientAuthSettingsResponseV2) *NullableClientAuthSettingsResponseV2 {
	return &NullableClientAuthSettingsResponseV2{value: val, isSet: true}
}

func (v NullableClientAuthSettingsResponseV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableClientAuthSettingsResponseV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
