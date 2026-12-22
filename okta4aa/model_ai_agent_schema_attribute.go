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

// checks if the AIAgentSchemaAttribute type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentSchemaAttribute{}

// AIAgentSchemaAttribute struct for AIAgentSchemaAttribute
type AIAgentSchemaAttribute struct {
	// Description of the property
	Description *string `json:"description,omitempty"`
	// Enumerated values of the property
	Enum   []interface{}                        `json:"enum,omitempty"`
	Master NullableAIAgentSchemaAttributeMaster `json:"master,omitempty"`
	// Maximum character length of a string property
	MaxLength NullableInt32 `json:"maxLength,omitempty"`
	// Minimum character length of a string property
	MinLength NullableInt32 `json:"minLength,omitempty"`
	// Defines the mutability of the property
	Mutability *string `json:"mutability,omitempty"`
	// Non-empty array of valid JSON schemas.  The `oneOf` key is only supported in conjunction with `enum` and provides a mechanism to return a display name for the `enum` value. Each schema has the following format:  {   \"const\": \"enumValue\",   \"title\": \"display name\" }  When `enum` is used in conjunction with `oneOf`, you must keep the set of enumerated values and their order.
	OneOf []AIAgentSchemaAttributeOneOfInner `json:"oneOf,omitempty"`
	// Access control permissions for the property
	Permissions []AIAgentSchemaAttributePermission `json:"permissions,omitempty"`
	// Determines whether the property is required
	Required NullableBool `json:"required,omitempty"`
	// Determines the property access scope
	Scope NullableString `json:"scope,omitempty"`
	// Display name for the property
	Title *string `json:"title,omitempty"`
	// Type of property
	Type                 *string `json:"type,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentSchemaAttribute AIAgentSchemaAttribute

// NewAIAgentSchemaAttribute instantiates a new AIAgentSchemaAttribute object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentSchemaAttribute() *AIAgentSchemaAttribute {
	this := AIAgentSchemaAttribute{}
	return &this
}

// NewAIAgentSchemaAttributeWithDefaults instantiates a new AIAgentSchemaAttribute object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentSchemaAttributeWithDefaults() *AIAgentSchemaAttribute {
	this := AIAgentSchemaAttribute{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *AIAgentSchemaAttribute) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaAttribute) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *AIAgentSchemaAttribute) SetDescription(v string) {
	o.Description = &v
}

// GetEnum returns the Enum field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaAttribute) GetEnum() []interface{} {
	if o == nil {
		var ret []interface{}
		return ret
	}
	return o.Enum
}

// GetEnumOk returns a tuple with the Enum field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaAttribute) GetEnumOk() ([]interface{}, bool) {
	if o == nil || IsNil(o.Enum) {
		return nil, false
	}
	return o.Enum, true
}

// HasEnum returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasEnum() bool {
	if o != nil && !IsNil(o.Enum) {
		return true
	}

	return false
}

// SetEnum gets a reference to the given []interface{} and assigns it to the Enum field.
func (o *AIAgentSchemaAttribute) SetEnum(v []interface{}) {
	o.Enum = v
}

// GetMaster returns the Master field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaAttribute) GetMaster() AIAgentSchemaAttributeMaster {
	if o == nil || IsNil(o.Master.Get()) {
		var ret AIAgentSchemaAttributeMaster
		return ret
	}
	return *o.Master.Get()
}

// GetMasterOk returns a tuple with the Master field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaAttribute) GetMasterOk() (*AIAgentSchemaAttributeMaster, bool) {
	if o == nil {
		return nil, false
	}
	return o.Master.Get(), o.Master.IsSet()
}

// HasMaster returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasMaster() bool {
	if o != nil && o.Master.IsSet() {
		return true
	}

	return false
}

// SetMaster gets a reference to the given NullableAIAgentSchemaAttributeMaster and assigns it to the Master field.
func (o *AIAgentSchemaAttribute) SetMaster(v AIAgentSchemaAttributeMaster) {
	o.Master.Set(&v)
}

// SetMasterNil sets the value for Master to be an explicit nil
func (o *AIAgentSchemaAttribute) SetMasterNil() {
	o.Master.Set(nil)
}

// UnsetMaster ensures that no value is present for Master, not even an explicit nil
func (o *AIAgentSchemaAttribute) UnsetMaster() {
	o.Master.Unset()
}

// GetMaxLength returns the MaxLength field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaAttribute) GetMaxLength() int32 {
	if o == nil || IsNil(o.MaxLength.Get()) {
		var ret int32
		return ret
	}
	return *o.MaxLength.Get()
}

// GetMaxLengthOk returns a tuple with the MaxLength field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaAttribute) GetMaxLengthOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return o.MaxLength.Get(), o.MaxLength.IsSet()
}

// HasMaxLength returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasMaxLength() bool {
	if o != nil && o.MaxLength.IsSet() {
		return true
	}

	return false
}

// SetMaxLength gets a reference to the given NullableInt32 and assigns it to the MaxLength field.
func (o *AIAgentSchemaAttribute) SetMaxLength(v int32) {
	o.MaxLength.Set(&v)
}

// SetMaxLengthNil sets the value for MaxLength to be an explicit nil
func (o *AIAgentSchemaAttribute) SetMaxLengthNil() {
	o.MaxLength.Set(nil)
}

// UnsetMaxLength ensures that no value is present for MaxLength, not even an explicit nil
func (o *AIAgentSchemaAttribute) UnsetMaxLength() {
	o.MaxLength.Unset()
}

// GetMinLength returns the MinLength field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaAttribute) GetMinLength() int32 {
	if o == nil || IsNil(o.MinLength.Get()) {
		var ret int32
		return ret
	}
	return *o.MinLength.Get()
}

// GetMinLengthOk returns a tuple with the MinLength field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaAttribute) GetMinLengthOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return o.MinLength.Get(), o.MinLength.IsSet()
}

// HasMinLength returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasMinLength() bool {
	if o != nil && o.MinLength.IsSet() {
		return true
	}

	return false
}

// SetMinLength gets a reference to the given NullableInt32 and assigns it to the MinLength field.
func (o *AIAgentSchemaAttribute) SetMinLength(v int32) {
	o.MinLength.Set(&v)
}

// SetMinLengthNil sets the value for MinLength to be an explicit nil
func (o *AIAgentSchemaAttribute) SetMinLengthNil() {
	o.MinLength.Set(nil)
}

// UnsetMinLength ensures that no value is present for MinLength, not even an explicit nil
func (o *AIAgentSchemaAttribute) UnsetMinLength() {
	o.MinLength.Unset()
}

// GetMutability returns the Mutability field value if set, zero value otherwise.
func (o *AIAgentSchemaAttribute) GetMutability() string {
	if o == nil || IsNil(o.Mutability) {
		var ret string
		return ret
	}
	return *o.Mutability
}

// GetMutabilityOk returns a tuple with the Mutability field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaAttribute) GetMutabilityOk() (*string, bool) {
	if o == nil || IsNil(o.Mutability) {
		return nil, false
	}
	return o.Mutability, true
}

// HasMutability returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasMutability() bool {
	if o != nil && !IsNil(o.Mutability) {
		return true
	}

	return false
}

// SetMutability gets a reference to the given string and assigns it to the Mutability field.
func (o *AIAgentSchemaAttribute) SetMutability(v string) {
	o.Mutability = &v
}

// GetOneOf returns the OneOf field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaAttribute) GetOneOf() []AIAgentSchemaAttributeOneOfInner {
	if o == nil {
		var ret []AIAgentSchemaAttributeOneOfInner
		return ret
	}
	return o.OneOf
}

// GetOneOfOk returns a tuple with the OneOf field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaAttribute) GetOneOfOk() ([]AIAgentSchemaAttributeOneOfInner, bool) {
	if o == nil || IsNil(o.OneOf) {
		return nil, false
	}
	return o.OneOf, true
}

// HasOneOf returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasOneOf() bool {
	if o != nil && !IsNil(o.OneOf) {
		return true
	}

	return false
}

// SetOneOf gets a reference to the given []AIAgentSchemaAttributeOneOfInner and assigns it to the OneOf field.
func (o *AIAgentSchemaAttribute) SetOneOf(v []AIAgentSchemaAttributeOneOfInner) {
	o.OneOf = v
}

// GetPermissions returns the Permissions field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaAttribute) GetPermissions() []AIAgentSchemaAttributePermission {
	if o == nil {
		var ret []AIAgentSchemaAttributePermission
		return ret
	}
	return o.Permissions
}

// GetPermissionsOk returns a tuple with the Permissions field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaAttribute) GetPermissionsOk() ([]AIAgentSchemaAttributePermission, bool) {
	if o == nil || IsNil(o.Permissions) {
		return nil, false
	}
	return o.Permissions, true
}

// HasPermissions returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasPermissions() bool {
	if o != nil && !IsNil(o.Permissions) {
		return true
	}

	return false
}

// SetPermissions gets a reference to the given []AIAgentSchemaAttributePermission and assigns it to the Permissions field.
func (o *AIAgentSchemaAttribute) SetPermissions(v []AIAgentSchemaAttributePermission) {
	o.Permissions = v
}

// GetRequired returns the Required field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaAttribute) GetRequired() bool {
	if o == nil || IsNil(o.Required.Get()) {
		var ret bool
		return ret
	}
	return *o.Required.Get()
}

// GetRequiredOk returns a tuple with the Required field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaAttribute) GetRequiredOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.Required.Get(), o.Required.IsSet()
}

// HasRequired returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasRequired() bool {
	if o != nil && o.Required.IsSet() {
		return true
	}

	return false
}

// SetRequired gets a reference to the given NullableBool and assigns it to the Required field.
func (o *AIAgentSchemaAttribute) SetRequired(v bool) {
	o.Required.Set(&v)
}

// SetRequiredNil sets the value for Required to be an explicit nil
func (o *AIAgentSchemaAttribute) SetRequiredNil() {
	o.Required.Set(nil)
}

// UnsetRequired ensures that no value is present for Required, not even an explicit nil
func (o *AIAgentSchemaAttribute) UnsetRequired() {
	o.Required.Unset()
}

// GetScope returns the Scope field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AIAgentSchemaAttribute) GetScope() string {
	if o == nil || IsNil(o.Scope.Get()) {
		var ret string
		return ret
	}
	return *o.Scope.Get()
}

// GetScopeOk returns a tuple with the Scope field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *AIAgentSchemaAttribute) GetScopeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Scope.Get(), o.Scope.IsSet()
}

// HasScope returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasScope() bool {
	if o != nil && o.Scope.IsSet() {
		return true
	}

	return false
}

// SetScope gets a reference to the given NullableString and assigns it to the Scope field.
func (o *AIAgentSchemaAttribute) SetScope(v string) {
	o.Scope.Set(&v)
}

// SetScopeNil sets the value for Scope to be an explicit nil
func (o *AIAgentSchemaAttribute) SetScopeNil() {
	o.Scope.Set(nil)
}

// UnsetScope ensures that no value is present for Scope, not even an explicit nil
func (o *AIAgentSchemaAttribute) UnsetScope() {
	o.Scope.Unset()
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *AIAgentSchemaAttribute) GetTitle() string {
	if o == nil || IsNil(o.Title) {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaAttribute) GetTitleOk() (*string, bool) {
	if o == nil || IsNil(o.Title) {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasTitle() bool {
	if o != nil && !IsNil(o.Title) {
		return true
	}

	return false
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *AIAgentSchemaAttribute) SetTitle(v string) {
	o.Title = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *AIAgentSchemaAttribute) GetType() string {
	if o == nil || IsNil(o.Type) {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentSchemaAttribute) GetTypeOk() (*string, bool) {
	if o == nil || IsNil(o.Type) {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *AIAgentSchemaAttribute) HasType() bool {
	if o != nil && !IsNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *AIAgentSchemaAttribute) SetType(v string) {
	o.Type = &v
}

func (o AIAgentSchemaAttribute) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentSchemaAttribute) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if o.Enum != nil {
		toSerialize["enum"] = o.Enum
	}
	if o.Master.IsSet() {
		toSerialize["master"] = o.Master.Get()
	}
	if o.MaxLength.IsSet() {
		toSerialize["maxLength"] = o.MaxLength.Get()
	}
	if o.MinLength.IsSet() {
		toSerialize["minLength"] = o.MinLength.Get()
	}
	if !IsNil(o.Mutability) {
		toSerialize["mutability"] = o.Mutability
	}
	if o.OneOf != nil {
		toSerialize["oneOf"] = o.OneOf
	}
	if o.Permissions != nil {
		toSerialize["permissions"] = o.Permissions
	}
	if o.Required.IsSet() {
		toSerialize["required"] = o.Required.Get()
	}
	if o.Scope.IsSet() {
		toSerialize["scope"] = o.Scope.Get()
	}
	if !IsNil(o.Title) {
		toSerialize["title"] = o.Title
	}
	if !IsNil(o.Type) {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentSchemaAttribute) UnmarshalJSON(data []byte) (err error) {
	varAIAgentSchemaAttribute := _AIAgentSchemaAttribute{}

	err = json.Unmarshal(data, &varAIAgentSchemaAttribute)

	if err != nil {
		return err
	}

	*o = AIAgentSchemaAttribute(varAIAgentSchemaAttribute)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "description")
		delete(additionalProperties, "enum")
		delete(additionalProperties, "master")
		delete(additionalProperties, "maxLength")
		delete(additionalProperties, "minLength")
		delete(additionalProperties, "mutability")
		delete(additionalProperties, "oneOf")
		delete(additionalProperties, "permissions")
		delete(additionalProperties, "required")
		delete(additionalProperties, "scope")
		delete(additionalProperties, "title")
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentSchemaAttribute struct {
	value *AIAgentSchemaAttribute
	isSet bool
}

func (v NullableAIAgentSchemaAttribute) Get() *AIAgentSchemaAttribute {
	return v.value
}

func (v *NullableAIAgentSchemaAttribute) Set(val *AIAgentSchemaAttribute) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentSchemaAttribute) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentSchemaAttribute) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentSchemaAttribute(val *AIAgentSchemaAttribute) *NullableAIAgentSchemaAttribute {
	return &NullableAIAgentSchemaAttribute{value: val, isSet: true}
}

func (v NullableAIAgentSchemaAttribute) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentSchemaAttribute) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
