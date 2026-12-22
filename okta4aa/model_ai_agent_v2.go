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
	"time"
)

// checks if the AIAgentV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentV2{}

// AIAgentV2 struct for AIAgentV2
type AIAgentV2 struct {
	// Timestamp when the AI agent was created
	Created *time.Time `json:"created,omitempty"`
	// Unique ID for the AI agent in Okta
	Id *string `json:"id,omitempty"`
	// Timestamp when the AI agent was updated
	LastUpdated *time.Time      `json:"lastUpdated,omitempty"`
	Profile     *AIAgentProfile `json:"profile,omitempty"`
	// How the AI agent was added to Okta. The following are the current values: * `MANUAL`: The AI agent was created manually * `IMPORTED`: The AI agent was imported from an AI agent provider * `DISCOVERED`: The AI agent was discovered automatically
	Source *string `json:"source,omitempty"`
	// When an AI agent is created, it's in the `STAGED` status. After credentials and owners are associated with the agent, you can set it to the `ACTIVE` status.
	Status               *string                          `json:"status,omitempty"`
	Links                *AIAgentLinksV2                  `json:"_links,omitempty"`
	OauthClient          *WorkloadPrincipalOAuthClient    `json:"oauthClient,omitempty"`
	SignOnProvider       *WorkloadPrincipalSignOnProvider `json:"signOnProvider,omitempty"`
	Embedded             *AIAgentEmbedded                 `json:"_embedded,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentV2 AIAgentV2

// NewAIAgentV2 instantiates a new AIAgentV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentV2() *AIAgentV2 {
	this := AIAgentV2{}
	return &this
}

// NewAIAgentV2WithDefaults instantiates a new AIAgentV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentV2WithDefaults() *AIAgentV2 {
	this := AIAgentV2{}
	return &this
}

// GetCreated returns the Created field value if set, zero value otherwise.
func (o *AIAgentV2) GetCreated() time.Time {
	if o == nil || IsNil(o.Created) {
		var ret time.Time
		return ret
	}
	return *o.Created
}

// GetCreatedOk returns a tuple with the Created field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetCreatedOk() (*time.Time, bool) {
	if o == nil || IsNil(o.Created) {
		return nil, false
	}
	return o.Created, true
}

// HasCreated returns a boolean if a field has been set.
func (o *AIAgentV2) HasCreated() bool {
	if o != nil && !IsNil(o.Created) {
		return true
	}

	return false
}

// SetCreated gets a reference to the given time.Time and assigns it to the Created field.
func (o *AIAgentV2) SetCreated(v time.Time) {
	o.Created = &v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *AIAgentV2) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *AIAgentV2) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *AIAgentV2) SetId(v string) {
	o.Id = &v
}

// GetLastUpdated returns the LastUpdated field value if set, zero value otherwise.
func (o *AIAgentV2) GetLastUpdated() time.Time {
	if o == nil || IsNil(o.LastUpdated) {
		var ret time.Time
		return ret
	}
	return *o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil || IsNil(o.LastUpdated) {
		return nil, false
	}
	return o.LastUpdated, true
}

// HasLastUpdated returns a boolean if a field has been set.
func (o *AIAgentV2) HasLastUpdated() bool {
	if o != nil && !IsNil(o.LastUpdated) {
		return true
	}

	return false
}

// SetLastUpdated gets a reference to the given time.Time and assigns it to the LastUpdated field.
func (o *AIAgentV2) SetLastUpdated(v time.Time) {
	o.LastUpdated = &v
}

// GetProfile returns the Profile field value if set, zero value otherwise.
func (o *AIAgentV2) GetProfile() AIAgentProfile {
	if o == nil || IsNil(o.Profile) {
		var ret AIAgentProfile
		return ret
	}
	return *o.Profile
}

// GetProfileOk returns a tuple with the Profile field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetProfileOk() (*AIAgentProfile, bool) {
	if o == nil || IsNil(o.Profile) {
		return nil, false
	}
	return o.Profile, true
}

// HasProfile returns a boolean if a field has been set.
func (o *AIAgentV2) HasProfile() bool {
	if o != nil && !IsNil(o.Profile) {
		return true
	}

	return false
}

// SetProfile gets a reference to the given AIAgentProfile and assigns it to the Profile field.
func (o *AIAgentV2) SetProfile(v AIAgentProfile) {
	o.Profile = &v
}

// GetSource returns the Source field value if set, zero value otherwise.
func (o *AIAgentV2) GetSource() string {
	if o == nil || IsNil(o.Source) {
		var ret string
		return ret
	}
	return *o.Source
}

// GetSourceOk returns a tuple with the Source field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetSourceOk() (*string, bool) {
	if o == nil || IsNil(o.Source) {
		return nil, false
	}
	return o.Source, true
}

// HasSource returns a boolean if a field has been set.
func (o *AIAgentV2) HasSource() bool {
	if o != nil && !IsNil(o.Source) {
		return true
	}

	return false
}

// SetSource gets a reference to the given string and assigns it to the Source field.
func (o *AIAgentV2) SetSource(v string) {
	o.Source = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *AIAgentV2) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *AIAgentV2) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *AIAgentV2) SetStatus(v string) {
	o.Status = &v
}

// GetLinks returns the Links field value if set, zero value otherwise.
func (o *AIAgentV2) GetLinks() AIAgentLinksV2 {
	if o == nil || IsNil(o.Links) {
		var ret AIAgentLinksV2
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetLinksOk() (*AIAgentLinksV2, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}
	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *AIAgentV2) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given AIAgentLinksV2 and assigns it to the Links field.
func (o *AIAgentV2) SetLinks(v AIAgentLinksV2) {
	o.Links = &v
}

// GetOauthClient returns the OauthClient field value if set, zero value otherwise.
func (o *AIAgentV2) GetOauthClient() WorkloadPrincipalOAuthClient {
	if o == nil || IsNil(o.OauthClient) {
		var ret WorkloadPrincipalOAuthClient
		return ret
	}
	return *o.OauthClient
}

// GetOauthClientOk returns a tuple with the OauthClient field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetOauthClientOk() (*WorkloadPrincipalOAuthClient, bool) {
	if o == nil || IsNil(o.OauthClient) {
		return nil, false
	}
	return o.OauthClient, true
}

// HasOauthClient returns a boolean if a field has been set.
func (o *AIAgentV2) HasOauthClient() bool {
	if o != nil && !IsNil(o.OauthClient) {
		return true
	}

	return false
}

// SetOauthClient gets a reference to the given WorkloadPrincipalOAuthClient and assigns it to the OauthClient field.
func (o *AIAgentV2) SetOauthClient(v WorkloadPrincipalOAuthClient) {
	o.OauthClient = &v
}

// GetSignOnProvider returns the SignOnProvider field value if set, zero value otherwise.
func (o *AIAgentV2) GetSignOnProvider() WorkloadPrincipalSignOnProvider {
	if o == nil || IsNil(o.SignOnProvider) {
		var ret WorkloadPrincipalSignOnProvider
		return ret
	}
	return *o.SignOnProvider
}

// GetSignOnProviderOk returns a tuple with the SignOnProvider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetSignOnProviderOk() (*WorkloadPrincipalSignOnProvider, bool) {
	if o == nil || IsNil(o.SignOnProvider) {
		return nil, false
	}
	return o.SignOnProvider, true
}

// HasSignOnProvider returns a boolean if a field has been set.
func (o *AIAgentV2) HasSignOnProvider() bool {
	if o != nil && !IsNil(o.SignOnProvider) {
		return true
	}

	return false
}

// SetSignOnProvider gets a reference to the given WorkloadPrincipalSignOnProvider and assigns it to the SignOnProvider field.
func (o *AIAgentV2) SetSignOnProvider(v WorkloadPrincipalSignOnProvider) {
	o.SignOnProvider = &v
}

// GetEmbedded returns the Embedded field value if set, zero value otherwise.
func (o *AIAgentV2) GetEmbedded() AIAgentEmbedded {
	if o == nil || IsNil(o.Embedded) {
		var ret AIAgentEmbedded
		return ret
	}
	return *o.Embedded
}

// GetEmbeddedOk returns a tuple with the Embedded field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentV2) GetEmbeddedOk() (*AIAgentEmbedded, bool) {
	if o == nil || IsNil(o.Embedded) {
		return nil, false
	}
	return o.Embedded, true
}

// HasEmbedded returns a boolean if a field has been set.
func (o *AIAgentV2) HasEmbedded() bool {
	if o != nil && !IsNil(o.Embedded) {
		return true
	}

	return false
}

// SetEmbedded gets a reference to the given AIAgentEmbedded and assigns it to the Embedded field.
func (o *AIAgentV2) SetEmbedded(v AIAgentEmbedded) {
	o.Embedded = &v
}

func (o AIAgentV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Created) {
		toSerialize["created"] = o.Created
	}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.LastUpdated) {
		toSerialize["lastUpdated"] = o.LastUpdated
	}
	if !IsNil(o.Profile) {
		toSerialize["profile"] = o.Profile
	}
	if !IsNil(o.Source) {
		toSerialize["source"] = o.Source
	}
	if !IsNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !IsNil(o.Links) {
		toSerialize["_links"] = o.Links
	}
	if !IsNil(o.OauthClient) {
		toSerialize["oauthClient"] = o.OauthClient
	}
	if !IsNil(o.SignOnProvider) {
		toSerialize["signOnProvider"] = o.SignOnProvider
	}
	if !IsNil(o.Embedded) {
		toSerialize["_embedded"] = o.Embedded
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentV2) UnmarshalJSON(data []byte) (err error) {
	varAIAgentV2 := _AIAgentV2{}

	err = json.Unmarshal(data, &varAIAgentV2)

	if err != nil {
		return err
	}

	*o = AIAgentV2(varAIAgentV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "created")
		delete(additionalProperties, "id")
		delete(additionalProperties, "lastUpdated")
		delete(additionalProperties, "profile")
		delete(additionalProperties, "source")
		delete(additionalProperties, "status")
		delete(additionalProperties, "_links")
		delete(additionalProperties, "oauthClient")
		delete(additionalProperties, "signOnProvider")
		delete(additionalProperties, "_embedded")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentV2 struct {
	value *AIAgentV2
	isSet bool
}

func (v NullableAIAgentV2) Get() *AIAgentV2 {
	return v.value
}

func (v *NullableAIAgentV2) Set(val *AIAgentV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentV2(val *AIAgentV2) *NullableAIAgentV2 {
	return &NullableAIAgentV2{value: val, isSet: true}
}

func (v NullableAIAgentV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
