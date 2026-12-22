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

// checks if the AIAgentSchemaBaseProperties type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentSchemaBaseProperties{}

// AIAgentSchemaBaseProperties Okta-defined base profile properties for AI agents. These properties are predefined by Okta. You can't add or remove them, although you can set their attribute values on individual AI agents.
type AIAgentSchemaBaseProperties struct {
	Description          NullableAIAgentSchemaAttribute `json:"description,omitempty"`
	ExternalId           NullableAIAgentSchemaAttribute `json:"externalId,omitempty"`
	Name                 NullableAIAgentSchemaAttribute `json:"name,omitempty"`
	Platform             NullableAIAgentSchemaAttribute `json:"platform,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentSchemaBaseProperties AIAgentSchemaBaseProperties

// NewAIAgentSchemaBaseProperties instantiates a new AIAgentSchemaBaseProperties object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentSchemaBaseProperties() *AIAgentSchemaBaseProperties {
	this := AIAgentSchemaBaseProperties{}
	return &this
}

// NewAIAgentSchemaBasePropertiesWithDefaults instantiates a new AIAgentSchemaBaseProperties object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentSchemaBasePropertiesWithDefaults() *AIAgentSchemaBaseProperties {
	this := AIAgentSchemaBaseProperties{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaBaseProperties) GetDescription() AIAgentSchemaAttribute {
	if o == nil || IsNil(o.Description.Get()) {
		var ret AIAgentSchemaAttribute
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaBaseProperties) GetDescriptionOk() (*AIAgentSchemaAttribute, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *AIAgentSchemaBaseProperties) HasDescription() bool {
	if o != nil && o.Description.IsSet() {
		return true
	}

	return false
}

// SetDescription gets a reference to the given NullableAIAgentSchemaAttribute and assigns it to the Description field.
func (o *AIAgentSchemaBaseProperties) SetDescription(v AIAgentSchemaAttribute) {
	o.Description.Set(&v)
}

// SetDescriptionNil sets the value for Description to be an explicit nil
func (o *AIAgentSchemaBaseProperties) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil
func (o *AIAgentSchemaBaseProperties) UnsetDescription() {
	o.Description.Unset()
}

// GetExternalId returns the ExternalId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaBaseProperties) GetExternalId() AIAgentSchemaAttribute {
	if o == nil || IsNil(o.ExternalId.Get()) {
		var ret AIAgentSchemaAttribute
		return ret
	}
	return *o.ExternalId.Get()
}

// GetExternalIdOk returns a tuple with the ExternalId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaBaseProperties) GetExternalIdOk() (*AIAgentSchemaAttribute, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExternalId.Get(), o.ExternalId.IsSet()
}

// HasExternalId returns a boolean if a field has been set.
func (o *AIAgentSchemaBaseProperties) HasExternalId() bool {
	if o != nil && o.ExternalId.IsSet() {
		return true
	}

	return false
}

// SetExternalId gets a reference to the given NullableAIAgentSchemaAttribute and assigns it to the ExternalId field.
func (o *AIAgentSchemaBaseProperties) SetExternalId(v AIAgentSchemaAttribute) {
	o.ExternalId.Set(&v)
}

// SetExternalIdNil sets the value for ExternalId to be an explicit nil
func (o *AIAgentSchemaBaseProperties) SetExternalIdNil() {
	o.ExternalId.Set(nil)
}

// UnsetExternalId ensures that no value is present for ExternalId, not even an explicit nil
func (o *AIAgentSchemaBaseProperties) UnsetExternalId() {
	o.ExternalId.Unset()
}

// GetName returns the Name field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaBaseProperties) GetName() AIAgentSchemaAttribute {
	if o == nil || IsNil(o.Name.Get()) {
		var ret AIAgentSchemaAttribute
		return ret
	}
	return *o.Name.Get()
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaBaseProperties) GetNameOk() (*AIAgentSchemaAttribute, bool) {
	if o == nil {
		return nil, false
	}
	return o.Name.Get(), o.Name.IsSet()
}

// HasName returns a boolean if a field has been set.
func (o *AIAgentSchemaBaseProperties) HasName() bool {
	if o != nil && o.Name.IsSet() {
		return true
	}

	return false
}

// SetName gets a reference to the given NullableAIAgentSchemaAttribute and assigns it to the Name field.
func (o *AIAgentSchemaBaseProperties) SetName(v AIAgentSchemaAttribute) {
	o.Name.Set(&v)
}

// SetNameNil sets the value for Name to be an explicit nil
func (o *AIAgentSchemaBaseProperties) SetNameNil() {
	o.Name.Set(nil)
}

// UnsetName ensures that no value is present for Name, not even an explicit nil
func (o *AIAgentSchemaBaseProperties) UnsetName() {
	o.Name.Unset()
}

// GetPlatform returns the Platform field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaBaseProperties) GetPlatform() AIAgentSchemaAttribute {
	if o == nil || IsNil(o.Platform.Get()) {
		var ret AIAgentSchemaAttribute
		return ret
	}
	return *o.Platform.Get()
}

// GetPlatformOk returns a tuple with the Platform field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaBaseProperties) GetPlatformOk() (*AIAgentSchemaAttribute, bool) {
	if o == nil {
		return nil, false
	}
	return o.Platform.Get(), o.Platform.IsSet()
}

// HasPlatform returns a boolean if a field has been set.
func (o *AIAgentSchemaBaseProperties) HasPlatform() bool {
	if o != nil && o.Platform.IsSet() {
		return true
	}

	return false
}

// SetPlatform gets a reference to the given NullableAIAgentSchemaAttribute and assigns it to the Platform field.
func (o *AIAgentSchemaBaseProperties) SetPlatform(v AIAgentSchemaAttribute) {
	o.Platform.Set(&v)
}

// SetPlatformNil sets the value for Platform to be an explicit nil
func (o *AIAgentSchemaBaseProperties) SetPlatformNil() {
	o.Platform.Set(nil)
}

// UnsetPlatform ensures that no value is present for Platform, not even an explicit nil
func (o *AIAgentSchemaBaseProperties) UnsetPlatform() {
	o.Platform.Unset()
}

func (o AIAgentSchemaBaseProperties) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentSchemaBaseProperties) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}
	if o.ExternalId.IsSet() {
		toSerialize["externalId"] = o.ExternalId.Get()
	}
	if o.Name.IsSet() {
		toSerialize["name"] = o.Name.Get()
	}
	if o.Platform.IsSet() {
		toSerialize["platform"] = o.Platform.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentSchemaBaseProperties) UnmarshalJSON(data []byte) (err error) {
	varAIAgentSchemaBaseProperties := _AIAgentSchemaBaseProperties{}

	err = json.Unmarshal(data, &varAIAgentSchemaBaseProperties)

	if err != nil {
		return err
	}

	*o = AIAgentSchemaBaseProperties(varAIAgentSchemaBaseProperties)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "description")
		delete(additionalProperties, "externalId")
		delete(additionalProperties, "name")
		delete(additionalProperties, "platform")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentSchemaBaseProperties struct {
	value *AIAgentSchemaBaseProperties
	isSet bool
}

func (v NullableAIAgentSchemaBaseProperties) Get() *AIAgentSchemaBaseProperties {
	return v.value
}

func (v *NullableAIAgentSchemaBaseProperties) Set(val *AIAgentSchemaBaseProperties) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentSchemaBaseProperties) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentSchemaBaseProperties) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentSchemaBaseProperties(val *AIAgentSchemaBaseProperties) *NullableAIAgentSchemaBaseProperties {
	return &NullableAIAgentSchemaBaseProperties{value: val, isSet: true}
}

func (v NullableAIAgentSchemaBaseProperties) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentSchemaBaseProperties) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
