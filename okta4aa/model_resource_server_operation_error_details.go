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
)

// checks if the ResourceServerOperationErrorDetails type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceServerOperationErrorDetails{}

// ResourceServerOperationErrorDetails Details about an error that occurred during the operation
type ResourceServerOperationErrorDetails struct {
	// The error code
	Code *string `json:"code,omitempty"`
	// The error message
	Message              *string `json:"message,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ResourceServerOperationErrorDetails ResourceServerOperationErrorDetails

// NewResourceServerOperationErrorDetails instantiates a new ResourceServerOperationErrorDetails object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceServerOperationErrorDetails() *ResourceServerOperationErrorDetails {
	this := ResourceServerOperationErrorDetails{}
	return &this
}

// NewResourceServerOperationErrorDetailsWithDefaults instantiates a new ResourceServerOperationErrorDetails object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceServerOperationErrorDetailsWithDefaults() *ResourceServerOperationErrorDetails {
	this := ResourceServerOperationErrorDetails{}
	return &this
}

// GetCode returns the Code field value if set, zero value otherwise.
func (o *ResourceServerOperationErrorDetails) GetCode() string {
	if o == nil || IsNil(o.Code) {
		var ret string
		return ret
	}
	return *o.Code
}

// GetCodeOk returns a tuple with the Code field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceServerOperationErrorDetails) GetCodeOk() (*string, bool) {
	if o == nil || IsNil(o.Code) {
		return nil, false
	}
	return o.Code, true
}

// HasCode returns a boolean if a field has been set.
func (o *ResourceServerOperationErrorDetails) HasCode() bool {
	if o != nil && !IsNil(o.Code) {
		return true
	}

	return false
}

// SetCode gets a reference to the given string and assigns it to the Code field.
func (o *ResourceServerOperationErrorDetails) SetCode(v string) {
	o.Code = &v
}

// GetMessage returns the Message field value if set, zero value otherwise.
func (o *ResourceServerOperationErrorDetails) GetMessage() string {
	if o == nil || IsNil(o.Message) {
		var ret string
		return ret
	}
	return *o.Message
}

// GetMessageOk returns a tuple with the Message field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceServerOperationErrorDetails) GetMessageOk() (*string, bool) {
	if o == nil || IsNil(o.Message) {
		return nil, false
	}
	return o.Message, true
}

// HasMessage returns a boolean if a field has been set.
func (o *ResourceServerOperationErrorDetails) HasMessage() bool {
	if o != nil && !IsNil(o.Message) {
		return true
	}

	return false
}

// SetMessage gets a reference to the given string and assigns it to the Message field.
func (o *ResourceServerOperationErrorDetails) SetMessage(v string) {
	o.Message = &v
}

func (o ResourceServerOperationErrorDetails) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceServerOperationErrorDetails) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Code) {
		toSerialize["code"] = o.Code
	}
	if !IsNil(o.Message) {
		toSerialize["message"] = o.Message
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceServerOperationErrorDetails) UnmarshalJSON(data []byte) (err error) {
	varResourceServerOperationErrorDetails := _ResourceServerOperationErrorDetails{}

	err = json.Unmarshal(data, &varResourceServerOperationErrorDetails)

	if err != nil {
		return err
	}

	*o = ResourceServerOperationErrorDetails(varResourceServerOperationErrorDetails)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "code")
		delete(additionalProperties, "message")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceServerOperationErrorDetails struct {
	value *ResourceServerOperationErrorDetails
	isSet bool
}

func (v NullableResourceServerOperationErrorDetails) Get() *ResourceServerOperationErrorDetails {
	return v.value
}

func (v *NullableResourceServerOperationErrorDetails) Set(val *ResourceServerOperationErrorDetails) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceServerOperationErrorDetails) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceServerOperationErrorDetails) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceServerOperationErrorDetails(val *ResourceServerOperationErrorDetails) *NullableResourceServerOperationErrorDetails {
	return &NullableResourceServerOperationErrorDetails{value: val, isSet: true}
}

func (v NullableResourceServerOperationErrorDetails) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceServerOperationErrorDetails) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
