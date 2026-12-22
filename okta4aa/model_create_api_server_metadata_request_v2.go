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

// checks if the CreateApiServerMetadataRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateApiServerMetadataRequestV2{}

// CreateApiServerMetadataRequestV2 Metadata for the API server
type CreateApiServerMetadataRequestV2 struct {
	App *ApiServerAppV2 `json:"app,omitempty"`
	// Description of the API server
	Description *string `json:"description,omitempty"`
	// Human-readable display name for the API server
	DisplayName *string `json:"displayName,omitempty"`
	// The OAuth 2.0 scopes that the API server supports. Provide these when you manually register an API server.
	ScopesSupported      []string `json:"scopesSupported,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _CreateApiServerMetadataRequestV2 CreateApiServerMetadataRequestV2

// NewCreateApiServerMetadataRequestV2 instantiates a new CreateApiServerMetadataRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateApiServerMetadataRequestV2() *CreateApiServerMetadataRequestV2 {
	this := CreateApiServerMetadataRequestV2{}
	return &this
}

// NewCreateApiServerMetadataRequestV2WithDefaults instantiates a new CreateApiServerMetadataRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateApiServerMetadataRequestV2WithDefaults() *CreateApiServerMetadataRequestV2 {
	this := CreateApiServerMetadataRequestV2{}
	return &this
}

// GetApp returns the App field value if set, zero value otherwise.
func (o *CreateApiServerMetadataRequestV2) GetApp() ApiServerAppV2 {
	if o == nil || IsNil(o.App) {
		var ret ApiServerAppV2
		return ret
	}
	return *o.App
}

// GetAppOk returns a tuple with the App field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateApiServerMetadataRequestV2) GetAppOk() (*ApiServerAppV2, bool) {
	if o == nil || IsNil(o.App) {
		return nil, false
	}
	return o.App, true
}

// HasApp returns a boolean if a field has been set.
func (o *CreateApiServerMetadataRequestV2) HasApp() bool {
	if o != nil && !IsNil(o.App) {
		return true
	}

	return false
}

// SetApp gets a reference to the given ApiServerAppV2 and assigns it to the App field.
func (o *CreateApiServerMetadataRequestV2) SetApp(v ApiServerAppV2) {
	o.App = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CreateApiServerMetadataRequestV2) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateApiServerMetadataRequestV2) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CreateApiServerMetadataRequestV2) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CreateApiServerMetadataRequestV2) SetDescription(v string) {
	o.Description = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *CreateApiServerMetadataRequestV2) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateApiServerMetadataRequestV2) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *CreateApiServerMetadataRequestV2) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *CreateApiServerMetadataRequestV2) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetScopesSupported returns the ScopesSupported field value if set, zero value otherwise.
func (o *CreateApiServerMetadataRequestV2) GetScopesSupported() []string {
	if o == nil || IsNil(o.ScopesSupported) {
		var ret []string
		return ret
	}
	return o.ScopesSupported
}

// GetScopesSupportedOk returns a tuple with the ScopesSupported field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateApiServerMetadataRequestV2) GetScopesSupportedOk() ([]string, bool) {
	if o == nil || IsNil(o.ScopesSupported) {
		return nil, false
	}
	return o.ScopesSupported, true
}

// HasScopesSupported returns a boolean if a field has been set.
func (o *CreateApiServerMetadataRequestV2) HasScopesSupported() bool {
	if o != nil && !IsNil(o.ScopesSupported) {
		return true
	}

	return false
}

// SetScopesSupported gets a reference to the given []string and assigns it to the ScopesSupported field.
func (o *CreateApiServerMetadataRequestV2) SetScopesSupported(v []string) {
	o.ScopesSupported = v
}

func (o CreateApiServerMetadataRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateApiServerMetadataRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.App) {
		toSerialize["app"] = o.App
	}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.DisplayName) {
		toSerialize["displayName"] = o.DisplayName
	}
	if !IsNil(o.ScopesSupported) {
		toSerialize["scopesSupported"] = o.ScopesSupported
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CreateApiServerMetadataRequestV2) UnmarshalJSON(data []byte) (err error) {
	varCreateApiServerMetadataRequestV2 := _CreateApiServerMetadataRequestV2{}

	err = json.Unmarshal(data, &varCreateApiServerMetadataRequestV2)

	if err != nil {
		return err
	}

	*o = CreateApiServerMetadataRequestV2(varCreateApiServerMetadataRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "app")
		delete(additionalProperties, "description")
		delete(additionalProperties, "displayName")
		delete(additionalProperties, "scopesSupported")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCreateApiServerMetadataRequestV2 struct {
	value *CreateApiServerMetadataRequestV2
	isSet bool
}

func (v NullableCreateApiServerMetadataRequestV2) Get() *CreateApiServerMetadataRequestV2 {
	return v.value
}

func (v *NullableCreateApiServerMetadataRequestV2) Set(val *CreateApiServerMetadataRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateApiServerMetadataRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateApiServerMetadataRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateApiServerMetadataRequestV2(val *CreateApiServerMetadataRequestV2) *NullableCreateApiServerMetadataRequestV2 {
	return &NullableCreateApiServerMetadataRequestV2{value: val, isSet: true}
}

func (v NullableCreateApiServerMetadataRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateApiServerMetadataRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
