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
	"time"
)

// checks if the ResourceServerAuthorizationServerV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceServerAuthorizationServerV2{}

// ResourceServerAuthorizationServerV2 An authorization server. See the `type` property for how its metadata is sourced.
type ResourceServerAuthorizationServerV2 struct {
	// Timestamp when the authorization server was created
	Created time.Time `json:"created"`
	// Unique identifier for the authorization server
	Id string `json:"id"`
	// OAuth 2.0 issuer identifier for the authorization server
	Issuer string `json:"issuer"`
	// Timestamp when the authorization server was last updated
	LastUpdated time.Time                      `json:"lastUpdated"`
	Metadata    *AuthorizationServerMetadataV2 `json:"metadata,omitempty"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the authorization server
	Orn    string                      `json:"orn"`
	Status AuthorizationServerStatusV2 `json:"status"`
	// Okta Expression Language formula that computes the `sub` claim value for the ID-JAG token minted for this authorization server. It applies to every resource server linked to this authorization server. Only present when `protocolSupported` includes `IDENTITY_ASSERTION`.  Not returned for `OKTA_ORG` authorization servers. Okta sets the subject of the ID-JAG token for the Okta MCP Server, and you can't change it.
	SubjectMappingExpression *string                   `json:"subjectMappingExpression,omitempty"`
	Type                     AuthorizationServerTypeV2 `json:"type"`
	AdditionalProperties     map[string]interface{}
}

type _ResourceServerAuthorizationServerV2 ResourceServerAuthorizationServerV2

// NewResourceServerAuthorizationServerV2 instantiates a new ResourceServerAuthorizationServerV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceServerAuthorizationServerV2(created time.Time, id string, issuer string, lastUpdated time.Time, orn string, status AuthorizationServerStatusV2, type_ AuthorizationServerTypeV2) *ResourceServerAuthorizationServerV2 {
	this := ResourceServerAuthorizationServerV2{}
	this.Created = created
	this.Id = id
	this.Issuer = issuer
	this.LastUpdated = lastUpdated
	this.Orn = orn
	this.Status = status
	this.Type = type_
	return &this
}

// NewResourceServerAuthorizationServerV2WithDefaults instantiates a new ResourceServerAuthorizationServerV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceServerAuthorizationServerV2WithDefaults() *ResourceServerAuthorizationServerV2 {
	this := ResourceServerAuthorizationServerV2{}
	return &this
}

// GetCreated returns the Created field value
func (o *ResourceServerAuthorizationServerV2) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerV2) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *ResourceServerAuthorizationServerV2) SetCreated(v time.Time) {
	o.Created = v
}

// GetId returns the Id field value
func (o *ResourceServerAuthorizationServerV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *ResourceServerAuthorizationServerV2) SetId(v string) {
	o.Id = v
}

// GetIssuer returns the Issuer field value
func (o *ResourceServerAuthorizationServerV2) GetIssuer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Issuer
}

// GetIssuerOk returns a tuple with the Issuer field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerV2) GetIssuerOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Issuer, true
}

// SetIssuer sets field value
func (o *ResourceServerAuthorizationServerV2) SetIssuer(v string) {
	o.Issuer = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *ResourceServerAuthorizationServerV2) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerV2) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *ResourceServerAuthorizationServerV2) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *ResourceServerAuthorizationServerV2) GetMetadata() AuthorizationServerMetadataV2 {
	if o == nil || IsNil(o.Metadata) {
		var ret AuthorizationServerMetadataV2
		return ret
	}
	return *o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerV2) GetMetadataOk() (*AuthorizationServerMetadataV2, bool) {
	if o == nil || IsNil(o.Metadata) {
		return nil, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *ResourceServerAuthorizationServerV2) HasMetadata() bool {
	if o != nil && !IsNil(o.Metadata) {
		return true
	}

	return false
}

// SetMetadata gets a reference to the given AuthorizationServerMetadataV2 and assigns it to the Metadata field.
func (o *ResourceServerAuthorizationServerV2) SetMetadata(v AuthorizationServerMetadataV2) {
	o.Metadata = &v
}

// GetOrn returns the Orn field value
func (o *ResourceServerAuthorizationServerV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *ResourceServerAuthorizationServerV2) SetOrn(v string) {
	o.Orn = v
}

// GetStatus returns the Status field value
func (o *ResourceServerAuthorizationServerV2) GetStatus() AuthorizationServerStatusV2 {
	if o == nil {
		var ret AuthorizationServerStatusV2
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerV2) GetStatusOk() (*AuthorizationServerStatusV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *ResourceServerAuthorizationServerV2) SetStatus(v AuthorizationServerStatusV2) {
	o.Status = v
}

// GetSubjectMappingExpression returns the SubjectMappingExpression field value if set, zero value otherwise.
func (o *ResourceServerAuthorizationServerV2) GetSubjectMappingExpression() string {
	if o == nil || IsNil(o.SubjectMappingExpression) {
		var ret string
		return ret
	}
	return *o.SubjectMappingExpression
}

// GetSubjectMappingExpressionOk returns a tuple with the SubjectMappingExpression field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerV2) GetSubjectMappingExpressionOk() (*string, bool) {
	if o == nil || IsNil(o.SubjectMappingExpression) {
		return nil, false
	}
	return o.SubjectMappingExpression, true
}

// HasSubjectMappingExpression returns a boolean if a field has been set.
func (o *ResourceServerAuthorizationServerV2) HasSubjectMappingExpression() bool {
	if o != nil && !IsNil(o.SubjectMappingExpression) {
		return true
	}

	return false
}

// SetSubjectMappingExpression gets a reference to the given string and assigns it to the SubjectMappingExpression field.
func (o *ResourceServerAuthorizationServerV2) SetSubjectMappingExpression(v string) {
	o.SubjectMappingExpression = &v
}

// GetType returns the Type field value
func (o *ResourceServerAuthorizationServerV2) GetType() AuthorizationServerTypeV2 {
	if o == nil {
		var ret AuthorizationServerTypeV2
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ResourceServerAuthorizationServerV2) GetTypeOk() (*AuthorizationServerTypeV2, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *ResourceServerAuthorizationServerV2) SetType(v AuthorizationServerTypeV2) {
	o.Type = v
}

func (o ResourceServerAuthorizationServerV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceServerAuthorizationServerV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsZero(o.Issuer) {
		toSerialize["issuer"] = o.Issuer
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	if !IsNil(o.Metadata) {
		toSerialize["metadata"] = o.Metadata
	}
	if !IsZero(o.Orn) {
		toSerialize["orn"] = o.Orn
	}
	if !IsZero(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !IsNil(o.SubjectMappingExpression) {
		toSerialize["subjectMappingExpression"] = o.SubjectMappingExpression
	}
	if !IsZero(o.Type) {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceServerAuthorizationServerV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"created",
		"id",
		"issuer",
		"lastUpdated",
		"orn",
		"status",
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

	varResourceServerAuthorizationServerV2 := _ResourceServerAuthorizationServerV2{}

	err = json.Unmarshal(data, &varResourceServerAuthorizationServerV2)

	if err != nil {
		return err
	}

	*o = ResourceServerAuthorizationServerV2(varResourceServerAuthorizationServerV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "created")
		delete(additionalProperties, "id")
		delete(additionalProperties, "issuer")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "metadata")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "status")
		delete(additionalProperties, "subjectMappingExpression")
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceServerAuthorizationServerV2 struct {
	value *ResourceServerAuthorizationServerV2
	isSet bool
}

func (v NullableResourceServerAuthorizationServerV2) Get() *ResourceServerAuthorizationServerV2 {
	return v.value
}

func (v *NullableResourceServerAuthorizationServerV2) Set(val *ResourceServerAuthorizationServerV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceServerAuthorizationServerV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceServerAuthorizationServerV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceServerAuthorizationServerV2(val *ResourceServerAuthorizationServerV2) *NullableResourceServerAuthorizationServerV2 {
	return &NullableResourceServerAuthorizationServerV2{value: val, isSet: true}
}

func (v NullableResourceServerAuthorizationServerV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceServerAuthorizationServerV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
