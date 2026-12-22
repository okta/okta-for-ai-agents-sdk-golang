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
	"time"
)

// checks if the MCPServerMetadataV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerMetadataV2{}

// MCPServerMetadataV2 Metadata about the MCP server. Includes the admin-editable `displayName` and `description` properties, plus properties that are either auto-detected from the MCP server's `.well-known/oauth-protected-resource` endpoint (for MCP servers registered as `DISCOVERABLE` or `OIN`) or supplied by an admin (for MCP servers registered as `MANUAL`).
type MCPServerMetadataV2 struct {
	// Description of the MCP server
	Description *string `json:"description,omitempty"`
	// Human-readable display name for the MCP server
	DisplayName *string `json:"displayName,omitempty"`
	// Timestamp when the metadata was last detected from the MCP server. Only present when Okta detects the metadata.
	LastRefreshedAt *time.Time `json:"lastRefreshedAt,omitempty"`
	// Canonical resource name of the MCP server as reported by the server itself (auto-detected). This is distinct from the admin-editable `displayName` property.
	ResourceName *string `json:"resourceName,omitempty"`
	// List of OAuth scopes supported by the MCP server. Auto-detected when Okta detects the metadata, or supplied by an admin for manually registered MCP servers.  For the Okta MCP Server, Okta sets these from the Okta MCP Server SKUs that your org has, so they're the scopes you can grant through its org authorization server (`OKTA_ORG`).
	ScopesSupported      []string `json:"scopesSupported,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _MCPServerMetadataV2 MCPServerMetadataV2

// NewMCPServerMetadataV2 instantiates a new MCPServerMetadataV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerMetadataV2() *MCPServerMetadataV2 {
	this := MCPServerMetadataV2{}
	return &this
}

// NewMCPServerMetadataV2WithDefaults instantiates a new MCPServerMetadataV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerMetadataV2WithDefaults() *MCPServerMetadataV2 {
	this := MCPServerMetadataV2{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *MCPServerMetadataV2) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerMetadataV2) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *MCPServerMetadataV2) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *MCPServerMetadataV2) SetDescription(v string) {
	o.Description = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *MCPServerMetadataV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerMetadataV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *MCPServerMetadataV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *MCPServerMetadataV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetLastRefreshedAt returns the LastRefreshedAt field value if set, zero value otherwise.
func (o *MCPServerMetadataV2) GetLastRefreshedAt() time.Time {
	if o == nil || IsNil(o.LastRefreshedAt) {
		var ret time.Time
		return ret
	}
	return *o.LastRefreshedAt
}

// GetLastRefreshedAtOk returns a tuple with the LastRefreshedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerMetadataV2) GetLastRefreshedAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.LastRefreshedAt) {
		return nil, false
	}
	return o.LastRefreshedAt, true
}

// HasLastRefreshedAt returns a boolean if a field has been set.
func (o *MCPServerMetadataV2) HasLastRefreshedAt() bool {
	if o != nil && !IsNil(o.LastRefreshedAt) {
		return true
	}

	return false
}

// SetLastRefreshedAt gets a reference to the given time.Time and assigns it to the LastRefreshedAt field.
func (o *MCPServerMetadataV2) SetLastRefreshedAt(v time.Time) {
	o.LastRefreshedAt = &v
}

// GetResourceName returns the ResourceName field value if set, zero value otherwise.
func (o *MCPServerMetadataV2) GetResourceName() string {
	if o == nil || IsNil(o.ResourceName) {
		var ret string
		return ret
	}
	return *o.ResourceName
}

// GetResourceNameOk returns a tuple with the ResourceName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerMetadataV2) GetResourceNameOk() (*string, bool) {
	if o == nil || IsNil(o.ResourceName) {
		return nil, false
	}
	return o.ResourceName, true
}

// HasResourceName returns a boolean if a field has been set.
func (o *MCPServerMetadataV2) HasResourceName() bool {
	if o != nil && !IsNil(o.ResourceName) {
		return true
	}

	return false
}

// SetResourceName gets a reference to the given string and assigns it to the ResourceName field.
func (o *MCPServerMetadataV2) SetResourceName(v string) {
	o.ResourceName = &v
}

// GetScopesSupported returns the ScopesSupported field value if set, zero value otherwise.
func (o *MCPServerMetadataV2) GetScopesSupported() []string {
	if o == nil || IsNil(o.ScopesSupported) {
		var ret []string
		return ret
	}
	return o.ScopesSupported
}

// GetScopesSupportedOk returns a tuple with the ScopesSupported field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerMetadataV2) GetScopesSupportedOk() ([]string, bool) {
	if o == nil || IsNil(o.ScopesSupported) {
		return nil, false
	}
	return o.ScopesSupported, true
}

// HasScopesSupported returns a boolean if a field has been set.
func (o *MCPServerMetadataV2) HasScopesSupported() bool {
	if o != nil && !IsNil(o.ScopesSupported) {
		return true
	}

	return false
}

// SetScopesSupported gets a reference to the given []string and assigns it to the ScopesSupported field.
func (o *MCPServerMetadataV2) SetScopesSupported(v []string) {
	o.ScopesSupported = v
}

func (o MCPServerMetadataV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerMetadataV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}
	if !IsNil(o.LastRefreshedAt) {
		toSerialize["lastRefreshedAt"] = o.LastRefreshedAt
	}
	if !IsNil(o.ResourceName) {
		toSerialize["resourceName"] = o.ResourceName
	}
	if !IsNil(o.ScopesSupported) {
		toSerialize["scopesSupported"] = o.ScopesSupported
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerMetadataV2) UnmarshalJSON(data []byte) (err error) {
	varMCPServerMetadataV2 := _MCPServerMetadataV2{}

	err = json.Unmarshal(data, &varMCPServerMetadataV2)

	if err != nil {
		return err
	}

	*o = MCPServerMetadataV2(varMCPServerMetadataV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "description")
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "lastRefreshedAt")
		delete(additionalProperties, "resourceName")
		delete(additionalProperties, "scopesSupported")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerMetadataV2 struct {
	value *MCPServerMetadataV2
	isSet bool
}

func (v NullableMCPServerMetadataV2) Get() *MCPServerMetadataV2 {
	return v.value
}

func (v *NullableMCPServerMetadataV2) Set(val *MCPServerMetadataV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerMetadataV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerMetadataV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerMetadataV2(val *MCPServerMetadataV2) *NullableMCPServerMetadataV2 {
	return &NullableMCPServerMetadataV2{value: val, isSet: true}
}

func (v NullableMCPServerMetadataV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerMetadataV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
