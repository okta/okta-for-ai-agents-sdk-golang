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

// checks if the CreateOINMCPServerRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateOINMCPServerRequestV2{}

// CreateOINMCPServerRequestV2 Registers an MCP server from an Okta Integration Network (OIN) catalog entry. The authorization server metadata comes from the catalog entry. `metadata.displayName` and `metadata.description` default to the catalog entry's suggested values, but can be overridden.  When `appName` is `okta_managed_mcp_server`, Okta registers the Okta MCP Server for your org and links the org authorization server (`OKTA_ORG`) as its only authorization server, instead of the catalog entry's authorization servers. Okta turns on cross-app access for it (`protocolConfigurations.identityAssertion.enabled` is `true`).
type CreateOINMCPServerRequestV2 struct {
	// Name of the OIN app that the resource server catalog entry belongs to
	AppName  string                               `json:"appName"`
	Metadata *CreateOINMCPServerMetadataRequestV2 `json:"metadata,omitempty"`
	// Values for the org-configured properties that the OIN catalog entry defines
	OrgConfigPropertyValues []OrgConfigPropertyValueV2 `json:"orgConfigPropertyValues,omitempty"`
	// How the MCP server's metadata is sourced. `OIN` sources the metadata from an OIN catalog entry and skips discovery. Immutable after creation.
	RegistrationType string `json:"registrationType"`
	// ID of the resource server entry in the OIN catalog. Used with `appName` to identify the catalog entry.
	ResourceServerGlobalId string `json:"resourceServerGlobalId"`
}

type _CreateOINMCPServerRequestV2 CreateOINMCPServerRequestV2

// NewCreateOINMCPServerRequestV2 instantiates a new CreateOINMCPServerRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateOINMCPServerRequestV2(appName string, registrationType string, resourceServerGlobalId string) *CreateOINMCPServerRequestV2 {
	this := CreateOINMCPServerRequestV2{}
	this.AppName = appName
	this.RegistrationType = registrationType
	this.ResourceServerGlobalId = resourceServerGlobalId
	return &this
}

// NewCreateOINMCPServerRequestV2WithDefaults instantiates a new CreateOINMCPServerRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateOINMCPServerRequestV2WithDefaults() *CreateOINMCPServerRequestV2 {
	this := CreateOINMCPServerRequestV2{}
	return &this
}

// GetAppName returns the AppName field value
func (o *CreateOINMCPServerRequestV2) GetAppName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AppName
}

// GetAppNameOk returns a tuple with the AppName field value
// and a boolean to check if the value has been set.
func (o *CreateOINMCPServerRequestV2) GetAppNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AppName, true
}

// SetAppName sets field value
func (o *CreateOINMCPServerRequestV2) SetAppName(v string) {
	o.AppName = v
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *CreateOINMCPServerRequestV2) GetMetadata() CreateOINMCPServerMetadataRequestV2 {
	if o == nil || IsNil(o.Metadata) {
		var ret CreateOINMCPServerMetadataRequestV2
		return ret
	}
	return *o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateOINMCPServerRequestV2) GetMetadataOk() (*CreateOINMCPServerMetadataRequestV2, bool) {
	if o == nil || IsNil(o.Metadata) {
		return nil, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *CreateOINMCPServerRequestV2) HasMetadata() bool {
	if o != nil && !IsNil(o.Metadata) {
		return true
	}

	return false
}

// SetMetadata gets a reference to the given CreateOINMCPServerMetadataRequestV2 and assigns it to the Metadata field.
func (o *CreateOINMCPServerRequestV2) SetMetadata(v CreateOINMCPServerMetadataRequestV2) {
	o.Metadata = &v
}

// GetOrgConfigPropertyValues returns the OrgConfigPropertyValues field value if set, zero value otherwise.
func (o *CreateOINMCPServerRequestV2) GetOrgConfigPropertyValues() []OrgConfigPropertyValueV2 {
	if o == nil || IsNil(o.OrgConfigPropertyValues) {
		var ret []OrgConfigPropertyValueV2
		return ret
	}
	return o.OrgConfigPropertyValues
}

// GetOrgConfigPropertyValuesOk returns a tuple with the OrgConfigPropertyValues field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateOINMCPServerRequestV2) GetOrgConfigPropertyValuesOk() ([]OrgConfigPropertyValueV2, bool) {
	if o == nil || IsNil(o.OrgConfigPropertyValues) {
		return nil, false
	}
	return o.OrgConfigPropertyValues, true
}

// HasOrgConfigPropertyValues returns a boolean if a field has been set.
func (o *CreateOINMCPServerRequestV2) HasOrgConfigPropertyValues() bool {
	if o != nil && !IsNil(o.OrgConfigPropertyValues) {
		return true
	}

	return false
}

// SetOrgConfigPropertyValues gets a reference to the given []OrgConfigPropertyValueV2 and assigns it to the OrgConfigPropertyValues field.
func (o *CreateOINMCPServerRequestV2) SetOrgConfigPropertyValues(v []OrgConfigPropertyValueV2) {
	o.OrgConfigPropertyValues = v
}

// GetRegistrationType returns the RegistrationType field value
func (o *CreateOINMCPServerRequestV2) GetRegistrationType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.RegistrationType
}

// GetRegistrationTypeOk returns a tuple with the RegistrationType field value
// and a boolean to check if the value has been set.
func (o *CreateOINMCPServerRequestV2) GetRegistrationTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RegistrationType, true
}

// SetRegistrationType sets field value
func (o *CreateOINMCPServerRequestV2) SetRegistrationType(v string) {
	o.RegistrationType = v
}

// GetResourceServerGlobalId returns the ResourceServerGlobalId field value
func (o *CreateOINMCPServerRequestV2) GetResourceServerGlobalId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceServerGlobalId
}

// GetResourceServerGlobalIdOk returns a tuple with the ResourceServerGlobalId field value
// and a boolean to check if the value has been set.
func (o *CreateOINMCPServerRequestV2) GetResourceServerGlobalIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceServerGlobalId, true
}

// SetResourceServerGlobalId sets field value
func (o *CreateOINMCPServerRequestV2) SetResourceServerGlobalId(v string) {
	o.ResourceServerGlobalId = v
}

func (o CreateOINMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateOINMCPServerRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["appName"] = o.AppName
	if !IsNil(o.Metadata) {
		toSerialize["metadata"] = o.Metadata
	}
	if !IsNil(o.OrgConfigPropertyValues) {
		toSerialize["orgConfigPropertyValues"] = o.OrgConfigPropertyValues
	}
	toSerialize["registrationType"] = o.RegistrationType
	toSerialize["resourceServerGlobalId"] = o.ResourceServerGlobalId
	return toSerialize, nil
}

func (o *CreateOINMCPServerRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"appName",
		"registrationType",
		"resourceServerGlobalId",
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

	varCreateOINMCPServerRequestV2 := _CreateOINMCPServerRequestV2{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varCreateOINMCPServerRequestV2)

	if err != nil {
		return err
	}

	*o = CreateOINMCPServerRequestV2(varCreateOINMCPServerRequestV2)

	return err
}

type NullableCreateOINMCPServerRequestV2 struct {
	value *CreateOINMCPServerRequestV2
	isSet bool
}

func (v NullableCreateOINMCPServerRequestV2) Get() *CreateOINMCPServerRequestV2 {
	return v.value
}

func (v *NullableCreateOINMCPServerRequestV2) Set(val *CreateOINMCPServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateOINMCPServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateOINMCPServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateOINMCPServerRequestV2(val *CreateOINMCPServerRequestV2) *NullableCreateOINMCPServerRequestV2 {
	return &NullableCreateOINMCPServerRequestV2{value: val, isSet: true}
}

func (v NullableCreateOINMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateOINMCPServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
