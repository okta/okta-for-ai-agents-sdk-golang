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

// checks if the AgentGatewayServerResource type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentGatewayServerResource{}

// AgentGatewayServerResource struct for AgentGatewayServerResource
type AgentGatewayServerResource struct {
	// Timestamp when the agent gateway was created
	Created time.Time `json:"created"`
	// Unique identifier for the agent gateway
	Id string `json:"id"`
	// Timestamp when the agent gateway was last updated
	LastUpdated time.Time `json:"lastUpdated"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the agent gateway
	Orn     string              `json:"orn"`
	Profile AgentGatewayProfile `json:"profile"`
	// Current lifecycle status of the agent gateway
	Status string `json:"status"`
	// Admin-controlled URI path suffix uniquely identifying this agent gateway. Okta uses it to construct the resource URL at runtime.
	ResourcePath string `json:"resourcePath" validate:"regexp=^[a-zA-Z0-9\\\\-._~]+$"`
	// Fully resolved URL of the agent gateway resource
	ResourceUrl          string                              `json:"resourceUrl"`
	Embedded             *AgentGatewayServerResourceEmbedded `json:"_embedded,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentGatewayServerResource AgentGatewayServerResource

// NewAgentGatewayServerResource instantiates a new AgentGatewayServerResource object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentGatewayServerResource(created time.Time, id string, lastUpdated time.Time, orn string, profile AgentGatewayProfile, status string, resourcePath string, resourceUrl string) *AgentGatewayServerResource {
	this := AgentGatewayServerResource{}
	this.Created = created
	this.Id = id
	this.LastUpdated = lastUpdated
	this.Orn = orn
	this.Profile = profile
	this.Status = status
	this.ResourcePath = resourcePath
	this.ResourceUrl = resourceUrl
	return &this
}

// NewAgentGatewayServerResourceWithDefaults instantiates a new AgentGatewayServerResource object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentGatewayServerResourceWithDefaults() *AgentGatewayServerResource {
	this := AgentGatewayServerResource{}
	return &this
}

// GetCreated returns the Created field value
func (o *AgentGatewayServerResource) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResource) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value
func (o *AgentGatewayServerResource) SetCreated(v time.Time) {
	o.Created = v
}

// GetId returns the Id field value
func (o *AgentGatewayServerResource) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResource) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AgentGatewayServerResource) SetId(v string) {
	o.Id = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *AgentGatewayServerResource) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResource) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *AgentGatewayServerResource) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetOrn returns the Orn field value
func (o *AgentGatewayServerResource) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResource) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *AgentGatewayServerResource) SetOrn(v string) {
	o.Orn = v
}

// GetProfile returns the Profile field value
func (o *AgentGatewayServerResource) GetProfile() AgentGatewayProfile {
	if o == nil {
		var ret AgentGatewayProfile
		return ret
	}

	return o.Profile
}

// GetProfileOk returns a tuple with the Profile field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResource) GetProfileOk() (*AgentGatewayProfile, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Profile, true
}

// SetProfile sets field value
func (o *AgentGatewayServerResource) SetProfile(v AgentGatewayProfile) {
	o.Profile = v
}

// GetStatus returns the Status field value
func (o *AgentGatewayServerResource) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResource) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *AgentGatewayServerResource) SetStatus(v string) {
	o.Status = v
}

// GetResourcePath returns the ResourcePath field value
func (o *AgentGatewayServerResource) GetResourcePath() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourcePath
}

// GetResourcePathOk returns a tuple with the ResourcePath field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResource) GetResourcePathOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourcePath, true
}

// SetResourcePath sets field value
func (o *AgentGatewayServerResource) SetResourcePath(v string) {
	o.ResourcePath = v
}

// GetResourceUrl returns the ResourceUrl field value
func (o *AgentGatewayServerResource) GetResourceUrl() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ResourceUrl
}

// GetResourceUrlOk returns a tuple with the ResourceUrl field value
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResource) GetResourceUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceUrl, true
}

// SetResourceUrl sets field value
func (o *AgentGatewayServerResource) SetResourceUrl(v string) {
	o.ResourceUrl = v
}

// GetEmbedded returns the Embedded field value if set, zero value otherwise.
func (o *AgentGatewayServerResource) GetEmbedded() AgentGatewayServerResourceEmbedded {
	if o == nil || IsNil(o.Embedded) {
		var ret AgentGatewayServerResourceEmbedded
		return ret
	}
	return *o.Embedded
}

// GetEmbeddedOk returns a tuple with the Embedded field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentGatewayServerResource) GetEmbeddedOk() (*AgentGatewayServerResourceEmbedded, bool) {
	if o == nil || IsNil(o.Embedded) {
		return nil, false
	}
	return o.Embedded, true
}

// HasEmbedded returns a boolean if a field has been set.
func (o *AgentGatewayServerResource) HasEmbedded() bool {
	if o != nil && !IsNil(o.Embedded) {
		return true
	}

	return false
}

// SetEmbedded gets a reference to the given AgentGatewayServerResourceEmbedded and assigns it to the Embedded field.
func (o *AgentGatewayServerResource) SetEmbedded(v AgentGatewayServerResourceEmbedded) {
	o.Embedded = &v
}

func (o AgentGatewayServerResource) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentGatewayServerResource) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsZero(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsZero(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsZero(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	if !IsZero(o.Orn) {
		toSerialize["orn"] = o.Orn
	}
	toSerialize["profile"] = o.Profile
	toSerialize["status"] = o.Status
	toSerialize["resourcePath"] = o.ResourcePath
	if !IsZero(o.ResourceUrl) {
		toSerialize["resourceUrl"] = o.ResourceUrl
	}
	if !IsNil(o.Embedded) {
		toSerialize["_embedded"] = o.Embedded
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentGatewayServerResource) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"created",
		"id",
		"lastUpdated",
		"orn",
		"profile",
		"status",
		"resourcePath",
		"resourceUrl",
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

	varAgentGatewayServerResource := _AgentGatewayServerResource{}

	err = json.Unmarshal(data, &varAgentGatewayServerResource)

	if err != nil {
		return err
	}

	*o = AgentGatewayServerResource(varAgentGatewayServerResource)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "created")
		delete(additionalProperties, "id")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "orn")
		delete(additionalProperties, "profile")
		delete(additionalProperties, "status")
		delete(additionalProperties, "resourcePath")
		delete(additionalProperties, "resourceUrl")
		delete(additionalProperties, "_embedded")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentGatewayServerResource struct {
	value *AgentGatewayServerResource
	isSet bool
}

func (v NullableAgentGatewayServerResource) Get() *AgentGatewayServerResource {
	return v.value
}

func (v *NullableAgentGatewayServerResource) Set(val *AgentGatewayServerResource) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentGatewayServerResource) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentGatewayServerResource) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentGatewayServerResource(val *AgentGatewayServerResource) *NullableAgentGatewayServerResource {
	return &NullableAgentGatewayServerResource{value: val, isSet: true}
}

func (v NullableAgentGatewayServerResource) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentGatewayServerResource) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
