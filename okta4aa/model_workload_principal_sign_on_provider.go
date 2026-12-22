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

// checks if the WorkloadPrincipalSignOnProvider type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &WorkloadPrincipalSignOnProvider{}

// WorkloadPrincipalSignOnProvider The sign-on provider bound to the workload principal.
type WorkloadPrincipalSignOnProvider struct {
	// ID of the app instance bound to the workload principal.
	AppInstanceId        string `json:"appInstanceId"`
	AdditionalProperties map[string]interface{}
}

type _WorkloadPrincipalSignOnProvider WorkloadPrincipalSignOnProvider

// NewWorkloadPrincipalSignOnProvider instantiates a new WorkloadPrincipalSignOnProvider object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewWorkloadPrincipalSignOnProvider(appInstanceId string) *WorkloadPrincipalSignOnProvider {
	this := WorkloadPrincipalSignOnProvider{}
	this.AppInstanceId = appInstanceId
	return &this
}

// NewWorkloadPrincipalSignOnProviderWithDefaults instantiates a new WorkloadPrincipalSignOnProvider object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewWorkloadPrincipalSignOnProviderWithDefaults() *WorkloadPrincipalSignOnProvider {
	this := WorkloadPrincipalSignOnProvider{}
	return &this
}

// GetAppInstanceId returns the AppInstanceId field value
func (o *WorkloadPrincipalSignOnProvider) GetAppInstanceId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AppInstanceId
}

// GetAppInstanceIdOk returns a tuple with the AppInstanceId field value
// and a boolean to check if the value has been set.
func (o *WorkloadPrincipalSignOnProvider) GetAppInstanceIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AppInstanceId, true
}

// SetAppInstanceId sets field value
func (o *WorkloadPrincipalSignOnProvider) SetAppInstanceId(v string) {
	o.AppInstanceId = v
}

func (o WorkloadPrincipalSignOnProvider) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o WorkloadPrincipalSignOnProvider) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.AppInstanceId) {
		toSerialize["appInstanceId"] = o.AppInstanceId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *WorkloadPrincipalSignOnProvider) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"appInstanceId",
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

	varWorkloadPrincipalSignOnProvider := _WorkloadPrincipalSignOnProvider{}

	err = json.Unmarshal(data, &varWorkloadPrincipalSignOnProvider)

	if err != nil {
		return err
	}

	*o = WorkloadPrincipalSignOnProvider(varWorkloadPrincipalSignOnProvider)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "appInstanceId")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableWorkloadPrincipalSignOnProvider struct {
	value *WorkloadPrincipalSignOnProvider
	isSet bool
}

func (v NullableWorkloadPrincipalSignOnProvider) Get() *WorkloadPrincipalSignOnProvider {
	return v.value
}

func (v *NullableWorkloadPrincipalSignOnProvider) Set(val *WorkloadPrincipalSignOnProvider) {
	v.value = val
	v.isSet = true
}

func (v NullableWorkloadPrincipalSignOnProvider) IsSet() bool {
	return v.isSet
}

func (v *NullableWorkloadPrincipalSignOnProvider) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableWorkloadPrincipalSignOnProvider(val *WorkloadPrincipalSignOnProvider) *NullableWorkloadPrincipalSignOnProvider {
	return &NullableWorkloadPrincipalSignOnProvider{value: val, isSet: true}
}

func (v NullableWorkloadPrincipalSignOnProvider) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableWorkloadPrincipalSignOnProvider) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
