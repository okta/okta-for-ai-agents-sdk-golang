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

// checks if the WorkloadPrincipalOAuthClientCimdRequest type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &WorkloadPrincipalOAuthClientCimdRequest{}

// WorkloadPrincipalOAuthClientCimdRequest Registers the AI agent as a CIMD OAuth client, using a hosted metadata URL as the client identity. When provided, Okta creates a CIMD client entity and binding instead of an Okta-hosted client app. You can combine it with `signOnProvider: { type: EXISTING_APP, appInstanceId: \"...\" }` to bind the CIMD agent to an existing OIDC app instance. When combined with EXISTING_APP, omit `clientIdMatchPattern`. The agent adopts the existing app's CIMD identity.
type WorkloadPrincipalOAuthClientCimdRequest struct {
	// The HTTPS URL of the agent's Client ID Metadata Document (CIMD). This URL is used as the agent's OAuth `client_id` at the token endpoint and is returned in `oauthClient.clientId` on subsequent GET requests. Required when the value of `signOnProvider` is `NEW_OIDC_APP` or there's no value. Omit it when `signOnProvider` is `EXISTING_APP`. The agent adopts the existing app's CIMD identity instead.
	ClientIdMatchPattern *string `json:"clientIdMatchPattern,omitempty"`
	// OAuth client type. Must be `CIMD` for CIMD-based agent registration. This field is immutable after creation. Required when the value of `signOnProvider`  is `NEW_OIDC_APP` or there's no value. Omit it when `signOnProvider` is `EXISTING_APP`.  The agent adopts the existing app's CIMD identity instead.
	Type                 *string `json:"type,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _WorkloadPrincipalOAuthClientCimdRequest WorkloadPrincipalOAuthClientCimdRequest

// NewWorkloadPrincipalOAuthClientCimdRequest instantiates a new WorkloadPrincipalOAuthClientCimdRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewWorkloadPrincipalOAuthClientCimdRequest() *WorkloadPrincipalOAuthClientCimdRequest {
	this := WorkloadPrincipalOAuthClientCimdRequest{}
	return &this
}

// NewWorkloadPrincipalOAuthClientCimdRequestWithDefaults instantiates a new WorkloadPrincipalOAuthClientCimdRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewWorkloadPrincipalOAuthClientCimdRequestWithDefaults() *WorkloadPrincipalOAuthClientCimdRequest {
	this := WorkloadPrincipalOAuthClientCimdRequest{}
	return &this
}

// GetClientIdMatchPattern returns the ClientIdMatchPattern field value if set, zero value otherwise.
func (o *WorkloadPrincipalOAuthClientCimdRequest) GetClientIdMatchPattern() string {
	if o == nil || IsNil(o.ClientIdMatchPattern) {
		var ret string
		return ret
	}
	return *o.ClientIdMatchPattern
}

// GetClientIdMatchPatternOk returns a tuple with the ClientIdMatchPattern field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WorkloadPrincipalOAuthClientCimdRequest) GetClientIdMatchPatternOk() (*string, bool) {
	if o == nil || IsNil(o.ClientIdMatchPattern) {
		return nil, false
	}
	return o.ClientIdMatchPattern, true
}

// HasClientIdMatchPattern returns a boolean if a field has been set.
func (o *WorkloadPrincipalOAuthClientCimdRequest) HasClientIdMatchPattern() bool {
	if o != nil && !IsNil(o.ClientIdMatchPattern) {
		return true
	}

	return false
}

// SetClientIdMatchPattern gets a reference to the given string and assigns it to the ClientIdMatchPattern field.
func (o *WorkloadPrincipalOAuthClientCimdRequest) SetClientIdMatchPattern(v string) {
	o.ClientIdMatchPattern = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *WorkloadPrincipalOAuthClientCimdRequest) GetType() string {
	if o == nil || IsNil(o.Type) {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WorkloadPrincipalOAuthClientCimdRequest) GetTypeOk() (*string, bool) {
	if o == nil || IsNil(o.Type) {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *WorkloadPrincipalOAuthClientCimdRequest) HasType() bool {
	if o != nil && !IsNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *WorkloadPrincipalOAuthClientCimdRequest) SetType(v string) {
	o.Type = &v
}

func (o WorkloadPrincipalOAuthClientCimdRequest) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o WorkloadPrincipalOAuthClientCimdRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ClientIdMatchPattern) {
		toSerialize["clientIdMatchPattern"] = o.ClientIdMatchPattern
	}
	if !IsNil(o.Type) {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *WorkloadPrincipalOAuthClientCimdRequest) UnmarshalJSON(data []byte) (err error) {
	varWorkloadPrincipalOAuthClientCimdRequest := _WorkloadPrincipalOAuthClientCimdRequest{}

	err = json.Unmarshal(data, &varWorkloadPrincipalOAuthClientCimdRequest)

	if err != nil {
		return err
	}

	*o = WorkloadPrincipalOAuthClientCimdRequest(varWorkloadPrincipalOAuthClientCimdRequest)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "clientIdMatchPattern")
		delete(additionalProperties, "type")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableWorkloadPrincipalOAuthClientCimdRequest struct {
	value *WorkloadPrincipalOAuthClientCimdRequest
	isSet bool
}

func (v NullableWorkloadPrincipalOAuthClientCimdRequest) Get() *WorkloadPrincipalOAuthClientCimdRequest {
	return v.value
}

func (v *NullableWorkloadPrincipalOAuthClientCimdRequest) Set(val *WorkloadPrincipalOAuthClientCimdRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableWorkloadPrincipalOAuthClientCimdRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableWorkloadPrincipalOAuthClientCimdRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableWorkloadPrincipalOAuthClientCimdRequest(val *WorkloadPrincipalOAuthClientCimdRequest) *NullableWorkloadPrincipalOAuthClientCimdRequest {
	return &NullableWorkloadPrincipalOAuthClientCimdRequest{value: val, isSet: true}
}

func (v NullableWorkloadPrincipalOAuthClientCimdRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableWorkloadPrincipalOAuthClientCimdRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
