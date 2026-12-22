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

// checks if the ResourceConnectionAuthorizationServerV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionAuthorizationServerV2{}

// ResourceConnectionAuthorizationServerV2 The authorization server where the actor redeems the identity assertion. Applies only to `IDENTITY_ASSERTION` connections. Required in the request for every `IDENTITY_ASSERTION` connection: * `API_SERVER`: An external authorization server of the API server * `MCP_SERVER`: An Okta custom authorization server, an external authorization server configured for cross-app access (with `protocol.clientIdAtResource` set), or the org authorization server (`orn:okta:org:{orgId}:authorization_servers:org`) for the Okta MCP Server * `A2A_SERVER` and custom authorization server connections: An Okta custom authorization server
type ResourceConnectionAuthorizationServerV2 struct {
	// Display name of the authorization server. Omitted for an `API_SERVER` connection, because its external authorization server has no name. For an `MCP_SERVER` connection to an external or org authorization server, it's the issuer URL.
	DisplayName *string `json:"displayName,omitempty"`
	// Issuer URL of the authorization server. Derived by Okta and can't be set or updated.
	IssuerUrl *string `json:"issuerUrl,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the authorization server
	Orn                  string                        `json:"orn"`
	Links                *ResourceConnectionWebLinksV2 `json:"_links,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ResourceConnectionAuthorizationServerV2 ResourceConnectionAuthorizationServerV2

// NewResourceConnectionAuthorizationServerV2 instantiates a new ResourceConnectionAuthorizationServerV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionAuthorizationServerV2(orn string) *ResourceConnectionAuthorizationServerV2 {
	this := ResourceConnectionAuthorizationServerV2{}
	this.Orn = orn
	return &this
}

// NewResourceConnectionAuthorizationServerV2WithDefaults instantiates a new ResourceConnectionAuthorizationServerV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionAuthorizationServerV2WithDefaults() *ResourceConnectionAuthorizationServerV2 {
	this := ResourceConnectionAuthorizationServerV2{}
	return &this
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *ResourceConnectionAuthorizationServerV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionAuthorizationServerV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *ResourceConnectionAuthorizationServerV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *ResourceConnectionAuthorizationServerV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetIssuerUrl returns the IssuerUrl field value if set, zero value otherwise.
func (o *ResourceConnectionAuthorizationServerV2) GetIssuerUrl() string {
	if o == nil || IsNil(o.IssuerUrl) {
		var ret string
		return ret
	}
	return *o.IssuerUrl
}

// GetIssuerUrlOk returns a tuple with the IssuerUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionAuthorizationServerV2) GetIssuerUrlOk() (*string, bool) {
	if o == nil || IsNil(o.IssuerUrl) {
		return nil, false
	}
	return o.IssuerUrl, true
}

// HasIssuerUrl returns a boolean if a field has been set.
func (o *ResourceConnectionAuthorizationServerV2) HasIssuerUrl() bool {
	if o != nil && !IsNil(o.IssuerUrl) {
		return true
	}

	return false
}

// SetIssuerUrl gets a reference to the given string and assigns it to the IssuerUrl field.
func (o *ResourceConnectionAuthorizationServerV2) SetIssuerUrl(v string) {
	o.IssuerUrl = &v
}

// GetOrn returns the Orn field value
func (o *ResourceConnectionAuthorizationServerV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceConnectionAuthorizationServerV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceConnectionAuthorizationServerV2) SetOrn(v string) {
	o.Orn = v
}

// GetLinks returns the Links field value if set, zero value otherwise.
func (o *ResourceConnectionAuthorizationServerV2) GetLinks() ResourceConnectionWebLinksV2 {
	if o == nil || IsNil(o.Links) {
		var ret ResourceConnectionWebLinksV2
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionAuthorizationServerV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}
	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *ResourceConnectionAuthorizationServerV2) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given ResourceConnectionWebLinksV2 and assigns it to the Links field.
func (o *ResourceConnectionAuthorizationServerV2) SetLinks(v ResourceConnectionWebLinksV2) {
	o.Links = &v
}

func (o ResourceConnectionAuthorizationServerV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionAuthorizationServerV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}
	if !IsNil(o.IssuerUrl) {
		toSerialize["issuerUrl"] = o.IssuerUrl
	}
	toSerialize["orn"] = o.Orn
	if !IsNil(o.Links) {
		toSerialize["_links"] = o.Links
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceConnectionAuthorizationServerV2) UnmarshalJSON(data []byte) (err error) {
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

	varResourceConnectionAuthorizationServerV2 := _ResourceConnectionAuthorizationServerV2{}

	err = json.Unmarshal(data, &varResourceConnectionAuthorizationServerV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionAuthorizationServerV2(varResourceConnectionAuthorizationServerV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "issuerUrl")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceConnectionAuthorizationServerV2 struct {
	value *ResourceConnectionAuthorizationServerV2
	isSet bool
}

func (v NullableResourceConnectionAuthorizationServerV2) Get() *ResourceConnectionAuthorizationServerV2 {
	return v.value
}

func (v *NullableResourceConnectionAuthorizationServerV2) Set(val *ResourceConnectionAuthorizationServerV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionAuthorizationServerV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionAuthorizationServerV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionAuthorizationServerV2(val *ResourceConnectionAuthorizationServerV2) *NullableResourceConnectionAuthorizationServerV2 {
	return &NullableResourceConnectionAuthorizationServerV2{value: val, isSet: true}
}

func (v NullableResourceConnectionAuthorizationServerV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionAuthorizationServerV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
