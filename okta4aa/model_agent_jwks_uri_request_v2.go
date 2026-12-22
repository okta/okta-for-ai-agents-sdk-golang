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

// checks if the AgentJwksUriRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentJwksUriRequestV2{}

// AgentJwksUriRequestV2 Request to store or update the external JWKS URI for an AI agent.
type AgentJwksUriRequestV2 struct {
	// URI of the external JWKS endpoint.
	JwksUri              string `json:"jwks_uri"`
	AdditionalProperties map[string]interface{}
}

type _AgentJwksUriRequestV2 AgentJwksUriRequestV2

// NewAgentJwksUriRequestV2 instantiates a new AgentJwksUriRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentJwksUriRequestV2(jwksUri string) *AgentJwksUriRequestV2 {
	this := AgentJwksUriRequestV2{}
	this.JwksUri = jwksUri
	return &this
}

// NewAgentJwksUriRequestV2WithDefaults instantiates a new AgentJwksUriRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentJwksUriRequestV2WithDefaults() *AgentJwksUriRequestV2 {
	this := AgentJwksUriRequestV2{}
	return &this
}

// GetJwksUri returns the JwksUri field value
func (o *AgentJwksUriRequestV2) GetJwksUri() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.JwksUri
}

// GetJwksUriOk returns a tuple with the JwksUri field value
// and a boolean to check if the value has been set.
func (o *AgentJwksUriRequestV2) GetJwksUriOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.JwksUri, true
}

// SetJwksUri sets field value
func (o *AgentJwksUriRequestV2) SetJwksUri(v string) {
	o.JwksUri = v
}

func (o AgentJwksUriRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentJwksUriRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["jwks_uri"] = o.JwksUri

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentJwksUriRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"jwks_uri",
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

	varAgentJwksUriRequestV2 := _AgentJwksUriRequestV2{}

	err = json.Unmarshal(data, &varAgentJwksUriRequestV2)

	if err != nil {
		return err
	}

	*o = AgentJwksUriRequestV2(varAgentJwksUriRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "jwks_uri")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentJwksUriRequestV2 struct {
	value *AgentJwksUriRequestV2
	isSet bool
}

func (v NullableAgentJwksUriRequestV2) Get() *AgentJwksUriRequestV2 {
	return v.value
}

func (v *NullableAgentJwksUriRequestV2) Set(val *AgentJwksUriRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentJwksUriRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentJwksUriRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentJwksUriRequestV2(val *AgentJwksUriRequestV2) *NullableAgentJwksUriRequestV2 {
	return &NullableAgentJwksUriRequestV2{value: val, isSet: true}
}

func (v NullableAgentJwksUriRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentJwksUriRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
