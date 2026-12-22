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

// checks if the CreateAIAgentRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateAIAgentRequestV2{}

// CreateAIAgentRequestV2 struct for CreateAIAgentRequestV2
type CreateAIAgentRequestV2 struct {
	Profile AIAgentProfile `json:"profile"`
	// The resource URL for the agent-to-agent (A2A) server associated with this AI agent. When provided, an A2A resource server is automatically created for this agent. This field is immutable after creation.
	ResourceUrl          *string                                  `json:"resourceUrl,omitempty"`
	SignOnProvider       *WorkloadPrincipalSignOnProviderRequest  `json:"signOnProvider,omitempty"`
	OauthClient          *WorkloadPrincipalOAuthClientCimdRequest `json:"oauthClient,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _CreateAIAgentRequestV2 CreateAIAgentRequestV2

// NewCreateAIAgentRequestV2 instantiates a new CreateAIAgentRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateAIAgentRequestV2(profile AIAgentProfile) *CreateAIAgentRequestV2 {
	this := CreateAIAgentRequestV2{}
	this.Profile = profile
	return &this
}

// NewCreateAIAgentRequestV2WithDefaults instantiates a new CreateAIAgentRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateAIAgentRequestV2WithDefaults() *CreateAIAgentRequestV2 {
	this := CreateAIAgentRequestV2{}
	return &this
}

// GetProfile returns the Profile field value
func (o *CreateAIAgentRequestV2) GetProfile() AIAgentProfile {
	if o == nil {
		var ret AIAgentProfile
		return ret
	}

	return o.Profile
}

// GetProfileOk returns a tuple with the Profile field value
// and a boolean to check if the value has been set.
func (o *CreateAIAgentRequestV2) GetProfileOk() (*AIAgentProfile, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Profile, true
}

// SetProfile sets field value
func (o *CreateAIAgentRequestV2) SetProfile(v AIAgentProfile) {
	o.Profile = v
}

// GetResourceUrl returns the ResourceUrl field value if set, zero value otherwise.
func (o *CreateAIAgentRequestV2) GetResourceUrl() string {
	if o == nil || IsNil(o.ResourceUrl) {
		var ret string
		return ret
	}
	return *o.ResourceUrl
}

// GetResourceUrlOk returns a tuple with the ResourceUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateAIAgentRequestV2) GetResourceUrlOk() (*string, bool) {
	if o == nil || IsNil(o.ResourceUrl) {
		return nil, false
	}
	return o.ResourceUrl, true
}

// HasResourceUrl returns a boolean if a field has been set.
func (o *CreateAIAgentRequestV2) HasResourceUrl() bool {
	if o != nil && !IsNil(o.ResourceUrl) {
		return true
	}

	return false
}

// SetResourceUrl gets a reference to the given string and assigns it to the ResourceUrl field.
func (o *CreateAIAgentRequestV2) SetResourceUrl(v string) {
	o.ResourceUrl = &v
}

// GetSignOnProvider returns the SignOnProvider field value if set, zero value otherwise.
func (o *CreateAIAgentRequestV2) GetSignOnProvider() WorkloadPrincipalSignOnProviderRequest {
	if o == nil || IsNil(o.SignOnProvider) {
		var ret WorkloadPrincipalSignOnProviderRequest
		return ret
	}
	return *o.SignOnProvider
}

// GetSignOnProviderOk returns a tuple with the SignOnProvider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateAIAgentRequestV2) GetSignOnProviderOk() (*WorkloadPrincipalSignOnProviderRequest, bool) {
	if o == nil || IsNil(o.SignOnProvider) {
		return nil, false
	}
	return o.SignOnProvider, true
}

// HasSignOnProvider returns a boolean if a field has been set.
func (o *CreateAIAgentRequestV2) HasSignOnProvider() bool {
	if o != nil && !IsNil(o.SignOnProvider) {
		return true
	}

	return false
}

// SetSignOnProvider gets a reference to the given WorkloadPrincipalSignOnProviderRequest and assigns it to the SignOnProvider field.
func (o *CreateAIAgentRequestV2) SetSignOnProvider(v WorkloadPrincipalSignOnProviderRequest) {
	o.SignOnProvider = &v
}

// GetOauthClient returns the OauthClient field value if set, zero value otherwise.
func (o *CreateAIAgentRequestV2) GetOauthClient() WorkloadPrincipalOAuthClientCimdRequest {
	if o == nil || IsNil(o.OauthClient) {
		var ret WorkloadPrincipalOAuthClientCimdRequest
		return ret
	}
	return *o.OauthClient
}

// GetOauthClientOk returns a tuple with the OauthClient field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateAIAgentRequestV2) GetOauthClientOk() (*WorkloadPrincipalOAuthClientCimdRequest, bool) {
	if o == nil || IsNil(o.OauthClient) {
		return nil, false
	}
	return o.OauthClient, true
}

// HasOauthClient returns a boolean if a field has been set.
func (o *CreateAIAgentRequestV2) HasOauthClient() bool {
	if o != nil && !IsNil(o.OauthClient) {
		return true
	}

	return false
}

// SetOauthClient gets a reference to the given WorkloadPrincipalOAuthClientCimdRequest and assigns it to the OauthClient field.
func (o *CreateAIAgentRequestV2) SetOauthClient(v WorkloadPrincipalOAuthClientCimdRequest) {
	o.OauthClient = &v
}

func (o CreateAIAgentRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o CreateAIAgentRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["profile"] = o.Profile
	if !IsNil(o.ResourceUrl) {
		toSerialize["resourceUrl"] = o.ResourceUrl
	}
	if !IsNil(o.SignOnProvider) {
		toSerialize["signOnProvider"] = o.SignOnProvider
	}
	if !IsNil(o.OauthClient) {
		toSerialize["oauthClient"] = o.OauthClient
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CreateAIAgentRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"profile",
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

	varCreateAIAgentRequestV2 := _CreateAIAgentRequestV2{}

	err = json.Unmarshal(data, &varCreateAIAgentRequestV2)

	if err != nil {
		return err
	}

	*o = CreateAIAgentRequestV2(varCreateAIAgentRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "profile")
		delete(additionalProperties, "resourceUrl")
		delete(additionalProperties, "signOnProvider")
		delete(additionalProperties, "oauthClient")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCreateAIAgentRequestV2 struct {
	value *CreateAIAgentRequestV2
	isSet bool
}

func (v NullableCreateAIAgentRequestV2) Get() *CreateAIAgentRequestV2 {
	return v.value
}

func (v *NullableCreateAIAgentRequestV2) Set(val *CreateAIAgentRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateAIAgentRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateAIAgentRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateAIAgentRequestV2(val *CreateAIAgentRequestV2) *NullableCreateAIAgentRequestV2 {
	return &NullableCreateAIAgentRequestV2{value: val, isSet: true}
}

func (v NullableCreateAIAgentRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateAIAgentRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
