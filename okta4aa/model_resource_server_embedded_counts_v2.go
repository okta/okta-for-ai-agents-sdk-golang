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

// checks if the ResourceServerEmbeddedCountsV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceServerEmbeddedCountsV2{}

// ResourceServerEmbeddedCountsV2 Counts of resources associated with the resource server
type ResourceServerEmbeddedCountsV2 struct {
	// Number of authorization servers linked to the resource server
	AuthorizationServers int32 `json:"authorizationServers"`
	// Number of client authentication settings whose `resourceOrn` is the resource server
	ClientAuthSettings   int32 `json:"clientAuthSettings"`
	AdditionalProperties map[string]interface{}
}

type _ResourceServerEmbeddedCountsV2 ResourceServerEmbeddedCountsV2

// NewResourceServerEmbeddedCountsV2 instantiates a new ResourceServerEmbeddedCountsV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceServerEmbeddedCountsV2(authorizationServers int32, clientAuthSettings int32) *ResourceServerEmbeddedCountsV2 {
	this := ResourceServerEmbeddedCountsV2{}
	this.AuthorizationServers = authorizationServers
	this.ClientAuthSettings = clientAuthSettings
	return &this
}

// NewResourceServerEmbeddedCountsV2WithDefaults instantiates a new ResourceServerEmbeddedCountsV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceServerEmbeddedCountsV2WithDefaults() *ResourceServerEmbeddedCountsV2 {
	this := ResourceServerEmbeddedCountsV2{}
	return &this
}

// GetAuthorizationServers returns the AuthorizationServers field value
func (o *ResourceServerEmbeddedCountsV2) GetAuthorizationServers() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.AuthorizationServers
}

// GetAuthorizationServersOk returns a tuple with the AuthorizationServers field value
// and a boolean to check if the value has been set.
func (o *ResourceServerEmbeddedCountsV2) GetAuthorizationServersOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthorizationServers, true
}

// SetAuthorizationServers sets field value
func (o *ResourceServerEmbeddedCountsV2) SetAuthorizationServers(v int32) {
	o.AuthorizationServers = v
}

// GetClientAuthSettings returns the ClientAuthSettings field value
func (o *ResourceServerEmbeddedCountsV2) GetClientAuthSettings() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.ClientAuthSettings
}

// GetClientAuthSettingsOk returns a tuple with the ClientAuthSettings field value
// and a boolean to check if the value has been set.
func (o *ResourceServerEmbeddedCountsV2) GetClientAuthSettingsOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClientAuthSettings, true
}

// SetClientAuthSettings sets field value
func (o *ResourceServerEmbeddedCountsV2) SetClientAuthSettings(v int32) {
	o.ClientAuthSettings = v
}

func (o ResourceServerEmbeddedCountsV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceServerEmbeddedCountsV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["authorizationServers"] = o.AuthorizationServers
	toSerialize["clientAuthSettings"] = o.ClientAuthSettings

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceServerEmbeddedCountsV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"authorizationServers",
		"clientAuthSettings",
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

	varResourceServerEmbeddedCountsV2 := _ResourceServerEmbeddedCountsV2{}

	err = json.Unmarshal(data, &varResourceServerEmbeddedCountsV2)

	if err != nil {
		return err
	}

	*o = ResourceServerEmbeddedCountsV2(varResourceServerEmbeddedCountsV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "authorizationServers")
		delete(additionalProperties, "clientAuthSettings")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceServerEmbeddedCountsV2 struct {
	value *ResourceServerEmbeddedCountsV2
	isSet bool
}

func (v NullableResourceServerEmbeddedCountsV2) Get() *ResourceServerEmbeddedCountsV2 {
	return v.value
}

func (v *NullableResourceServerEmbeddedCountsV2) Set(val *ResourceServerEmbeddedCountsV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceServerEmbeddedCountsV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceServerEmbeddedCountsV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceServerEmbeddedCountsV2(val *ResourceServerEmbeddedCountsV2) *NullableResourceServerEmbeddedCountsV2 {
	return &NullableResourceServerEmbeddedCountsV2{value: val, isSet: true}
}

func (v NullableResourceServerEmbeddedCountsV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceServerEmbeddedCountsV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
