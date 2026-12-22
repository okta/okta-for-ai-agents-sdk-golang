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
	"time"
)

// checks if the MCPServerV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MCPServerV2{}

// MCPServerV2 Model Context Protocol (MCP) server resource
type MCPServerV2 struct {
	// Number of authorization servers linked to this MCP server
	AuthorizationServerCount int32 `json:"authorizationServerCount"`
	// Timestamp when the MCP server was created
	Created time.Time `json:"created"`
	// Unique identifier for the MCP server
	Id string `json:"id"`
	// Timestamp when the MCP server was last updated
	LastUpdated time.Time           `json:"lastUpdated"`
	Metadata    MCPServerMetadataV2 `json:"metadata"`
	// Values for the org-configured properties that the OIN catalog entry defines. Only returned for MCP servers that are registered from an OIN catalog entry.
	OrgConfigPropertyValues []OrgConfigPropertyValueV2 `json:"orgConfigPropertyValues,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the MCP server
	Orn string `json:"orn"`
	// ID of the resource server in the Okta Integration Network (OIN) catalog that the MCP server was registered from. Only returned for MCP servers that are registered from an OIN catalog entry.
	ResourceServerGlobalId *string `json:"resourceServerGlobalId,omitempty"`
	// The URL of the MCP server resource
	ResourceUrl          string                   `json:"resourceUrl"`
	Status               MCPServerStatusV2        `json:"status"`
	Embedded             ResourceServerEmbeddedV2 `json:"_embedded"`
	OauthClient          *MCPServerClientV2       `json:"oauthClient,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _MCPServerV2 MCPServerV2

// NewMCPServerV2 instantiates a new MCPServerV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMCPServerV2(authorizationServerCount int32, created time.Time, id string, lastUpdated time.Time, metadata MCPServerMetadataV2, orn string, resourceUrl string, status MCPServerStatusV2, embedded ResourceServerEmbeddedV2) *MCPServerV2 {
	this := MCPServerV2{}
	this.AuthorizationServerCount = authorizationServerCount
	this.Created = created
	this.Id = id
	this.LastUpdated = lastUpdated
	this.Metadata = metadata
	this.Orn = orn
	this.ResourceUrl = resourceUrl
	this.Status = status
	this.Embedded = embedded
	return &this
}

// NewMCPServerV2WithDefaults instantiates a new MCPServerV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMCPServerV2WithDefaults() *MCPServerV2 {
	this := MCPServerV2{}
	return &this
}

// GetAuthorizationServerCount returns the AuthorizationServerCount field value
func (o *MCPServerV2) GetAuthorizationServerCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.AuthorizationServerCount
}

// GetAuthorizationServerCountOk returns a tuple with the AuthorizationServerCount field value
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetAuthorizationServerCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthorizationServerCount, true
}

// SetAuthorizationServerCount sets field value
func (o *MCPServerV2) SetAuthorizationServerCount(v int32) {
	o.AuthorizationServerCount = v
}

// GetCreated returns the Created field value
func (o *MCPServerV2) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *MCPServerV2) SetCreated(v time.Time) {
	o.Created = v
}

// GetId returns the Id field value
func (o *MCPServerV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *MCPServerV2) SetId(v string) {
	o.Id = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *MCPServerV2) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *MCPServerV2) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetMetadata returns the Metadata field value
func (o *MCPServerV2) GetMetadata() MCPServerMetadataV2 {
	if o == nil {
		var ret MCPServerMetadataV2
		return ret
	}

	return o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetMetadataOk() (*MCPServerMetadataV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Metadata, true
}

// SetMetadata sets field value
func (o *MCPServerV2) SetMetadata(v MCPServerMetadataV2) {
	o.Metadata = v
}

// GetOrgConfigPropertyValues returns the OrgConfigPropertyValues field value if set, zero value otherwise.
func (o *MCPServerV2) GetOrgConfigPropertyValues() []OrgConfigPropertyValueV2 {
	if o == nil || IsNil(o.OrgConfigPropertyValues) {
		var ret []OrgConfigPropertyValueV2
		return ret
	}
	return o.OrgConfigPropertyValues
}

// GetOrgConfigPropertyValuesOk returns a tuple with the OrgConfigPropertyValues field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetOrgConfigPropertyValuesOk() ([]OrgConfigPropertyValueV2, bool) {
	if o == nil || IsNil(o.OrgConfigPropertyValues) {
		return nil, false
	}
	return o.OrgConfigPropertyValues, true
}

// HasOrgConfigPropertyValues returns a boolean if a field has been set.
func (o *MCPServerV2) HasOrgConfigPropertyValues() bool {
	if o != nil && !IsNil(o.OrgConfigPropertyValues) {
		return true
	}

	return false
}

// SetOrgConfigPropertyValues gets a reference to the given []OrgConfigPropertyValueV2 and assigns it to the OrgConfigPropertyValues field.
func (o *MCPServerV2) SetOrgConfigPropertyValues(v []OrgConfigPropertyValueV2) {
	o.OrgConfigPropertyValues = v
}

// GetOrn returns the Orn field value
func (o *MCPServerV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *MCPServerV2) SetOrn(v string) {
	o.Orn = v
}

// GetResourceServerGlobalId returns the ResourceServerGlobalId field value if set, zero value otherwise.
func (o *MCPServerV2) GetResourceServerGlobalId() string {
	if o == nil || IsNil(o.ResourceServerGlobalId) {
		var ret string
		return ret
	}
	return *o.ResourceServerGlobalId
}

// GetResourceServerGlobalIdOk returns a tuple with the ResourceServerGlobalId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetResourceServerGlobalIdOk() (*string, bool) {
	if o == nil || IsNil(o.ResourceServerGlobalId) {
		return nil, false
	}
	return o.ResourceServerGlobalId, true
}

// HasResourceServerGlobalId returns a boolean if a field has been set.
func (o *MCPServerV2) HasResourceServerGlobalId() bool {
	if o != nil && !IsNil(o.ResourceServerGlobalId) {
		return true
	}

	return false
}

// SetResourceServerGlobalId gets a reference to the given string and assigns it to the ResourceServerGlobalId field.
func (o *MCPServerV2) SetResourceServerGlobalId(v string) {
	o.ResourceServerGlobalId = &v
}

// GetResourceUrl returns the ResourceUrl field value
func (o *MCPServerV2) GetResourceUrl() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceUrl
}

// GetResourceUrlOk returns a tuple with the ResourceUrl field value
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetResourceUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceUrl, true
}

// SetResourceUrl sets field value
func (o *MCPServerV2) SetResourceUrl(v string) {
	o.ResourceUrl = v
}

// GetStatus returns the Status field value
func (o *MCPServerV2) GetStatus() MCPServerStatusV2 {
	if o == nil {
		var ret MCPServerStatusV2
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetStatusOk() (*MCPServerStatusV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *MCPServerV2) SetStatus(v MCPServerStatusV2) {
	o.Status = v
}

// GetEmbedded returns the Embedded field value
func (o *MCPServerV2) GetEmbedded() ResourceServerEmbeddedV2 {
	if o == nil {
		var ret ResourceServerEmbeddedV2
		return ret
	}

	return o.Embedded
}

// GetEmbeddedOk returns a tuple with the Embedded field value
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetEmbeddedOk() (*ResourceServerEmbeddedV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Embedded, true
}

// SetEmbedded sets field value
func (o *MCPServerV2) SetEmbedded(v ResourceServerEmbeddedV2) {
	o.Embedded = v
}

// GetOauthClient returns the OauthClient field value if set, zero value otherwise.
func (o *MCPServerV2) GetOauthClient() MCPServerClientV2 {
	if o == nil || IsNil(o.OauthClient) {
		var ret MCPServerClientV2
		return ret
	}
	return *o.OauthClient
}

// GetOauthClientOk returns a tuple with the OauthClient field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MCPServerV2) GetOauthClientOk() (*MCPServerClientV2, bool) {
	if o == nil || IsNil(o.OauthClient) {
		return nil, false
	}
	return o.OauthClient, true
}

// HasOauthClient returns a boolean if a field has been set.
func (o *MCPServerV2) HasOauthClient() bool {
	if o != nil && !IsNil(o.OauthClient) {
		return true
	}

	return false
}

// SetOauthClient gets a reference to the given MCPServerClientV2 and assigns it to the OauthClient field.
func (o *MCPServerV2) SetOauthClient(v MCPServerClientV2) {
	o.OauthClient = &v
}

func (o MCPServerV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o MCPServerV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["authorizationServerCount"] = o.AuthorizationServerCount
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	toSerialize["metadata"] = o.Metadata
	if !IsNil(o.OrgConfigPropertyValues) {
		toSerialize["orgConfigPropertyValues"] = o.OrgConfigPropertyValues
	}
	if !IsZero(o.Orn) {
		toSerialize["orn"] = o.Orn
	}
	if !IsNil(o.ResourceServerGlobalId) {
		toSerialize["resourceServerGlobalId"] = o.ResourceServerGlobalId
	}
	toSerialize["resourceUrl"] = o.ResourceUrl
	if !IsZero(o.Status) {
		toSerialize["status"] = o.Status
	}
	toSerialize["_embedded"] = o.Embedded
	if !IsNil(o.OauthClient) {
		toSerialize["oauthClient"] = o.OauthClient
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *MCPServerV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"authorizationServerCount",
		"created",
		"id",
		"lastUpdated",
		"metadata",
		"orn",
		"resourceUrl",
		"status",
		"_embedded",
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

	varMCPServerV2 := _MCPServerV2{}

	err = json.Unmarshal(data, &varMCPServerV2)

	if err != nil {
		return err
	}

	*o = MCPServerV2(varMCPServerV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorizationServerCount")
		delete(additionalProperties, "created")
		delete(additionalProperties, "id")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "metadata")
		delete(additionalProperties, "orgConfigPropertyValues")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "resourceServerGlobalId")
		delete(additionalProperties, "resourceUrl")
		delete(additionalProperties, "status")
		delete(additionalProperties, "_embedded")
		delete(additionalProperties, "oauthClient")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableMCPServerV2 struct {
	value *MCPServerV2
	isSet bool
}

func (v NullableMCPServerV2) Get() *MCPServerV2 {
	return v.value
}

func (v *NullableMCPServerV2) Set(val *MCPServerV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerV2(val *MCPServerV2) *NullableMCPServerV2 {
	return &NullableMCPServerV2{value: val, isSet: true}
}

func (v NullableMCPServerV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
