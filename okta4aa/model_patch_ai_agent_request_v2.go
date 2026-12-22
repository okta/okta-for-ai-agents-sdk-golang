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

// checks if the PatchAIAgentRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &PatchAIAgentRequestV2{}

// PatchAIAgentRequestV2 JSON Merge Patch for AI agent
type PatchAIAgentRequestV2 struct {
	Profile *PatchAIAgentProfile `json:"profile,omitempty"`
	// The resource URL for the agent-to-agent (A2A) server that is associated with this AI agent. When provided, an A2A resource server is automatically created for this agent. This field can only be set once, and only for agents that don't already have an associated A2A server.
	ResourceUrl          NullableString                                      `json:"resourceUrl,omitempty"`
	SignOnProvider       NullablePatchWorkloadPrincipalSignOnProviderRequest `json:"signOnProvider,omitempty"`
	OauthClient          *WorkloadPrincipalOAuthClientCimdRequest            `json:"oauthClient,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _PatchAIAgentRequestV2 PatchAIAgentRequestV2

// NewPatchAIAgentRequestV2 instantiates a new PatchAIAgentRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPatchAIAgentRequestV2() *PatchAIAgentRequestV2 {
	this := PatchAIAgentRequestV2{}
	return &this
}

// NewPatchAIAgentRequestV2WithDefaults instantiates a new PatchAIAgentRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPatchAIAgentRequestV2WithDefaults() *PatchAIAgentRequestV2 {
	this := PatchAIAgentRequestV2{}
	return &this
}

// GetProfile returns the Profile field value if set, zero value otherwise.
func (o *PatchAIAgentRequestV2) GetProfile() PatchAIAgentProfile {
	if o == nil || IsNil(o.Profile) {
		var ret PatchAIAgentProfile
		return ret
	}
	return *o.Profile
}

// GetProfileOk returns a tuple with the Profile field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchAIAgentRequestV2) GetProfileOk() (*PatchAIAgentProfile, bool) {
	if o == nil || IsNil(o.Profile) {
		return nil, false
	}
	return o.Profile, true
}

// HasProfile returns a boolean if a field has been set.
func (o *PatchAIAgentRequestV2) HasProfile() bool {
	if o != nil && !IsNil(o.Profile) {
		return true
	}

	return false
}

// SetProfile gets a reference to the given PatchAIAgentProfile and assigns it to the Profile field.
func (o *PatchAIAgentRequestV2) SetProfile(v PatchAIAgentProfile) {
	o.Profile = &v
}

// GetResourceUrl returns the ResourceUrl field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *PatchAIAgentRequestV2) GetResourceUrl() string {
	if o == nil || IsNil(o.ResourceUrl.Get()) {
		var ret string
		return ret
	}
	return *o.ResourceUrl.Get()
}

// GetResourceUrlOk returns a tuple with the ResourceUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *PatchAIAgentRequestV2) GetResourceUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ResourceUrl.Get(), o.ResourceUrl.IsSet()
}

// HasResourceUrl returns a boolean if a field has been set.
func (o *PatchAIAgentRequestV2) HasResourceUrl() bool {
	if o != nil && o.ResourceUrl.IsSet() {
		return true
	}

	return false
}

// SetResourceUrl gets a reference to the given NullableString and assigns it to the ResourceUrl field.
func (o *PatchAIAgentRequestV2) SetResourceUrl(v string) {
	o.ResourceUrl.Set(&v)
}

// SetResourceUrlNil sets the value for ResourceUrl to be an explicit nil
func (o *PatchAIAgentRequestV2) SetResourceUrlNil() {
	o.ResourceUrl.Set(nil)
}

// UnsetResourceUrl ensures that no value is present for ResourceUrl, not even an explicit nil
func (o *PatchAIAgentRequestV2) UnsetResourceUrl() {
	o.ResourceUrl.Unset()
}

// GetSignOnProvider returns the SignOnProvider field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *PatchAIAgentRequestV2) GetSignOnProvider() PatchWorkloadPrincipalSignOnProviderRequest {
	if o == nil || IsNil(o.SignOnProvider.Get()) {
		var ret PatchWorkloadPrincipalSignOnProviderRequest
		return ret
	}
	return *o.SignOnProvider.Get()
}

// GetSignOnProviderOk returns a tuple with the SignOnProvider field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *PatchAIAgentRequestV2) GetSignOnProviderOk() (*PatchWorkloadPrincipalSignOnProviderRequest, bool) {
	if o == nil {
		return nil, false
	}
	return o.SignOnProvider.Get(), o.SignOnProvider.IsSet()
}

// HasSignOnProvider returns a boolean if a field has been set.
func (o *PatchAIAgentRequestV2) HasSignOnProvider() bool {
	if o != nil && o.SignOnProvider.IsSet() {
		return true
	}

	return false
}

// SetSignOnProvider gets a reference to the given NullablePatchWorkloadPrincipalSignOnProviderRequest and assigns it to the SignOnProvider field.
func (o *PatchAIAgentRequestV2) SetSignOnProvider(v PatchWorkloadPrincipalSignOnProviderRequest) {
	o.SignOnProvider.Set(&v)
}

// SetSignOnProviderNil sets the value for SignOnProvider to be an explicit nil
func (o *PatchAIAgentRequestV2) SetSignOnProviderNil() {
	o.SignOnProvider.Set(nil)
}

// UnsetSignOnProvider ensures that no value is present for SignOnProvider, not even an explicit nil
func (o *PatchAIAgentRequestV2) UnsetSignOnProvider() {
	o.SignOnProvider.Unset()
}

// GetOauthClient returns the OauthClient field value if set, zero value otherwise.
func (o *PatchAIAgentRequestV2) GetOauthClient() WorkloadPrincipalOAuthClientCimdRequest {
	if o == nil || IsNil(o.OauthClient) {
		var ret WorkloadPrincipalOAuthClientCimdRequest
		return ret
	}
	return *o.OauthClient
}

// GetOauthClientOk returns a tuple with the OauthClient field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PatchAIAgentRequestV2) GetOauthClientOk() (*WorkloadPrincipalOAuthClientCimdRequest, bool) {
	if o == nil || IsNil(o.OauthClient) {
		return nil, false
	}
	return o.OauthClient, true
}

// HasOauthClient returns a boolean if a field has been set.
func (o *PatchAIAgentRequestV2) HasOauthClient() bool {
	if o != nil && !IsNil(o.OauthClient) {
		return true
	}

	return false
}

// SetOauthClient gets a reference to the given WorkloadPrincipalOAuthClientCimdRequest and assigns it to the OauthClient field.
func (o *PatchAIAgentRequestV2) SetOauthClient(v WorkloadPrincipalOAuthClientCimdRequest) {
	o.OauthClient = &v
}

func (o PatchAIAgentRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o PatchAIAgentRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Profile) {
		toSerialize["profile"] = o.Profile
	}
	if o.ResourceUrl.IsSet() {
		toSerialize["resourceUrl"] = o.ResourceUrl.Get()
	}
	if o.SignOnProvider.IsSet() {
		toSerialize["signOnProvider"] = o.SignOnProvider.Get()
	}
	if !IsNil(o.OauthClient) {
		toSerialize["oauthClient"] = o.OauthClient
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *PatchAIAgentRequestV2) UnmarshalJSON(data []byte) (err error) {
	varPatchAIAgentRequestV2 := _PatchAIAgentRequestV2{}

	err = json.Unmarshal(data, &varPatchAIAgentRequestV2)

	if err != nil {
		return err
	}

	*o = PatchAIAgentRequestV2(varPatchAIAgentRequestV2)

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

type NullablePatchAIAgentRequestV2 struct {
	value *PatchAIAgentRequestV2
	isSet bool
}

func (v NullablePatchAIAgentRequestV2) Get() *PatchAIAgentRequestV2 {
	return v.value
}

func (v *NullablePatchAIAgentRequestV2) Set(val *PatchAIAgentRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchAIAgentRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchAIAgentRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchAIAgentRequestV2(val *PatchAIAgentRequestV2) *NullablePatchAIAgentRequestV2 {
	return &NullablePatchAIAgentRequestV2{value: val, isSet: true}
}

func (v NullablePatchAIAgentRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchAIAgentRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
