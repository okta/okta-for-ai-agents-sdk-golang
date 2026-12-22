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

// checks if the MCPServerClientV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerClientV2{}

// MCPServerClientV2 The MCP server's own OAuth client identity, used when the MCP server acts as a client to a downstream resource.  No client identity exists until the MCP server is explicitly enabled to act as an OAuth client. Enabling it is a deliberate operation. It isn't a side effect of MCP server registration, adding a resource connection, or adding a credential. MCP servers that never call out don't get an OAuth client, and an MCP server has only one client identity.  Use `clientId` to register the MCP server as a client at a third-party downstream authorization server.
type MCPServerClientV2 struct {
	// The OAuth client ID that Okta uses when issuing downstream tokens for this MCP server. It's the same as the MCP server's principal ID.
	ClientId string `json:"clientId"`
	// Number of resource connections defined on the MCP server's client identity
	ConnectionCount *int32 `json:"connectionCount,omitempty"`
	// The OAuth 2.0 grant types that the MCP server's client identity can use at the Okta token endpoint.  Fixed by Okta and not configurable. The client only exchanges a token that it was given for a downstream token. It never performs a browser-based flow. It has no `redirect_uris` and no `response_types`.
	GrantTypes []string `json:"grantTypes,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the MCP server's workload principal.
	Orn string `json:"orn"`
	// Status of the MCP server's client identity
	Status string `json:"status"`
	// The client authentication method that the MCP server uses at the Okta token endpoint.
	TokenEndpointAuthMethod *string `json:"tokenEndpointAuthMethod,omitempty"`
	AdditionalProperties    map[string]interface{}
}

type _MCPServerClientV2 MCPServerClientV2

// NewMCPServerClientV2 instantiates a new MCPServerClientV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerClientV2(clientId string, orn string, status string) *MCPServerClientV2 {
	this := MCPServerClientV2{}
	this.ClientId = clientId
	this.Orn = orn
	this.Status = status
	return &this
}

// NewMCPServerClientV2WithDefaults instantiates a new MCPServerClientV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerClientV2WithDefaults() *MCPServerClientV2 {
	this := MCPServerClientV2{}
	return &this
}

// GetClientId returns the ClientId field value
func (o *MCPServerClientV2) GetClientId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ClientId
}

// GetClientIdOk returns a tuple with the ClientId field value
// and a boolean to check if the value has been set.
func (o *MCPServerClientV2) GetClientIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClientId, true
}

// SetClientId sets field value
func (o *MCPServerClientV2) SetClientId(v string) {
	o.ClientId = v
}

// GetConnectionCount returns the ConnectionCount field value if set, zero value otherwise.
func (o *MCPServerClientV2) GetConnectionCount() int32 {
	if o == nil || IsNil(o.ConnectionCount) {
		var ret int32
		return ret
	}
	return *o.ConnectionCount
}

// GetConnectionCountOk returns a tuple with the ConnectionCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerClientV2) GetConnectionCountOk() (*int32, bool) {
	if o == nil || IsNil(o.ConnectionCount) {
		return nil, false
	}
	return o.ConnectionCount, true
}

// HasConnectionCount returns a boolean if a field has been set.
func (o *MCPServerClientV2) HasConnectionCount() bool {
	if o != nil && !IsNil(o.ConnectionCount) {
		return true
	}

	return false
}

// SetConnectionCount gets a reference to the given int32 and assigns it to the ConnectionCount field.
func (o *MCPServerClientV2) SetConnectionCount(v int32) {
	o.ConnectionCount = &v
}

// GetGrantTypes returns the GrantTypes field value if set, zero value otherwise.
func (o *MCPServerClientV2) GetGrantTypes() []string {
	if o == nil || IsNil(o.GrantTypes) {
		var ret []string
		return ret
	}
	return o.GrantTypes
}

// GetGrantTypesOk returns a tuple with the GrantTypes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerClientV2) GetGrantTypesOk() ([]string, bool) {
	if o == nil || IsNil(o.GrantTypes) {
		return nil, false
	}
	return o.GrantTypes, true
}

// HasGrantTypes returns a boolean if a field has been set.
func (o *MCPServerClientV2) HasGrantTypes() bool {
	if o != nil && !IsNil(o.GrantTypes) {
		return true
	}

	return false
}

// SetGrantTypes gets a reference to the given []string and assigns it to the GrantTypes field.
func (o *MCPServerClientV2) SetGrantTypes(v []string) {
	o.GrantTypes = v
}

// GetOrn returns the Orn field value
func (o *MCPServerClientV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *MCPServerClientV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *MCPServerClientV2) SetOrn(v string) {
	o.Orn = v
}

// GetStatus returns the Status field value
func (o *MCPServerClientV2) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *MCPServerClientV2) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *MCPServerClientV2) SetStatus(v string) {
	o.Status = v
}

// GetTokenEndpointAuthMethod returns the TokenEndpointAuthMethod field value if set, zero value otherwise.
func (o *MCPServerClientV2) GetTokenEndpointAuthMethod() string {
	if o == nil || IsNil(o.TokenEndpointAuthMethod) {
		var ret string
		return ret
	}
	return *o.TokenEndpointAuthMethod
}

// GetTokenEndpointAuthMethodOk returns a tuple with the TokenEndpointAuthMethod field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerClientV2) GetTokenEndpointAuthMethodOk() (*string, bool) {
	if o == nil || IsNil(o.TokenEndpointAuthMethod) {
		return nil, false
	}
	return o.TokenEndpointAuthMethod, true
}

// HasTokenEndpointAuthMethod returns a boolean if a field has been set.
func (o *MCPServerClientV2) HasTokenEndpointAuthMethod() bool {
	if o != nil && !IsNil(o.TokenEndpointAuthMethod) {
		return true
	}

	return false
}

// SetTokenEndpointAuthMethod gets a reference to the given string and assigns it to the TokenEndpointAuthMethod field.
func (o *MCPServerClientV2) SetTokenEndpointAuthMethod(v string) {
	o.TokenEndpointAuthMethod = &v
}

func (o MCPServerClientV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerClientV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.ClientId) {
		toSerialize["clientId"] = o.ClientId
	}
	if !IsNil(o.ConnectionCount) {
		toSerialize["connectionCount"] = o.ConnectionCount
	}
	if !IsNil(o.GrantTypes) {
		toSerialize["grantTypes"] = o.GrantTypes
	}
	if !IsZero(o.Orn) {
		toSerialize["orn"] = o.Orn
	}
	if !IsZero(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !IsNil(o.TokenEndpointAuthMethod) {
		toSerialize["tokenEndpointAuthMethod"] = o.TokenEndpointAuthMethod
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerClientV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"clientId",
		"orn",
		"status",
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

	varMCPServerClientV2 := _MCPServerClientV2{}

	err = json.Unmarshal(data, &varMCPServerClientV2)

	if err != nil {
		return err
	}

	*o = MCPServerClientV2(varMCPServerClientV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "clientId")
		delete(additionalProperties, "connectionCount")
		delete(additionalProperties, "grantTypes")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "status")
		delete(additionalProperties, "tokenEndpointAuthMethod")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerClientV2 struct {
	value *MCPServerClientV2
	isSet bool
}

func (v NullableMCPServerClientV2) Get() *MCPServerClientV2 {
	return v.value
}

func (v *NullableMCPServerClientV2) Set(val *MCPServerClientV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerClientV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerClientV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerClientV2(val *MCPServerClientV2) *NullableMCPServerClientV2 {
	return &NullableMCPServerClientV2{value: val, isSet: true}
}

func (v NullableMCPServerClientV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerClientV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
