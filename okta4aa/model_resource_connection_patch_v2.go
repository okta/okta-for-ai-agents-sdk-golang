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
)

// checks if the ResourceConnectionPatchV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionPatchV2{}

// ResourceConnectionPatchV2 A [JSON merge patch](https://www.rfc-editor.org/rfc/rfc7396) for a resource connection. Omitted properties are left unchanged. Nested objects are merged recursively, so `{ \"protocol\": { \"scopeCondition\": \"INCLUDE_ONLY\", \"scopes\": [...] } }` updates only the protocol scope settings.  Only `resourceIdentifier`, `protocol.scopeCondition`, and `protocol.scopes` can be updated. To change the actor, resource, or protocol type, create a new connection.
type ResourceConnectionPatchV2 struct {
	Protocol *ResourceConnectionProtocolPatchV2 `json:"protocol,omitempty"`
	// The resource identifier used when requesting tokens. For `SERVICE_ACCOUNT` and `VAULT_SECRET`, set to `null` to reset it to `resource.orn`. For `API_SERVER` (any protocol) and `MCP_SERVER` with `STS`, the value can't be `null`. For `A2A_SERVER`, `MCP_SERVER` with `IDENTITY_ASSERTION`, and custom authorization server connections, the value is read-only. If you send it, including `null`, the request returns a `400` error.
	ResourceIdentifier NullableString `json:"resourceIdentifier,omitempty"`
}

// NewResourceConnectionPatchV2 instantiates a new ResourceConnectionPatchV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionPatchV2() *ResourceConnectionPatchV2 {
	this := ResourceConnectionPatchV2{}
	return &this
}

// NewResourceConnectionPatchV2WithDefaults instantiates a new ResourceConnectionPatchV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionPatchV2WithDefaults() *ResourceConnectionPatchV2 {
	this := ResourceConnectionPatchV2{}
	return &this
}

// GetProtocol returns the Protocol field value if set, zero value otherwise.
func (o *ResourceConnectionPatchV2) GetProtocol() ResourceConnectionProtocolPatchV2 {
	if o == nil || IsNil(o.Protocol) {
		var ret ResourceConnectionProtocolPatchV2
		return ret
	}
	return *o.Protocol
}

// GetProtocolOk returns a tuple with the Protocol field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionPatchV2) GetProtocolOk() (*ResourceConnectionProtocolPatchV2, bool) {
	if o == nil || IsNil(o.Protocol) {
		return nil, false
	}
	return o.Protocol, true
}

// HasProtocol returns a boolean if a field has been set.
func (o *ResourceConnectionPatchV2) HasProtocol() bool {
	if o != nil && !IsNil(o.Protocol) {
		return true
	}

	return false
}

// SetProtocol gets a reference to the given ResourceConnectionProtocolPatchV2 and assigns it to the Protocol field.
func (o *ResourceConnectionPatchV2) SetProtocol(v ResourceConnectionProtocolPatchV2) {
	o.Protocol = &v
}

// GetResourceIdentifier returns the ResourceIdentifier field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ResourceConnectionPatchV2) GetResourceIdentifier() string {
	if o == nil || IsNil(o.ResourceIdentifier.Get()) {
		var ret string
		return ret
	}
	return *o.ResourceIdentifier.Get()
}

// GetResourceIdentifierOk returns a tuple with the ResourceIdentifier field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ResourceConnectionPatchV2) GetResourceIdentifierOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ResourceIdentifier.Get(), o.ResourceIdentifier.IsSet()
}

// HasResourceIdentifier returns a boolean if a field has been set.
func (o *ResourceConnectionPatchV2) HasResourceIdentifier() bool {
	if o != nil && o.ResourceIdentifier.IsSet() {
		return true
	}

	return false
}

// SetResourceIdentifier gets a reference to the given NullableString and assigns it to the ResourceIdentifier field.
func (o *ResourceConnectionPatchV2) SetResourceIdentifier(v string) {
	o.ResourceIdentifier.Set(&v)
}

// SetResourceIdentifierNil sets the value for ResourceIdentifier to be an explicit nil
func (o *ResourceConnectionPatchV2) SetResourceIdentifierNil() {
	o.ResourceIdentifier.Set(nil)
}

// UnsetResourceIdentifier ensures that no value is present for ResourceIdentifier, not even an explicit nil
func (o *ResourceConnectionPatchV2) UnsetResourceIdentifier() {
	o.ResourceIdentifier.Unset()
}

func (o ResourceConnectionPatchV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionPatchV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Protocol) {
		toSerialize["protocol"] = o.Protocol
	}
	if o.ResourceIdentifier.IsSet() {
		toSerialize["resourceIdentifier"] = o.ResourceIdentifier.Get()
	}
	return toSerialize, nil
}

type NullableResourceConnectionPatchV2 struct {
	value *ResourceConnectionPatchV2
	isSet bool
}

func (v NullableResourceConnectionPatchV2) Get() *ResourceConnectionPatchV2 {
	return v.value
}

func (v *NullableResourceConnectionPatchV2) Set(val *ResourceConnectionPatchV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionPatchV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionPatchV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionPatchV2(val *ResourceConnectionPatchV2) *NullableResourceConnectionPatchV2 {
	return &NullableResourceConnectionPatchV2{value: val, isSet: true}
}

func (v NullableResourceConnectionPatchV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionPatchV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
