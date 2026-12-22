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

// checks if the ApiServerAuthorizationServerLinkV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ApiServerAuthorizationServerLinkV2{}

// ApiServerAuthorizationServerLinkV2 The link between an API server and an authorization server
type ApiServerAuthorizationServerLinkV2 struct {
	AuthorizationServer ResourceServerAuthorizationServerV2 `json:"authorizationServer"`
	// Timestamp when the authorization server was linked to the resource server
	Created time.Time `json:"created"`
	// Timestamp when the link was last updated
	LastUpdated time.Time `json:"lastUpdated"`
	// Identifier of the tenant at the authorization server for the app instance, emitted as the `aud_tenant` claim in the ID-JAG token. Only returned for an API server with an app instance (`metadata.app`), when a tenant is set. Read-only here. Set it when you register or update the app instance with the [Apps API](/secures-ai/openapi/secures-ai-resource-servers/tags/appresourceregistration).
	TenantId             *string `json:"tenantId,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ApiServerAuthorizationServerLinkV2 ApiServerAuthorizationServerLinkV2

// NewApiServerAuthorizationServerLinkV2 instantiates a new ApiServerAuthorizationServerLinkV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApiServerAuthorizationServerLinkV2(authorizationServer ResourceServerAuthorizationServerV2, created time.Time, lastUpdated time.Time) *ApiServerAuthorizationServerLinkV2 {
	this := ApiServerAuthorizationServerLinkV2{}
	this.AuthorizationServer = authorizationServer
	this.Created = created
	this.LastUpdated = lastUpdated
	return &this
}

// NewApiServerAuthorizationServerLinkV2WithDefaults instantiates a new ApiServerAuthorizationServerLinkV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApiServerAuthorizationServerLinkV2WithDefaults() *ApiServerAuthorizationServerLinkV2 {
	this := ApiServerAuthorizationServerLinkV2{}
	return &this
}

// GetAuthorizationServer returns the AuthorizationServer field value
func (o *ApiServerAuthorizationServerLinkV2) GetAuthorizationServer() ResourceServerAuthorizationServerV2 {
	if o == nil {
		var ret ResourceServerAuthorizationServerV2
		return ret
	}

	return o.AuthorizationServer
}

// GetAuthorizationServerOk returns a tuple with the AuthorizationServer field value
// and a boolean to check if the value has been set.
func (o *ApiServerAuthorizationServerLinkV2) GetAuthorizationServerOk() (*ResourceServerAuthorizationServerV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthorizationServer, true
}

// SetAuthorizationServer sets field value
func (o *ApiServerAuthorizationServerLinkV2) SetAuthorizationServer(v ResourceServerAuthorizationServerV2) {
	o.AuthorizationServer = v
}

// GetCreated returns the Created field value
func (o *ApiServerAuthorizationServerLinkV2) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *ApiServerAuthorizationServerLinkV2) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *ApiServerAuthorizationServerLinkV2) SetCreated(v time.Time) {
	o.Created = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *ApiServerAuthorizationServerLinkV2) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *ApiServerAuthorizationServerLinkV2) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *ApiServerAuthorizationServerLinkV2) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetTenantId returns the TenantId field value if set, zero value otherwise.
func (o *ApiServerAuthorizationServerLinkV2) GetTenantId() string {
	if o == nil || IsNil(o.TenantId) {
		var ret string
		return ret
	}
	return *o.TenantId
}

// GetTenantIdOk returns a tuple with the TenantId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiServerAuthorizationServerLinkV2) GetTenantIdOk() (*string, bool) {
	if o == nil || IsNil(o.TenantId) {
		return nil, false
	}
	return o.TenantId, true
}

// HasTenantId returns a boolean if a field has been set.
func (o *ApiServerAuthorizationServerLinkV2) HasTenantId() bool {
	if o != nil && !IsNil(o.TenantId) {
		return true
	}

	return false
}

// SetTenantId gets a reference to the given string and assigns it to the TenantId field.
func (o *ApiServerAuthorizationServerLinkV2) SetTenantId(v string) {
	o.TenantId = &v
}

func (o ApiServerAuthorizationServerLinkV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ApiServerAuthorizationServerLinkV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["authorizationServer"] = o.AuthorizationServer
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	if !IsNil(o.TenantId) {
		toSerialize["tenantId"] = o.TenantId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ApiServerAuthorizationServerLinkV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"authorizationServer",
		"created",
		"lastUpdated",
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

	varApiServerAuthorizationServerLinkV2 := _ApiServerAuthorizationServerLinkV2{}

	err = json.Unmarshal(data, &varApiServerAuthorizationServerLinkV2)

	if err != nil {
		return err
	}

	*o = ApiServerAuthorizationServerLinkV2(varApiServerAuthorizationServerLinkV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorizationServer")
		delete(additionalProperties, "created")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "tenantId")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableApiServerAuthorizationServerLinkV2 struct {
	value *ApiServerAuthorizationServerLinkV2
	isSet bool
}

func (v NullableApiServerAuthorizationServerLinkV2) Get() *ApiServerAuthorizationServerLinkV2 {
	return v.value
}

func (v *NullableApiServerAuthorizationServerLinkV2) Set(val *ApiServerAuthorizationServerLinkV2) {
	v.value = val
	v.isSet = true
}

func (v NullableApiServerAuthorizationServerLinkV2) IsSet() bool {
	return v.isSet
}

func (v *NullableApiServerAuthorizationServerLinkV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableApiServerAuthorizationServerLinkV2(val *ApiServerAuthorizationServerLinkV2) *NullableApiServerAuthorizationServerLinkV2 {
	return &NullableApiServerAuthorizationServerLinkV2{value: val, isSet: true}
}

func (v NullableApiServerAuthorizationServerLinkV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableApiServerAuthorizationServerLinkV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
