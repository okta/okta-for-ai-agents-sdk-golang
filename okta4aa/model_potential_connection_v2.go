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

// checks if the PotentialConnectionV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PotentialConnectionV2{}

// PotentialConnectionV2 A candidate connection: one row per (`resource`, `protocol`) pair, using the same property names as the create request. A row isn't a complete create request: * Forward queries (by `actor.wlpId`) return `resource` but omit `actor`. Add `actor.wlpId` from the query before you create the connection. * Reverse queries (by `resource.orn`) return `actor` but omit `resource`. Add `resource` (the queried `resource.orn` and its `resourceType`) before you create the connection. * App instance queries (by `resource.appInstance.orn`) return `resource`. They also return `actor`, unless the query has `actor.wlpId`. * For `IDENTITY_ASSERTION` rows, also add `protocol.scopeCondition` and `protocol.scopes`. Take the `protocol.scopes` values from `scopesSupported` when the row has it.
type PotentialConnectionV2 struct {
	Actor               *ResourceConnectionActorV2               `json:"actor,omitempty"`
	AuthorizationServer *ResourceConnectionAuthorizationServerV2 `json:"authorizationServer,omitempty"`
	Protocol            ResourceConnectionProtocolV2             `json:"protocol"`
	Resource            *ResourceConnectionResourceV2            `json:"resource,omitempty"`
	// The resource identifier (audience) used when requesting tokens for the resource. Presence depends on `protocol.protocolType` and `resource.resourceType`:  * Required for `API_SERVER` (`IDENTITY_ASSERTION` or `STS`) and `MCP_SERVER` with `STS` * Optional for `SERVICE_ACCOUNT` and `VAULT_SECRET`. Defaults to `resource.orn`. * Read-only for `A2A_SERVER` and `MCP_SERVER` with `IDENTITY_ASSERTION`. Okta sets it to the URL of the server when the connection is created.   Send it as the `resource` of the token exchange. * Read-only for a custom authorization server connection (no `resource`). Okta sets it to the default audience of the custom authorization server when the connection is created.   Older connections may show a different value. Custom authorization servers don't support resource indicators, so don't send a `resource` in the token exchange.  You can't set a read-only value in a create or update request. If you send it, the request returns a `400` error.
	ResourceIdentifier *string `json:"resourceIdentifier,omitempty"`
	// Scopes that the resource declares. Use these values for `protocol.scopes` when you create the connection. Returned only for `IDENTITY_ASSERTION` rows with one of these resources, when the resource declares scopes: * `API_SERVER`: The scopes configured on the API server * `MCP_SERVER`: The scopes from the MCP server's catalog entry. If the catalog entry declares none, these are the scopes that Okta detected from the MCP server's protected resource metadata
	ScopesSupported []string `json:"scopesSupported,omitempty"`
}

type _PotentialConnectionV2 PotentialConnectionV2

// NewPotentialConnectionV2 instantiates a new PotentialConnectionV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPotentialConnectionV2(protocol ResourceConnectionProtocolV2) *PotentialConnectionV2 {
	this := PotentialConnectionV2{}
	this.Protocol = protocol
	return &this
}

// NewPotentialConnectionV2WithDefaults instantiates a new PotentialConnectionV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPotentialConnectionV2WithDefaults() *PotentialConnectionV2 {
	this := PotentialConnectionV2{}
	return &this
}

// GetActor returns the Actor field value if set, zero value otherwise.
func (o *PotentialConnectionV2) GetActor() ResourceConnectionActorV2 {
	if o == nil || IsNil(o.Actor) {
		var ret ResourceConnectionActorV2
		return ret
	}
	return *o.Actor
}

// GetActorOk returns a tuple with the Actor field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PotentialConnectionV2) GetActorOk() (*ResourceConnectionActorV2, bool) {
	if o == nil || IsNil(o.Actor) {
		return nil, false
	}
	return o.Actor, true
}

// HasActor returns a boolean if a field has been set.
func (o *PotentialConnectionV2) HasActor() bool {
	if o != nil && !IsNil(o.Actor) {
		return true
	}

	return false
}

// SetActor gets a reference to the given ResourceConnectionActorV2 and assigns it to the Actor field.
func (o *PotentialConnectionV2) SetActor(v ResourceConnectionActorV2) {
	o.Actor = &v
}

// GetAuthorizationServer returns the AuthorizationServer field value if set, zero value otherwise.
func (o *PotentialConnectionV2) GetAuthorizationServer() ResourceConnectionAuthorizationServerV2 {
	if o == nil || IsNil(o.AuthorizationServer) {
		var ret ResourceConnectionAuthorizationServerV2
		return ret
	}
	return *o.AuthorizationServer
}

// GetAuthorizationServerOk returns a tuple with the AuthorizationServer field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PotentialConnectionV2) GetAuthorizationServerOk() (*ResourceConnectionAuthorizationServerV2, bool) {
	if o == nil || IsNil(o.AuthorizationServer) {
		return nil, false
	}
	return o.AuthorizationServer, true
}

// HasAuthorizationServer returns a boolean if a field has been set.
func (o *PotentialConnectionV2) HasAuthorizationServer() bool {
	if o != nil && !IsNil(o.AuthorizationServer) {
		return true
	}

	return false
}

// SetAuthorizationServer gets a reference to the given ResourceConnectionAuthorizationServerV2 and assigns it to the AuthorizationServer field.
func (o *PotentialConnectionV2) SetAuthorizationServer(v ResourceConnectionAuthorizationServerV2) {
	o.AuthorizationServer = &v
}

// GetProtocol returns the Protocol field value
func (o *PotentialConnectionV2) GetProtocol() ResourceConnectionProtocolV2 {
	if o == nil {
		var ret ResourceConnectionProtocolV2
		return ret
	}

	return o.Protocol
}

// GetProtocolOk returns a tuple with the Protocol field value
// and a boolean to check if the value has been set.
func (o *PotentialConnectionV2) GetProtocolOk() (*ResourceConnectionProtocolV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Protocol, true
}

// SetProtocol sets field value
func (o *PotentialConnectionV2) SetProtocol(v ResourceConnectionProtocolV2) {
	o.Protocol = v
}

// GetResource returns the Resource field value if set, zero value otherwise.
func (o *PotentialConnectionV2) GetResource() ResourceConnectionResourceV2 {
	if o == nil || IsNil(o.Resource) {
		var ret ResourceConnectionResourceV2
		return ret
	}
	return *o.Resource
}

// GetResourceOk returns a tuple with the Resource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PotentialConnectionV2) GetResourceOk() (*ResourceConnectionResourceV2, bool) {
	if o == nil || IsNil(o.Resource) {
		return nil, false
	}
	return o.Resource, true
}

// HasResource returns a boolean if a field has been set.
func (o *PotentialConnectionV2) HasResource() bool {
	if o != nil && !IsNil(o.Resource) {
		return true
	}

	return false
}

// SetResource gets a reference to the given ResourceConnectionResourceV2 and assigns it to the Resource field.
func (o *PotentialConnectionV2) SetResource(v ResourceConnectionResourceV2) {
	o.Resource = &v
}

// GetResourceIdentifier returns the ResourceIdentifier field value if set, zero value otherwise.
func (o *PotentialConnectionV2) GetResourceIdentifier() string {
	if o == nil || IsNil(o.ResourceIdentifier) {
		var ret string
		return ret
	}
	return *o.ResourceIdentifier
}

// GetResourceIdentifierOk returns a tuple with the ResourceIdentifier field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PotentialConnectionV2) GetResourceIdentifierOk() (*string, bool) {
	if o == nil || IsNil(o.ResourceIdentifier) {
		return nil, false
	}
	return o.ResourceIdentifier, true
}

// HasResourceIdentifier returns a boolean if a field has been set.
func (o *PotentialConnectionV2) HasResourceIdentifier() bool {
	if o != nil && !IsNil(o.ResourceIdentifier) {
		return true
	}

	return false
}

// SetResourceIdentifier gets a reference to the given string and assigns it to the ResourceIdentifier field.
func (o *PotentialConnectionV2) SetResourceIdentifier(v string) {
	o.ResourceIdentifier = &v
}

// GetScopesSupported returns the ScopesSupported field value if set, zero value otherwise.
func (o *PotentialConnectionV2) GetScopesSupported() []string {
	if o == nil || IsNil(o.ScopesSupported) {
		var ret []string
		return ret
	}
	return o.ScopesSupported
}

// GetScopesSupportedOk returns a tuple with the ScopesSupported field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PotentialConnectionV2) GetScopesSupportedOk() ([]string, bool) {
	if o == nil || IsNil(o.ScopesSupported) {
		return nil, false
	}
	return o.ScopesSupported, true
}

// HasScopesSupported returns a boolean if a field has been set.
func (o *PotentialConnectionV2) HasScopesSupported() bool {
	if o != nil && !IsNil(o.ScopesSupported) {
		return true
	}

	return false
}

// SetScopesSupported gets a reference to the given []string and assigns it to the ScopesSupported field.
func (o *PotentialConnectionV2) SetScopesSupported(v []string) {
	o.ScopesSupported = v
}

func (o PotentialConnectionV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PotentialConnectionV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Actor) {
		toSerialize["actor"] = o.Actor
	}
	if !IsNil(o.AuthorizationServer) {
		toSerialize["authorizationServer"] = o.AuthorizationServer
	}
	toSerialize["protocol"] = o.Protocol
	if !IsNil(o.Resource) {
		toSerialize["resource"] = o.Resource
	}
	if !IsNil(o.ResourceIdentifier) {
		toSerialize["resourceIdentifier"] = o.ResourceIdentifier
	}
	if !IsNil(o.ScopesSupported) {
		toSerialize["scopesSupported"] = o.ScopesSupported
	}
	return toSerialize, nil
}

func (o *PotentialConnectionV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"protocol",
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

	varPotentialConnectionV2 := _PotentialConnectionV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varPotentialConnectionV2)

	if err != nil {
		return err
	}

	*o = PotentialConnectionV2(varPotentialConnectionV2)

	return err
}

type NullablePotentialConnectionV2 struct {
	value *PotentialConnectionV2
	isSet bool
}

func (v NullablePotentialConnectionV2) Get() *PotentialConnectionV2 {
	return v.value
}

func (v *NullablePotentialConnectionV2) Set(val *PotentialConnectionV2) {
	v.value = val
	v.isSet = true
}

func (v NullablePotentialConnectionV2) IsSet() bool {
	return v.isSet
}

func (v *NullablePotentialConnectionV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePotentialConnectionV2(val *PotentialConnectionV2) *NullablePotentialConnectionV2 {
	return &NullablePotentialConnectionV2{value: val, isSet: true}
}

func (v NullablePotentialConnectionV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePotentialConnectionV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
