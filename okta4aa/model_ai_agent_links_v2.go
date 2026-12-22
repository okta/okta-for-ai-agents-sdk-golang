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

// checks if the AIAgentLinksV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentLinksV2{}

// AIAgentLinksV2 struct for AIAgentLinksV2
type AIAgentLinksV2 struct {
	// Link to the associated providers
	Providers []string `json:"providers,omitempty"`
	// Link to the associated agent-to-agent (A2A) server resource
	ResourceServer *string `json:"resourceServer,omitempty"`
	// Link to delegation links for the AI agent
	DelegationLinks      *string `json:"delegationLinks,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentLinksV2 AIAgentLinksV2

// NewAIAgentLinksV2 instantiates a new AIAgentLinksV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentLinksV2() *AIAgentLinksV2 {
	this := AIAgentLinksV2{}
	return &this
}

// NewAIAgentLinksV2WithDefaults instantiates a new AIAgentLinksV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentLinksV2WithDefaults() *AIAgentLinksV2 {
	this := AIAgentLinksV2{}
	return &this
}

// GetProviders returns the Providers field value if set, zero value otherwise.
func (o *AIAgentLinksV2) GetProviders() []string {
	if o == nil || IsNil(o.Providers) {
		var ret []string
		return ret
	}
	return o.Providers
}

// GetProvidersOk returns a tuple with the Providers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentLinksV2) GetProvidersOk() ([]string, bool) {
	if o == nil || IsNil(o.Providers) {
		return nil, false
	}
	return o.Providers, true
}

// HasProviders returns a boolean if a field has been set.
func (o *AIAgentLinksV2) HasProviders() bool {
	if o != nil && !IsNil(o.Providers) {
		return true
	}

	return false
}

// SetProviders gets a reference to the given []string and assigns it to the Providers field.
func (o *AIAgentLinksV2) SetProviders(v []string) {
	o.Providers = v
}

// GetResourceServer returns the ResourceServer field value if set, zero value otherwise.
func (o *AIAgentLinksV2) GetResourceServer() string {
	if o == nil || IsNil(o.ResourceServer) {
		var ret string
		return ret
	}
	return *o.ResourceServer
}

// GetResourceServerOk returns a tuple with the ResourceServer field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentLinksV2) GetResourceServerOk() (*string, bool) {
	if o == nil || IsNil(o.ResourceServer) {
		return nil, false
	}
	return o.ResourceServer, true
}

// HasResourceServer returns a boolean if a field has been set.
func (o *AIAgentLinksV2) HasResourceServer() bool {
	if o != nil && !IsNil(o.ResourceServer) {
		return true
	}

	return false
}

// SetResourceServer gets a reference to the given string and assigns it to the ResourceServer field.
func (o *AIAgentLinksV2) SetResourceServer(v string) {
	o.ResourceServer = &v
}

// GetDelegationLinks returns the DelegationLinks field value if set, zero value otherwise.
func (o *AIAgentLinksV2) GetDelegationLinks() string {
	if o == nil || IsNil(o.DelegationLinks) {
		var ret string
		return ret
	}
	return *o.DelegationLinks
}

// GetDelegationLinksOk returns a tuple with the DelegationLinks field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentLinksV2) GetDelegationLinksOk() (*string, bool) {
	if o == nil || IsNil(o.DelegationLinks) {
		return nil, false
	}
	return o.DelegationLinks, true
}

// HasDelegationLinks returns a boolean if a field has been set.
func (o *AIAgentLinksV2) HasDelegationLinks() bool {
	if o != nil && !IsNil(o.DelegationLinks) {
		return true
	}

	return false
}

// SetDelegationLinks gets a reference to the given string and assigns it to the DelegationLinks field.
func (o *AIAgentLinksV2) SetDelegationLinks(v string) {
	o.DelegationLinks = &v
}

func (o AIAgentLinksV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentLinksV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Providers) {
		toSerialize["providers"] = o.Providers
	}
	if !IsNil(o.ResourceServer) {
		toSerialize["resourceServer"] = o.ResourceServer
	}
	if !IsNil(o.DelegationLinks) {
		toSerialize["delegationLinks"] = o.DelegationLinks
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentLinksV2) UnmarshalJSON(data []byte) (err error) {
	varAIAgentLinksV2 := _AIAgentLinksV2{}

	err = json.Unmarshal(data, &varAIAgentLinksV2)

	if err != nil {
		return err
	}

	*o = AIAgentLinksV2(varAIAgentLinksV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "providers")
		delete(additionalProperties, "resourceServer")
		delete(additionalProperties, "delegationLinks")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentLinksV2 struct {
	value *AIAgentLinksV2
	isSet bool
}

func (v NullableAIAgentLinksV2) Get() *AIAgentLinksV2 {
	return v.value
}

func (v *NullableAIAgentLinksV2) Set(val *AIAgentLinksV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentLinksV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentLinksV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentLinksV2(val *AIAgentLinksV2) *NullableAIAgentLinksV2 {
	return &NullableAIAgentLinksV2{value: val, isSet: true}
}

func (v NullableAIAgentLinksV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentLinksV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
