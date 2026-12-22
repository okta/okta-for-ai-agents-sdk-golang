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

// checks if the AgentClientSecretV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AgentClientSecretV2{}

// AgentClientSecretV2 struct for AgentClientSecretV2
type AgentClientSecretV2 struct {
	// The client secret string. Only returned in plaintext on creation.
	ClientSecret *string `json:"client_secret,omitempty"`
	// Timestamp when the client secret was created
	Created *string `json:"created,omitempty"`
	// The unique ID of the AI agent client secret
	Id *string `json:"id,omitempty"`
	// Timestamp when the client secret was last updated
	LastUpdated *string `json:"lastUpdated,omitempty"`
	// Hash of the client secret
	SecretHash *string `json:"secret_hash,omitempty"`
	// Status of the AI agent client secret
	Status               *string                 `json:"status,omitempty"`
	Links                *AgentCredentialLinksV2 `json:"_links,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AgentClientSecretV2 AgentClientSecretV2

// NewAgentClientSecretV2 instantiates a new AgentClientSecretV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAgentClientSecretV2() *AgentClientSecretV2 {
	this := AgentClientSecretV2{}
	var status string = "ACTIVE"
	this.Status = &status
	return &this
}

// NewAgentClientSecretV2WithDefaults instantiates a new AgentClientSecretV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAgentClientSecretV2WithDefaults() *AgentClientSecretV2 {
	this := AgentClientSecretV2{}
	var status string = "ACTIVE"
	this.Status = &status
	return &this
}

// GetClientSecret returns the ClientSecret field value if set, zero value otherwise.
func (o *AgentClientSecretV2) GetClientSecret() string {
	if o == nil || IsNil(o.ClientSecret) {
		var ret string
		return ret
	}
	return *o.ClientSecret
}

// GetClientSecretOk returns a tuple with the ClientSecret field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentClientSecretV2) GetClientSecretOk() (*string, bool) {
	if o == nil || IsNil(o.ClientSecret) {
		return nil, false
	}
	return o.ClientSecret, true
}

// HasClientSecret returns a boolean if a field has been set.
func (o *AgentClientSecretV2) HasClientSecret() bool {
	if o != nil && !IsNil(o.ClientSecret) {
		return true
	}

	return false
}

// SetClientSecret gets a reference to the given string and assigns it to the ClientSecret field.
func (o *AgentClientSecretV2) SetClientSecret(v string) {
	o.ClientSecret = &v
}

// GetCreated returns the Created field value if set, zero value otherwise.
func (o *AgentClientSecretV2) GetCreated() string {
	if o == nil || IsNil(o.Created) {
		var ret string
		return ret
	}
	return *o.Created
}

// GetCreatedOk returns a tuple with the Created field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentClientSecretV2) GetCreatedOk() (*string, bool) {
	if o == nil || IsNil(o.Created) {
		return nil, false
	}
	return o.Created, true
}

// HasCreated returns a boolean if a field has been set.
func (o *AgentClientSecretV2) HasCreated() bool {
	if o != nil && !IsNil(o.Created) {
		return true
	}

	return false
}

// SetCreated gets a reference to the given string and assigns it to the Created field.
func (o *AgentClientSecretV2) SetCreated(v string) {
	o.Created = &v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *AgentClientSecretV2) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentClientSecretV2) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *AgentClientSecretV2) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *AgentClientSecretV2) SetId(v string) {
	o.Id = &v
}

// GetLastUpdated returns the LastUpdated field value if set, zero value otherwise.
func (o *AgentClientSecretV2) GetLastUpdated() string {
	if o == nil || IsNil(o.LastUpdated) {
		var ret string
		return ret
	}
	return *o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentClientSecretV2) GetLastUpdatedOk() (*string, bool) {
	if o == nil || IsNil(o.LastUpdated) {
		return nil, false
	}
	return o.LastUpdated, true
}

// HasLastUpdated returns a boolean if a field has been set.
func (o *AgentClientSecretV2) HasLastUpdated() bool {
	if o != nil && !IsNil(o.LastUpdated) {
		return true
	}

	return false
}

// SetLastUpdated gets a reference to the given string and assigns it to the LastUpdated field.
func (o *AgentClientSecretV2) SetLastUpdated(v string) {
	o.LastUpdated = &v
}

// GetSecretHash returns the SecretHash field value if set, zero value otherwise.
func (o *AgentClientSecretV2) GetSecretHash() string {
	if o == nil || IsNil(o.SecretHash) {
		var ret string
		return ret
	}
	return *o.SecretHash
}

// GetSecretHashOk returns a tuple with the SecretHash field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentClientSecretV2) GetSecretHashOk() (*string, bool) {
	if o == nil || IsNil(o.SecretHash) {
		return nil, false
	}
	return o.SecretHash, true
}

// HasSecretHash returns a boolean if a field has been set.
func (o *AgentClientSecretV2) HasSecretHash() bool {
	if o != nil && !IsNil(o.SecretHash) {
		return true
	}

	return false
}

// SetSecretHash gets a reference to the given string and assigns it to the SecretHash field.
func (o *AgentClientSecretV2) SetSecretHash(v string) {
	o.SecretHash = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *AgentClientSecretV2) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentClientSecretV2) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *AgentClientSecretV2) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *AgentClientSecretV2) SetStatus(v string) {
	o.Status = &v
}

// GetLinks returns the Links field value if set, zero value otherwise.
func (o *AgentClientSecretV2) GetLinks() AgentCredentialLinksV2 {
	if o == nil || IsNil(o.Links) {
		var ret AgentCredentialLinksV2
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AgentClientSecretV2) GetLinksOk() (*AgentCredentialLinksV2, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}
	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *AgentClientSecretV2) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given AgentCredentialLinksV2 and assigns it to the Links field.
func (o *AgentClientSecretV2) SetLinks(v AgentCredentialLinksV2) {
	o.Links = &v
}

func (o AgentClientSecretV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AgentClientSecretV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ClientSecret) {
		toSerialize["client_secret"] = o.ClientSecret
	}
	if !IsNil(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	if !IsNil(o.SecretHash) {
		toSerialize["secret_hash"] = o.SecretHash
	}
	if !IsNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !IsNil(o.Links) {
		toSerialize["_links"] = o.Links
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AgentClientSecretV2) UnmarshalJSON(data []byte) (err error) {
	varAgentClientSecretV2 := _AgentClientSecretV2{}

	err = json.Unmarshal(data, &varAgentClientSecretV2)

	if err != nil {
		return err
	}

	*o = AgentClientSecretV2(varAgentClientSecretV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "client_secret")
		delete(additionalProperties, "created")
		delete(additionalProperties, "id")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "secret_hash")
		delete(additionalProperties, "status")
		delete(additionalProperties, "_links")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAgentClientSecretV2 struct {
	value *AgentClientSecretV2
	isSet bool
}

func (v NullableAgentClientSecretV2) Get() *AgentClientSecretV2 {
	return v.value
}

func (v *NullableAgentClientSecretV2) Set(val *AgentClientSecretV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentClientSecretV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentClientSecretV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentClientSecretV2(val *AgentClientSecretV2) *NullableAgentClientSecretV2 {
	return &NullableAgentClientSecretV2{value: val, isSet: true}
}

func (v NullableAgentClientSecretV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentClientSecretV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
