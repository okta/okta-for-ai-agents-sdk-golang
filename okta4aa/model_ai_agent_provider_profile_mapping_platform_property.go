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

// checks if the AIAgentProviderProfileMappingPlatformProperty type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderProfileMappingPlatformProperty{}

// AIAgentProviderProfileMappingPlatformProperty Source expression for a single platform, for a target attribute whose source differs per platform
type AIAgentProviderProfileMappingPlatformProperty struct {
	// The hosting platform of the AI agent. Required when `externalId` is provided.
	Platform string `json:"platform"`
	// OEL expression that maps the source attribute value to the target field, for this platform only
	SourceExpression     string `json:"sourceExpression"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderProfileMappingPlatformProperty AIAgentProviderProfileMappingPlatformProperty

// NewAIAgentProviderProfileMappingPlatformProperty instantiates a new AIAgentProviderProfileMappingPlatformProperty object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderProfileMappingPlatformProperty(platform string, sourceExpression string) *AIAgentProviderProfileMappingPlatformProperty {
	this := AIAgentProviderProfileMappingPlatformProperty{}
	this.Platform = platform
	this.SourceExpression = sourceExpression
	return &this
}

// NewAIAgentProviderProfileMappingPlatformPropertyWithDefaults instantiates a new AIAgentProviderProfileMappingPlatformProperty object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderProfileMappingPlatformPropertyWithDefaults() *AIAgentProviderProfileMappingPlatformProperty {
	this := AIAgentProviderProfileMappingPlatformProperty{}
	return &this
}

// GetPlatform returns the Platform field value
func (o *AIAgentProviderProfileMappingPlatformProperty) GetPlatform() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Platform
}

// GetPlatformOk returns a tuple with the Platform field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderProfileMappingPlatformProperty) GetPlatformOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Platform, true
}

// SetPlatform sets field value
func (o *AIAgentProviderProfileMappingPlatformProperty) SetPlatform(v string) {
	o.Platform = v
}

// GetSourceExpression returns the SourceExpression field value
func (o *AIAgentProviderProfileMappingPlatformProperty) GetSourceExpression() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SourceExpression
}

// GetSourceExpressionOk returns a tuple with the SourceExpression field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderProfileMappingPlatformProperty) GetSourceExpressionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceExpression, true
}

// SetSourceExpression sets field value
func (o *AIAgentProviderProfileMappingPlatformProperty) SetSourceExpression(v string) {
	o.SourceExpression = v
}

func (o AIAgentProviderProfileMappingPlatformProperty) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderProfileMappingPlatformProperty) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["platform"] = o.Platform
	toSerialize["sourceExpression"] = o.SourceExpression

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderProfileMappingPlatformProperty) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"platform",
		"sourceExpression",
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

	varAIAgentProviderProfileMappingPlatformProperty := _AIAgentProviderProfileMappingPlatformProperty{}

	err = json.Unmarshal(data, &varAIAgentProviderProfileMappingPlatformProperty)

	if err != nil {
		return err
	}

	*o = AIAgentProviderProfileMappingPlatformProperty(varAIAgentProviderProfileMappingPlatformProperty)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "platform")
		delete(additionalProperties, "sourceExpression")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderProfileMappingPlatformProperty struct {
	value *AIAgentProviderProfileMappingPlatformProperty
	isSet bool
}

func (v NullableAIAgentProviderProfileMappingPlatformProperty) Get() *AIAgentProviderProfileMappingPlatformProperty {
	return v.value
}

func (v *NullableAIAgentProviderProfileMappingPlatformProperty) Set(val *AIAgentProviderProfileMappingPlatformProperty) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderProfileMappingPlatformProperty) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderProfileMappingPlatformProperty) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderProfileMappingPlatformProperty(val *AIAgentProviderProfileMappingPlatformProperty) *NullableAIAgentProviderProfileMappingPlatformProperty {
	return &NullableAIAgentProviderProfileMappingPlatformProperty{value: val, isSet: true}
}

func (v NullableAIAgentProviderProfileMappingPlatformProperty) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderProfileMappingPlatformProperty) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
