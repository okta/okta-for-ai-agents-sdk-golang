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

// checks if the ResourceServerAuthorizationServerLinkV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceServerAuthorizationServerLinkV2{}

// ResourceServerAuthorizationServerLinkV2 The link between a resource server and an authorization server. The linked authorization server is embedded in `authorizationServer`. The top-level `created` and `lastUpdated` describe the link, not the authorization server.
type ResourceServerAuthorizationServerLinkV2 struct {
	AuthorizationServer ResourceServerAuthorizationServerV2 `json:"authorizationServer"`
	// Timestamp when the authorization server was linked to the resource server
	Created time.Time `json:"created"`
	// Timestamp when the link was last updated
	LastUpdated          time.Time `json:"lastUpdated"`
	AdditionalProperties map[string]interface{}
}

type _ResourceServerAuthorizationServerLinkV2 ResourceServerAuthorizationServerLinkV2

// NewResourceServerAuthorizationServerLinkV2 instantiates a new ResourceServerAuthorizationServerLinkV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceServerAuthorizationServerLinkV2(authorizationServer ResourceServerAuthorizationServerV2, created time.Time, lastUpdated time.Time) *ResourceServerAuthorizationServerLinkV2 {
	this := ResourceServerAuthorizationServerLinkV2{}
	this.AuthorizationServer = authorizationServer
	this.Created = created
	this.LastUpdated = lastUpdated
	return &this
}

// NewResourceServerAuthorizationServerLinkV2WithDefaults instantiates a new ResourceServerAuthorizationServerLinkV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceServerAuthorizationServerLinkV2WithDefaults() *ResourceServerAuthorizationServerLinkV2 {
	this := ResourceServerAuthorizationServerLinkV2{}
	return &this
}

// GetAuthorizationServer returns the AuthorizationServer field value
func (o *ResourceServerAuthorizationServerLinkV2) GetAuthorizationServer() ResourceServerAuthorizationServerV2 {
	if o == nil {
		var ret ResourceServerAuthorizationServerV2
		return ret
	}

	return o.AuthorizationServer
}

// GetAuthorizationServerOk returns a tuple with the AuthorizationServer field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerLinkV2) GetAuthorizationServerOk() (*ResourceServerAuthorizationServerV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthorizationServer, true
}

// SetAuthorizationServer sets field value
func (o *ResourceServerAuthorizationServerLinkV2) SetAuthorizationServer(v ResourceServerAuthorizationServerV2) {
	o.AuthorizationServer = v
}

// GetCreated returns the Created field value
func (o *ResourceServerAuthorizationServerLinkV2) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerLinkV2) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *ResourceServerAuthorizationServerLinkV2) SetCreated(v time.Time) {
	o.Created = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *ResourceServerAuthorizationServerLinkV2) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerLinkV2) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *ResourceServerAuthorizationServerLinkV2) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

func (o ResourceServerAuthorizationServerLinkV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceServerAuthorizationServerLinkV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["authorizationServer"] = o.AuthorizationServer
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceServerAuthorizationServerLinkV2) UnmarshalJSON(data []byte) (err error) {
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

	varResourceServerAuthorizationServerLinkV2 := _ResourceServerAuthorizationServerLinkV2{}

	err = json.Unmarshal(data, &varResourceServerAuthorizationServerLinkV2)

	if err != nil {
		return err
	}

	*o = ResourceServerAuthorizationServerLinkV2(varResourceServerAuthorizationServerLinkV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorizationServer")
		delete(additionalProperties, "created")
		delete(additionalProperties, "lastUpdated")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceServerAuthorizationServerLinkV2 struct {
	value *ResourceServerAuthorizationServerLinkV2
	isSet bool
}

func (v NullableResourceServerAuthorizationServerLinkV2) Get() *ResourceServerAuthorizationServerLinkV2 {
	return v.value
}

func (v *NullableResourceServerAuthorizationServerLinkV2) Set(val *ResourceServerAuthorizationServerLinkV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceServerAuthorizationServerLinkV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceServerAuthorizationServerLinkV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceServerAuthorizationServerLinkV2(val *ResourceServerAuthorizationServerLinkV2) *NullableResourceServerAuthorizationServerLinkV2 {
	return &NullableResourceServerAuthorizationServerLinkV2{value: val, isSet: true}
}

func (v NullableResourceServerAuthorizationServerLinkV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceServerAuthorizationServerLinkV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
