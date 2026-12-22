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

// checks if the WorkloadPrincipalSignOnProviderNewOidcApp type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &WorkloadPrincipalSignOnProviderNewOidcApp{}

// WorkloadPrincipalSignOnProviderNewOidcApp Provisions a new OIDC app and binds it to the workload principal.
type WorkloadPrincipalSignOnProviderNewOidcApp struct {
	Type                 string `json:"type"`
	AdditionalProperties map[string]interface{}
}

type _WorkloadPrincipalSignOnProviderNewOidcApp WorkloadPrincipalSignOnProviderNewOidcApp

// NewWorkloadPrincipalSignOnProviderNewOidcApp instantiates a new WorkloadPrincipalSignOnProviderNewOidcApp object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewWorkloadPrincipalSignOnProviderNewOidcApp(type_ string) *WorkloadPrincipalSignOnProviderNewOidcApp {
	this := WorkloadPrincipalSignOnProviderNewOidcApp{}
	this.Type = type_
	return &this
}

// NewWorkloadPrincipalSignOnProviderNewOidcAppWithDefaults instantiates a new WorkloadPrincipalSignOnProviderNewOidcApp object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewWorkloadPrincipalSignOnProviderNewOidcAppWithDefaults() *WorkloadPrincipalSignOnProviderNewOidcApp {
	this := WorkloadPrincipalSignOnProviderNewOidcApp{}
	return &this
}

// GetType returns the Type field value
func (o *WorkloadPrincipalSignOnProviderNewOidcApp) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *WorkloadPrincipalSignOnProviderNewOidcApp) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *WorkloadPrincipalSignOnProviderNewOidcApp) SetType(v string) {
	o.Type = v
}

func (o WorkloadPrincipalSignOnProviderNewOidcApp) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o WorkloadPrincipalSignOnProviderNewOidcApp) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *WorkloadPrincipalSignOnProviderNewOidcApp) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"type",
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

	varWorkloadPrincipalSignOnProviderNewOidcApp := _WorkloadPrincipalSignOnProviderNewOidcApp{}

	err = json.Unmarshal(data, &varWorkloadPrincipalSignOnProviderNewOidcApp)

	if err != nil {
		return err
	}

	*o = WorkloadPrincipalSignOnProviderNewOidcApp(varWorkloadPrincipalSignOnProviderNewOidcApp)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableWorkloadPrincipalSignOnProviderNewOidcApp struct {
	value *WorkloadPrincipalSignOnProviderNewOidcApp
	isSet bool
}

func (v NullableWorkloadPrincipalSignOnProviderNewOidcApp) Get() *WorkloadPrincipalSignOnProviderNewOidcApp {
	return v.value
}

func (v *NullableWorkloadPrincipalSignOnProviderNewOidcApp) Set(val *WorkloadPrincipalSignOnProviderNewOidcApp) {
	v.value = val
	v.isSet = true
}

func (v NullableWorkloadPrincipalSignOnProviderNewOidcApp) IsSet() bool {
	return v.isSet
}

func (v *NullableWorkloadPrincipalSignOnProviderNewOidcApp) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableWorkloadPrincipalSignOnProviderNewOidcApp(val *WorkloadPrincipalSignOnProviderNewOidcApp) *NullableWorkloadPrincipalSignOnProviderNewOidcApp {
	return &NullableWorkloadPrincipalSignOnProviderNewOidcApp{value: val, isSet: true}
}

func (v NullableWorkloadPrincipalSignOnProviderNewOidcApp) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableWorkloadPrincipalSignOnProviderNewOidcApp) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
