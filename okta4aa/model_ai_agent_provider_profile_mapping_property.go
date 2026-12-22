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

// checks if the AIAgentProviderProfileMappingProperty type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderProfileMappingProperty{}

// AIAgentProviderProfileMappingProperty Defines the mapping rule for a single AI agent profile attribute
type AIAgentProviderProfileMappingProperty struct {
	// OEL expression that maps the source attribute value to the target field
	SourceExpression *string `json:"sourceExpression,omitempty"`
	// Target AI agent profile attribute name
	TargetField *string `json:"targetField,omitempty"`
	// Optional per-platform sources for this attribute, for integrations covering several platforms whose source fields differ. On a write, the service composes `sourceExpression` from these entries and stores the composed expression. On a read, `sourceExpression` is always populated and this array accompanies it when the attribute's source differs per platform. Each entry updates only the platform it names. Platforms that you don't include keep their current sources, and an entry with an empty `sourceExpression` removes that platform's source.
	PerPlatform          []AIAgentProviderProfileMappingPlatformProperty `json:"perPlatform,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderProfileMappingProperty AIAgentProviderProfileMappingProperty

// NewAIAgentProviderProfileMappingProperty instantiates a new AIAgentProviderProfileMappingProperty object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderProfileMappingProperty() *AIAgentProviderProfileMappingProperty {
	this := AIAgentProviderProfileMappingProperty{}
	return &this
}

// NewAIAgentProviderProfileMappingPropertyWithDefaults instantiates a new AIAgentProviderProfileMappingProperty object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderProfileMappingPropertyWithDefaults() *AIAgentProviderProfileMappingProperty {
	this := AIAgentProviderProfileMappingProperty{}
	return &this
}

// GetSourceExpression returns the SourceExpression field value if set, zero value otherwise.
func (o *AIAgentProviderProfileMappingProperty) GetSourceExpression() string {
	if o == nil || IsNil(o.SourceExpression) {
		var ret string
		return ret
	}
	return *o.SourceExpression
}

// GetSourceExpressionOk returns a tuple with the SourceExpression field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderProfileMappingProperty) GetSourceExpressionOk() (*string, bool) {
	if o == nil || IsNil(o.SourceExpression) {
		return nil, false
	}
	return o.SourceExpression, true
}

// HasSourceExpression returns a boolean if a field has been set.
func (o *AIAgentProviderProfileMappingProperty) HasSourceExpression() bool {
	if o != nil && !IsNil(o.SourceExpression) {
		return true
	}

	return false
}

// SetSourceExpression gets a reference to the given string and assigns it to the SourceExpression field.
func (o *AIAgentProviderProfileMappingProperty) SetSourceExpression(v string) {
	o.SourceExpression = &v
}

// GetTargetField returns the TargetField field value if set, zero value otherwise.
func (o *AIAgentProviderProfileMappingProperty) GetTargetField() string {
	if o == nil || IsNil(o.TargetField) {
		var ret string
		return ret
	}
	return *o.TargetField
}

// GetTargetFieldOk returns a tuple with the TargetField field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderProfileMappingProperty) GetTargetFieldOk() (*string, bool) {
	if o == nil || IsNil(o.TargetField) {
		return nil, false
	}
	return o.TargetField, true
}

// HasTargetField returns a boolean if a field has been set.
func (o *AIAgentProviderProfileMappingProperty) HasTargetField() bool {
	if o != nil && !IsNil(o.TargetField) {
		return true
	}

	return false
}

// SetTargetField gets a reference to the given string and assigns it to the TargetField field.
func (o *AIAgentProviderProfileMappingProperty) SetTargetField(v string) {
	o.TargetField = &v
}

// GetPerPlatform returns the PerPlatform field value if set, zero value otherwise.
func (o *AIAgentProviderProfileMappingProperty) GetPerPlatform() []AIAgentProviderProfileMappingPlatformProperty {
	if o == nil || IsNil(o.PerPlatform) {
		var ret []AIAgentProviderProfileMappingPlatformProperty
		return ret
	}
	return o.PerPlatform
}

// GetPerPlatformOk returns a tuple with the PerPlatform field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderProfileMappingProperty) GetPerPlatformOk() ([]AIAgentProviderProfileMappingPlatformProperty, bool) {
	if o == nil || IsNil(o.PerPlatform) {
		return nil, false
	}
	return o.PerPlatform, true
}

// HasPerPlatform returns a boolean if a field has been set.
func (o *AIAgentProviderProfileMappingProperty) HasPerPlatform() bool {
	if o != nil && !IsNil(o.PerPlatform) {
		return true
	}

	return false
}

// SetPerPlatform gets a reference to the given []AIAgentProviderProfileMappingPlatformProperty and assigns it to the PerPlatform field.
func (o *AIAgentProviderProfileMappingProperty) SetPerPlatform(v []AIAgentProviderProfileMappingPlatformProperty) {
	o.PerPlatform = v
}

func (o AIAgentProviderProfileMappingProperty) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderProfileMappingProperty) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.SourceExpression) {
		toSerialize["sourceExpression"] = o.SourceExpression
	}
	if !IsNil(o.TargetField) {
		toSerialize["targetField"] = o.TargetField
	}
	if !IsNil(o.PerPlatform) {
		toSerialize["perPlatform"] = o.PerPlatform
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderProfileMappingProperty) UnmarshalJSON(data []byte) (err error) {
	varAIAgentProviderProfileMappingProperty := _AIAgentProviderProfileMappingProperty{}

	err = json.Unmarshal(data, &varAIAgentProviderProfileMappingProperty)

	if err != nil {
		return err
	}

	*o = AIAgentProviderProfileMappingProperty(varAIAgentProviderProfileMappingProperty)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "sourceExpression")
		delete(additionalProperties, "targetField")
		delete(additionalProperties, "perPlatform")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderProfileMappingProperty struct {
	value *AIAgentProviderProfileMappingProperty
	isSet bool
}

func (v NullableAIAgentProviderProfileMappingProperty) Get() *AIAgentProviderProfileMappingProperty {
	return v.value
}

func (v *NullableAIAgentProviderProfileMappingProperty) Set(val *AIAgentProviderProfileMappingProperty) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderProfileMappingProperty) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderProfileMappingProperty) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderProfileMappingProperty(val *AIAgentProviderProfileMappingProperty) *NullableAIAgentProviderProfileMappingProperty {
	return &NullableAIAgentProviderProfileMappingProperty{value: val, isSet: true}
}

func (v NullableAIAgentProviderProfileMappingProperty) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderProfileMappingProperty) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
