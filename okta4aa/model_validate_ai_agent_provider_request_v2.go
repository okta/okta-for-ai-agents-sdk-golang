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

// checks if the ValidateAIAgentProviderRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ValidateAIAgentProviderRequestV2{}

// ValidateAIAgentProviderRequestV2 The request to validate an AI agent provider
type ValidateAIAgentProviderRequestV2 struct {
	// Provider-specific configuration used to connect to the AI agent provider and import agents. The properties depend on the type of the source.
	Configuration map[string]interface{} `json:"configuration"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the source
	SourceOrn            string `json:"sourceOrn"`
	AdditionalProperties map[string]interface{}
}

type _ValidateAIAgentProviderRequestV2 ValidateAIAgentProviderRequestV2

// NewValidateAIAgentProviderRequestV2 instantiates a new ValidateAIAgentProviderRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewValidateAIAgentProviderRequestV2(configuration map[string]interface{}, sourceOrn string) *ValidateAIAgentProviderRequestV2 {
	this := ValidateAIAgentProviderRequestV2{}
	this.Configuration = configuration
	this.SourceOrn = sourceOrn
	return &this
}

// NewValidateAIAgentProviderRequestV2WithDefaults instantiates a new ValidateAIAgentProviderRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewValidateAIAgentProviderRequestV2WithDefaults() *ValidateAIAgentProviderRequestV2 {
	this := ValidateAIAgentProviderRequestV2{}
	return &this
}

// GetConfiguration returns the Configuration field value
func (o *ValidateAIAgentProviderRequestV2) GetConfiguration() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}

	return o.Configuration
}

// GetConfigurationOk returns a tuple with the Configuration field value
// and a boolean to check if the value has been set.
func (o *ValidateAIAgentProviderRequestV2) GetConfigurationOk() (map[string]interface{}, bool) {
	if o == nil {
		return map[string]interface{}{}, false
	}
	return o.Configuration, true
}

// SetConfiguration sets field value
func (o *ValidateAIAgentProviderRequestV2) SetConfiguration(v map[string]interface{}) {
	o.Configuration = v
}

// GetSourceOrn returns the SourceOrn field value
func (o *ValidateAIAgentProviderRequestV2) GetSourceOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SourceOrn
}

// GetSourceOrnOk returns a tuple with the SourceOrn field value
// and a boolean to check if the value has been set.
func (o *ValidateAIAgentProviderRequestV2) GetSourceOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceOrn, true
}

// SetSourceOrn sets field value
func (o *ValidateAIAgentProviderRequestV2) SetSourceOrn(v string) {
	o.SourceOrn = v
}

func (o ValidateAIAgentProviderRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ValidateAIAgentProviderRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["configuration"] = o.Configuration
	toSerialize["sourceOrn"] = o.SourceOrn

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ValidateAIAgentProviderRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"configuration",
		"sourceOrn",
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

	varValidateAIAgentProviderRequestV2 := _ValidateAIAgentProviderRequestV2{}

	err = json.Unmarshal(data, &varValidateAIAgentProviderRequestV2)

	if err != nil {
		return err
	}

	*o = ValidateAIAgentProviderRequestV2(varValidateAIAgentProviderRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "configuration")
		delete(additionalProperties, "sourceOrn")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableValidateAIAgentProviderRequestV2 struct {
	value *ValidateAIAgentProviderRequestV2
	isSet bool
}

func (v NullableValidateAIAgentProviderRequestV2) Get() *ValidateAIAgentProviderRequestV2 {
	return v.value
}

func (v *NullableValidateAIAgentProviderRequestV2) Set(val *ValidateAIAgentProviderRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableValidateAIAgentProviderRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableValidateAIAgentProviderRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableValidateAIAgentProviderRequestV2(val *ValidateAIAgentProviderRequestV2) *NullableValidateAIAgentProviderRequestV2 {
	return &NullableValidateAIAgentProviderRequestV2{value: val, isSet: true}
}

func (v NullableValidateAIAgentProviderRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableValidateAIAgentProviderRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
