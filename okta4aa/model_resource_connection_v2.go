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

// checks if the ResourceConnectionV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionV2{}

// ResourceConnectionV2 A connection that binds an actor (a workload principal) to a resource through a protocol. The connection type is the pair (`protocol.protocolType`, `resource.resourceType`):  | Connection | `protocol.protocolType` | `resource.resourceType` | `authorizationServer` | `resourceIdentifier` | | --- | --- | --- | --- | --- | | Identity assertion to an app instance's API server | `IDENTITY_ASSERTION` | `API_SERVER` | Required (an external authorization server of the API server) | Required | | Identity assertion to a custom authorization server | `IDENTITY_ASSERTION` | Omitted | Required | Read-only. Okta sets it to the default audience of the custom authorization server. | | Identity assertion to an A2A server | `IDENTITY_ASSERTION` | `A2A_SERVER` | Required | Read-only. Okta sets it to the URL of the A2A server. | | Identity assertion to an MCP server | `IDENTITY_ASSERTION` | `MCP_SERVER` | Required | Read-only. Okta sets it to the URL of the MCP server. | | STS service account | `STS` | `SERVICE_ACCOUNT` | Not applicable | Optional. Defaults to `resource.orn`. | | STS vaulted secret | `STS` | `VAULT_SECRET` | Not applicable | Optional. Defaults to `resource.orn`. | | STS access token | `STS` (with `credential`) | `API_SERVER` or `MCP_SERVER` | Not applicable | Required |  Actor rules for `STS` connections: * An `MCP_SERVER` actor can't create or activate an `STS` connection. The request returns a `400` error. It can still read, update, deactivate, and delete its existing `STS` connections. * An `STS` connection to an `MCP_SERVER` resource requires an AI agent or a `VIRTUAL_MCP_SERVER` actor.  Any other combination returns a `400` error.
type ResourceConnectionV2 struct {
	Actor               ResourceConnectionActorV2                `json:"actor"`
	AuthorizationServer *ResourceConnectionAuthorizationServerV2 `json:"authorizationServer,omitempty"`
	// Unique identifier of the resource connection
	Id string `json:"id"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the resource connection
	Orn      string                        `json:"orn"`
	Protocol ResourceConnectionProtocolV2  `json:"protocol"`
	Resource *ResourceConnectionResourceV2 `json:"resource,omitempty"`
	// The resource identifier (audience) used when requesting tokens for the resource. Presence depends on `protocol.protocolType` and `resource.resourceType`:  * Required for `API_SERVER` (`IDENTITY_ASSERTION` or `STS`) and `MCP_SERVER` with `STS` * Optional for `SERVICE_ACCOUNT` and `VAULT_SECRET`. Defaults to `resource.orn`. * Read-only for `A2A_SERVER` and `MCP_SERVER` with `IDENTITY_ASSERTION`. Okta sets it to the URL of the server when the connection is created.   Send it as the `resource` of the token exchange. * Read-only for a custom authorization server connection (no `resource`). Okta sets it to the default audience of the custom authorization server when the connection is created.   Older connections may show a different value. Custom authorization servers don't support resource indicators, so don't send a `resource` in the token exchange.  You can't set a read-only value in a create or update request. If you send it, the request returns a `400` error.
	ResourceIdentifier *string                    `json:"resourceIdentifier,omitempty"`
	Status             ResourceConnectionStatusV2 `json:"status"`
}

type _ResourceConnectionV2 ResourceConnectionV2

// NewResourceConnectionV2 instantiates a new ResourceConnectionV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionV2(actor ResourceConnectionActorV2, id string, orn string, protocol ResourceConnectionProtocolV2, status ResourceConnectionStatusV2) *ResourceConnectionV2 {
	this := ResourceConnectionV2{}
	this.Actor = actor
	this.Id = id
	this.Orn = orn
	this.Protocol = protocol
	this.Status = status
	return &this
}

// NewResourceConnectionV2WithDefaults instantiates a new ResourceConnectionV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionV2WithDefaults() *ResourceConnectionV2 {
	this := ResourceConnectionV2{}
	return &this
}

// GetActor returns the Actor field value
func (o *ResourceConnectionV2) GetActor() ResourceConnectionActorV2 {
	if o == nil {
		var ret ResourceConnectionActorV2
		return ret
	}

	return o.Actor
}

// GetActorOk returns a tuple with the Actor field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionV2) GetActorOk() (*ResourceConnectionActorV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Actor, true
}

// SetActor sets field value
func (o *ResourceConnectionV2) SetActor(v ResourceConnectionActorV2) {
	o.Actor = v
}

// GetAuthorizationServer returns the AuthorizationServer field value if set, zero value otherwise.
func (o *ResourceConnectionV2) GetAuthorizationServer() ResourceConnectionAuthorizationServerV2 {
	if o == nil || IsNil(o.AuthorizationServer) {
		var ret ResourceConnectionAuthorizationServerV2
		return ret
	}
	return *o.AuthorizationServer
}

// GetAuthorizationServerOk returns a tuple with the AuthorizationServer field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionV2) GetAuthorizationServerOk() (*ResourceConnectionAuthorizationServerV2, bool) {
	if o == nil || IsNil(o.AuthorizationServer) {
		return nil, false
	}
	return o.AuthorizationServer, true
}

// HasAuthorizationServer returns a boolean if a field has been set.
func (o *ResourceConnectionV2) HasAuthorizationServer() bool {
	if o != nil && !IsNil(o.AuthorizationServer) {
		return true
	}

	return false
}

// SetAuthorizationServer gets a reference to the given ResourceConnectionAuthorizationServerV2 and assigns it to the AuthorizationServer field.
func (o *ResourceConnectionV2) SetAuthorizationServer(v ResourceConnectionAuthorizationServerV2) {
	o.AuthorizationServer = &v
}

// GetId returns the Id field value
func (o *ResourceConnectionV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *ResourceConnectionV2) SetId(v string) {
	o.Id = v
}

// GetOrn returns the Orn field value
func (o *ResourceConnectionV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceConnectionV2) SetOrn(v string) {
	o.Orn = v
}

// GetProtocol returns the Protocol field value
func (o *ResourceConnectionV2) GetProtocol() ResourceConnectionProtocolV2 {
	if o == nil {
		var ret ResourceConnectionProtocolV2
		return ret
	}

	return o.Protocol
}

// GetProtocolOk returns a tuple with the Protocol field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionV2) GetProtocolOk() (*ResourceConnectionProtocolV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Protocol, true
}

// SetProtocol sets field value
func (o *ResourceConnectionV2) SetProtocol(v ResourceConnectionProtocolV2) {
	o.Protocol = v
}

// GetResource returns the Resource field value if set, zero value otherwise.
func (o *ResourceConnectionV2) GetResource() ResourceConnectionResourceV2 {
	if o == nil || IsNil(o.Resource) {
		var ret ResourceConnectionResourceV2
		return ret
	}
	return *o.Resource
}

// GetResourceOk returns a tuple with the Resource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionV2) GetResourceOk() (*ResourceConnectionResourceV2, bool) {
	if o == nil || IsNil(o.Resource) {
		return nil, false
	}
	return o.Resource, true
}

// HasResource returns a boolean if a field has been set.
func (o *ResourceConnectionV2) HasResource() bool {
	if o != nil && !IsNil(o.Resource) {
		return true
	}

	return false
}

// SetResource gets a reference to the given ResourceConnectionResourceV2 and assigns it to the Resource field.
func (o *ResourceConnectionV2) SetResource(v ResourceConnectionResourceV2) {
	o.Resource = &v
}

// GetResourceIdentifier returns the ResourceIdentifier field value if set, zero value otherwise.
func (o *ResourceConnectionV2) GetResourceIdentifier() string {
	if o == nil || IsNil(o.ResourceIdentifier) {
		var ret string
		return ret
	}
	return *o.ResourceIdentifier
}

// GetResourceIdentifierOk returns a tuple with the ResourceIdentifier field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionV2) GetResourceIdentifierOk() (*string, bool) {
	if o == nil || IsNil(o.ResourceIdentifier) {
		return nil, false
	}
	return o.ResourceIdentifier, true
}

// HasResourceIdentifier returns a boolean if a field has been set.
func (o *ResourceConnectionV2) HasResourceIdentifier() bool {
	if o != nil && !IsNil(o.ResourceIdentifier) {
		return true
	}

	return false
}

// SetResourceIdentifier gets a reference to the given string and assigns it to the ResourceIdentifier field.
func (o *ResourceConnectionV2) SetResourceIdentifier(v string) {
	o.ResourceIdentifier = &v
}

// GetStatus returns the Status field value
func (o *ResourceConnectionV2) GetStatus() ResourceConnectionStatusV2 {
	if o == nil {
		var ret ResourceConnectionStatusV2
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionV2) GetStatusOk() (*ResourceConnectionStatusV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *ResourceConnectionV2) SetStatus(v ResourceConnectionStatusV2) {
	o.Status = v
}

func (o ResourceConnectionV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["actor"] = o.Actor
	if !IsNil(o.AuthorizationServer) {
		toSerialize["authorizationServer"] = o.AuthorizationServer
	}
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsZero(o.Orn) {
		toSerialize["orn"] = o.Orn
	}
	toSerialize["protocol"] = o.Protocol
	if !IsNil(o.Resource) {
		toSerialize["resource"] = o.Resource
	}
	if !IsNil(o.ResourceIdentifier) {
		toSerialize["resourceIdentifier"] = o.ResourceIdentifier
	}
	if !IsZero(o.Status) {
		toSerialize["status"] = o.Status
	}
	return toSerialize, nil
}

func (o *ResourceConnectionV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"actor",
		"id",
		"orn",
		"protocol",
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

	varResourceConnectionV2 := _ResourceConnectionV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varResourceConnectionV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionV2(varResourceConnectionV2)

	return err
}

type NullableResourceConnectionV2 struct {
	value *ResourceConnectionV2
	isSet bool
}

func (v NullableResourceConnectionV2) Get() *ResourceConnectionV2 {
	return v.value
}

func (v *NullableResourceConnectionV2) Set(val *ResourceConnectionV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionV2(val *ResourceConnectionV2) *NullableResourceConnectionV2 {
	return &NullableResourceConnectionV2{value: val, isSet: true}
}

func (v NullableResourceConnectionV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
