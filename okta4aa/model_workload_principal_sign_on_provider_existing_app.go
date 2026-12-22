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

// checks if the WorkloadPrincipalSignOnProviderExistingApp type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &WorkloadPrincipalSignOnProviderExistingApp{}

// WorkloadPrincipalSignOnProviderExistingApp Binds the workload principal to an existing app instance.
type WorkloadPrincipalSignOnProviderExistingApp struct {
	// ID of the app instance to bind the workload principal to.
	AppInstanceId        string `json:"appInstanceId"`
	Type                 string `json:"type"`
	AdditionalProperties map[string]interface{}
}

type _WorkloadPrincipalSignOnProviderExistingApp WorkloadPrincipalSignOnProviderExistingApp

// NewWorkloadPrincipalSignOnProviderExistingApp instantiates a new WorkloadPrincipalSignOnProviderExistingApp object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewWorkloadPrincipalSignOnProviderExistingApp(appInstanceId string, type_ string) *WorkloadPrincipalSignOnProviderExistingApp {
	this := WorkloadPrincipalSignOnProviderExistingApp{}
	this.AppInstanceId = appInstanceId
	this.Type = type_
	return &this
}

// NewWorkloadPrincipalSignOnProviderExistingAppWithDefaults instantiates a new WorkloadPrincipalSignOnProviderExistingApp object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewWorkloadPrincipalSignOnProviderExistingAppWithDefaults() *WorkloadPrincipalSignOnProviderExistingApp {
	this := WorkloadPrincipalSignOnProviderExistingApp{}
	return &this
}

// GetAppInstanceId returns the AppInstanceId field value
func (o *WorkloadPrincipalSignOnProviderExistingApp) GetAppInstanceId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AppInstanceId
}

// GetAppInstanceIdOk returns a tuple with the AppInstanceId field value
// and a boolean to check if the value has been set.
func (o *WorkloadPrincipalSignOnProviderExistingApp) GetAppInstanceIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AppInstanceId, true
}

// SetAppInstanceId sets field value
func (o *WorkloadPrincipalSignOnProviderExistingApp) SetAppInstanceId(v string) {
	o.AppInstanceId = v
}

// GetType returns the Type field value
func (o *WorkloadPrincipalSignOnProviderExistingApp) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *WorkloadPrincipalSignOnProviderExistingApp) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *WorkloadPrincipalSignOnProviderExistingApp) SetType(v string) {
	o.Type = v
}

func (o WorkloadPrincipalSignOnProviderExistingApp) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o WorkloadPrincipalSignOnProviderExistingApp) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["appInstanceId"] = o.AppInstanceId
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *WorkloadPrincipalSignOnProviderExistingApp) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"appInstanceId",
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

	varWorkloadPrincipalSignOnProviderExistingApp := _WorkloadPrincipalSignOnProviderExistingApp{}

	err = json.Unmarshal(data, &varWorkloadPrincipalSignOnProviderExistingApp)

	if err != nil {
		return err
	}

	*o = WorkloadPrincipalSignOnProviderExistingApp(varWorkloadPrincipalSignOnProviderExistingApp)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "appInstanceId")
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableWorkloadPrincipalSignOnProviderExistingApp struct {
	value *WorkloadPrincipalSignOnProviderExistingApp
	isSet bool
}

func (v NullableWorkloadPrincipalSignOnProviderExistingApp) Get() *WorkloadPrincipalSignOnProviderExistingApp {
	return v.value
}

func (v *NullableWorkloadPrincipalSignOnProviderExistingApp) Set(val *WorkloadPrincipalSignOnProviderExistingApp) {
	v.value = val
	v.isSet = true
}

func (v NullableWorkloadPrincipalSignOnProviderExistingApp) IsSet() bool {
	return v.isSet
}

func (v *NullableWorkloadPrincipalSignOnProviderExistingApp) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableWorkloadPrincipalSignOnProviderExistingApp(val *WorkloadPrincipalSignOnProviderExistingApp) *NullableWorkloadPrincipalSignOnProviderExistingApp {
	return &NullableWorkloadPrincipalSignOnProviderExistingApp{value: val, isSet: true}
}

func (v NullableWorkloadPrincipalSignOnProviderExistingApp) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableWorkloadPrincipalSignOnProviderExistingApp) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
