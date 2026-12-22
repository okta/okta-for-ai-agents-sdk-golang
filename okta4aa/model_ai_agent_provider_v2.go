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

// checks if the AIAgentProviderV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &AIAgentProviderV2{}

// AIAgentProviderV2 struct for AIAgentProviderV2
type AIAgentProviderV2 struct {
	// Provider-specific configuration used to connect to the AI agent provider and import agents. The properties depend on the type of the source.
	Configuration map[string]interface{} `json:"configuration,omitempty"`
	// The ID of the AI agent provider
	Id string `json:"id"`
	// The date and time when the AI agent provider was integrated
	IntegrationDate *time.Time `json:"integrationDate,omitempty"`
	// The date and time when the last import from the AI agent provider occurred
	LastImportDate *time.Time `json:"lastImportDate,omitempty"`
	// The date and time of the next scheduled import from the AI agent provider
	NextScheduledImportDate *time.Time `json:"nextScheduledImportDate,omitempty"`
	Owners                  *Owners    `json:"owners,omitempty"`
	Schedule                *Schedule  `json:"schedule,omitempty"`
	// The ID of the source
	SourceId string `json:"sourceId"`
	// The name of the source
	SourceName string `json:"sourceName"`
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the source
	SourceOrn string `json:"sourceOrn"`
	// The type of the source
	SourceType string                `json:"sourceType"`
	Status     AIAgentProviderStatus `json:"status"`
	Stage      *AIAgentProviderStage `json:"stage,omitempty"`
	// Expression to uniquely identify imported agents. If not provided, the default behavior is to use the agent's external ID as the unique identifier.
	DeDupExpression *string `json:"deDupExpression,omitempty"`
	// Whether an import job for this provider is currently queued or running.
	ImportInProgress     *bool                    `json:"importInProgress,omitempty"`
	Embedded             *AIAgentProviderEmbedded `json:"_embedded,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _AIAgentProviderV2 AIAgentProviderV2

// NewAIAgentProviderV2 instantiates a new AIAgentProviderV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAIAgentProviderV2(id string, sourceId string, sourceName string, sourceOrn string, sourceType string, status AIAgentProviderStatus) *AIAgentProviderV2 {
	this := AIAgentProviderV2{}
	this.Id = id
	this.SourceId = sourceId
	this.SourceName = sourceName
	this.SourceOrn = sourceOrn
	this.SourceType = sourceType
	this.Status = status
	return &this
}

// NewAIAgentProviderV2WithDefaults instantiates a new AIAgentProviderV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAIAgentProviderV2WithDefaults() *AIAgentProviderV2 {
	this := AIAgentProviderV2{}
	return &this
}

// GetConfiguration returns the Configuration field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetConfiguration() map[string]interface{} {
	if o == nil || IsNil(o.Configuration) {
		var ret map[string]interface{}
		return ret
	}
	return o.Configuration
}

// GetConfigurationOk returns a tuple with the Configuration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetConfigurationOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.Configuration) {
		return map[string]interface{}{}, false
	}
	return o.Configuration, true
}

// HasConfiguration returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasConfiguration() bool {
	if o != nil && !IsNil(o.Configuration) {
		return true
	}

	return false
}

// SetConfiguration gets a reference to the given map[string]interface{} and assigns it to the Configuration field.
func (o *AIAgentProviderV2) SetConfiguration(v map[string]interface{}) {
	o.Configuration = v
}

// GetId returns the Id field value
func (o *AIAgentProviderV2) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AIAgentProviderV2) SetId(v string) {
	o.Id = v
}

// GetIntegrationDate returns the IntegrationDate field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetIntegrationDate() time.Time {
	if o == nil || IsNil(o.IntegrationDate) {
		var ret time.Time
		return ret
	}
	return *o.IntegrationDate
}

// GetIntegrationDateOk returns a tuple with the IntegrationDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetIntegrationDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.IntegrationDate) {
		return nil, false
	}
	return o.IntegrationDate, true
}

// HasIntegrationDate returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasIntegrationDate() bool {
	if o != nil && !IsNil(o.IntegrationDate) {
		return true
	}

	return false
}

// SetIntegrationDate gets a reference to the given time.Time and assigns it to the IntegrationDate field.
func (o *AIAgentProviderV2) SetIntegrationDate(v time.Time) {
	o.IntegrationDate = &v
}

// GetLastImportDate returns the LastImportDate field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetLastImportDate() time.Time {
	if o == nil || IsNil(o.LastImportDate) {
		var ret time.Time
		return ret
	}
	return *o.LastImportDate
}

// GetLastImportDateOk returns a tuple with the LastImportDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetLastImportDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.LastImportDate) {
		return nil, false
	}
	return o.LastImportDate, true
}

// HasLastImportDate returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasLastImportDate() bool {
	if o != nil && !IsNil(o.LastImportDate) {
		return true
	}

	return false
}

// SetLastImportDate gets a reference to the given time.Time and assigns it to the LastImportDate field.
func (o *AIAgentProviderV2) SetLastImportDate(v time.Time) {
	o.LastImportDate = &v
}

// GetNextScheduledImportDate returns the NextScheduledImportDate field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetNextScheduledImportDate() time.Time {
	if o == nil || IsNil(o.NextScheduledImportDate) {
		var ret time.Time
		return ret
	}
	return *o.NextScheduledImportDate
}

// GetNextScheduledImportDateOk returns a tuple with the NextScheduledImportDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetNextScheduledImportDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.NextScheduledImportDate) {
		return nil, false
	}
	return o.NextScheduledImportDate, true
}

// HasNextScheduledImportDate returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasNextScheduledImportDate() bool {
	if o != nil && !IsNil(o.NextScheduledImportDate) {
		return true
	}

	return false
}

// SetNextScheduledImportDate gets a reference to the given time.Time and assigns it to the NextScheduledImportDate field.
func (o *AIAgentProviderV2) SetNextScheduledImportDate(v time.Time) {
	o.NextScheduledImportDate = &v
}

// GetOwners returns the Owners field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetOwners() Owners {
	if o == nil || IsNil(o.Owners) {
		var ret Owners
		return ret
	}
	return *o.Owners
}

// GetOwnersOk returns a tuple with the Owners field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetOwnersOk() (*Owners, bool) {
	if o == nil || IsNil(o.Owners) {
		return nil, false
	}
	return o.Owners, true
}

// HasOwners returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasOwners() bool {
	if o != nil && !IsNil(o.Owners) {
		return true
	}

	return false
}

// SetOwners gets a reference to the given Owners and assigns it to the Owners field.
func (o *AIAgentProviderV2) SetOwners(v Owners) {
	o.Owners = &v
}

// GetSchedule returns the Schedule field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetSchedule() Schedule {
	if o == nil || IsNil(o.Schedule) {
		var ret Schedule
		return ret
	}
	return *o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetScheduleOk() (*Schedule, bool) {
	if o == nil || IsNil(o.Schedule) {
		return nil, false
	}
	return o.Schedule, true
}

// HasSchedule returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasSchedule() bool {
	if o != nil && !IsNil(o.Schedule) {
		return true
	}

	return false
}

// SetSchedule gets a reference to the given Schedule and assigns it to the Schedule field.
func (o *AIAgentProviderV2) SetSchedule(v Schedule) {
	o.Schedule = &v
}

// GetSourceId returns the SourceId field value
func (o *AIAgentProviderV2) GetSourceId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SourceId
}

// GetSourceIdOk returns a tuple with the SourceId field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetSourceIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceId, true
}

// SetSourceId sets field value
func (o *AIAgentProviderV2) SetSourceId(v string) {
	o.SourceId = v
}

// GetSourceName returns the SourceName field value
func (o *AIAgentProviderV2) GetSourceName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SourceName
}

// GetSourceNameOk returns a tuple with the SourceName field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetSourceNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceName, true
}

// SetSourceName sets field value
func (o *AIAgentProviderV2) SetSourceName(v string) {
	o.SourceName = v
}

// GetSourceOrn returns the SourceOrn field value
func (o *AIAgentProviderV2) GetSourceOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SourceOrn
}

// GetSourceOrnOk returns a tuple with the SourceOrn field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetSourceOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceOrn, true
}

// SetSourceOrn sets field value
func (o *AIAgentProviderV2) SetSourceOrn(v string) {
	o.SourceOrn = v
}

// GetSourceType returns the SourceType field value
func (o *AIAgentProviderV2) GetSourceType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SourceType
}

// GetSourceTypeOk returns a tuple with the SourceType field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetSourceTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceType, true
}

// SetSourceType sets field value
func (o *AIAgentProviderV2) SetSourceType(v string) {
	o.SourceType = v
}

// GetStatus returns the Status field value
func (o *AIAgentProviderV2) GetStatus() AIAgentProviderStatus {
	if o == nil {
		var ret AIAgentProviderStatus
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetStatusOk() (*AIAgentProviderStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *AIAgentProviderV2) SetStatus(v AIAgentProviderStatus) {
	o.Status = v
}

// GetStage returns the Stage field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetStage() AIAgentProviderStage {
	if o == nil || IsNil(o.Stage) {
		var ret AIAgentProviderStage
		return ret
	}
	return *o.Stage
}

// GetStageOk returns a tuple with the Stage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetStageOk() (*AIAgentProviderStage, bool) {
	if o == nil || IsNil(o.Stage) {
		return nil, false
	}
	return o.Stage, true
}

// HasStage returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasStage() bool {
	if o != nil && !IsNil(o.Stage) {
		return true
	}

	return false
}

// SetStage gets a reference to the given AIAgentProviderStage and assigns it to the Stage field.
func (o *AIAgentProviderV2) SetStage(v AIAgentProviderStage) {
	o.Stage = &v
}

// GetDeDupExpression returns the DeDupExpression field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetDeDupExpression() string {
	if o == nil || IsNil(o.DeDupExpression) {
		var ret string
		return ret
	}
	return *o.DeDupExpression
}

// GetDeDupExpressionOk returns a tuple with the DeDupExpression field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetDeDupExpressionOk() (*string, bool) {
	if o == nil || IsNil(o.DeDupExpression) {
		return nil, false
	}
	return o.DeDupExpression, true
}

// HasDeDupExpression returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasDeDupExpression() bool {
	if o != nil && !IsNil(o.DeDupExpression) {
		return true
	}

	return false
}

// SetDeDupExpression gets a reference to the given string and assigns it to the DeDupExpression field.
func (o *AIAgentProviderV2) SetDeDupExpression(v string) {
	o.DeDupExpression = &v
}

// GetImportInProgress returns the ImportInProgress field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetImportInProgress() bool {
	if o == nil || IsNil(o.ImportInProgress) {
		var ret bool
		return ret
	}
	return *o.ImportInProgress
}

// GetImportInProgressOk returns a tuple with the ImportInProgress field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetImportInProgressOk() (*bool, bool) {
	if o == nil || IsNil(o.ImportInProgress) {
		return nil, false
	}
	return o.ImportInProgress, true
}

// HasImportInProgress returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasImportInProgress() bool {
	if o != nil && !IsNil(o.ImportInProgress) {
		return true
	}

	return false
}

// SetImportInProgress gets a reference to the given bool and assigns it to the ImportInProgress field.
func (o *AIAgentProviderV2) SetImportInProgress(v bool) {
	o.ImportInProgress = &v
}

// GetEmbedded returns the Embedded field value if set, zero value otherwise.
func (o *AIAgentProviderV2) GetEmbedded() AIAgentProviderEmbedded {
	if o == nil || IsNil(o.Embedded) {
		var ret AIAgentProviderEmbedded
		return ret
	}
	return *o.Embedded
}

// GetEmbeddedOk returns a tuple with the Embedded field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AIAgentProviderV2) GetEmbeddedOk() (*AIAgentProviderEmbedded, bool) {
	if o == nil || IsNil(o.Embedded) {
		return nil, false
	}
	return o.Embedded, true
}

// HasEmbedded returns a boolean if a field has been set.
func (o *AIAgentProviderV2) HasEmbedded() bool {
	if o != nil && !IsNil(o.Embedded) {
		return true
	}

	return false
}

// SetEmbedded gets a reference to the given AIAgentProviderEmbedded and assigns it to the Embedded field.
func (o *AIAgentProviderV2) SetEmbedded(v AIAgentProviderEmbedded) {
	o.Embedded = &v
}

func (o AIAgentProviderV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o AIAgentProviderV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Configuration) {
		toSerialize["configuration"] = o.Configuration
	}
	toSerialize["id"] = o.Id
	if !IsNil(o.IntegrationDate) {
		toSerialize["integrationDate"] = o.IntegrationDate
	}
	if !IsNil(o.LastImportDate) {
		toSerialize["lastImportDate"] = o.LastImportDate
	}
	if !IsNil(o.NextScheduledImportDate) {
		toSerialize["nextScheduledImportDate"] = o.NextScheduledImportDate
	}
	if !IsNil(o.Owners) {
		toSerialize["owners"] = o.Owners
	}
	if !IsNil(o.Schedule) {
		toSerialize["schedule"] = o.Schedule
	}
	toSerialize["sourceId"] = o.SourceId
	toSerialize["sourceName"] = o.SourceName
	toSerialize["sourceOrn"] = o.SourceOrn
	toSerialize["sourceType"] = o.SourceType
	if !IsZero(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !IsNil(o.Stage) {
		toSerialize["stage"] = o.Stage
	}
	if !IsNil(o.DeDupExpression) {
		toSerialize["deDupExpression"] = o.DeDupExpression
	}
	if !IsNil(o.ImportInProgress) {
		toSerialize["importInProgress"] = o.ImportInProgress
	}
	if !IsNil(o.Embedded) {
		toSerialize["_embedded"] = o.Embedded
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *AIAgentProviderV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"id",
		"sourceId",
		"sourceName",
		"sourceOrn",
		"sourceType",
		"status",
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

	varAIAgentProviderV2 := _AIAgentProviderV2{}

	err = json.Unmarshal(data, &varAIAgentProviderV2)

	if err != nil {
		return err
	}

	*o = AIAgentProviderV2(varAIAgentProviderV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "configuration")
		delete(additionalProperties, "id")
		delete(additionalProperties, "integrationDate")
		delete(additionalProperties, "lastImportDate")
		delete(additionalProperties, "nextScheduledImportDate")
		delete(additionalProperties, "owners")
		delete(additionalProperties, "schedule")
		delete(additionalProperties, "sourceId")
		delete(additionalProperties, "sourceName")
		delete(additionalProperties, "sourceOrn")
		delete(additionalProperties, "sourceType")
		delete(additionalProperties, "status")
		delete(additionalProperties, "stage")
		delete(additionalProperties, "deDupExpression")
		delete(additionalProperties, "importInProgress")
		delete(additionalProperties, "_embedded")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableAIAgentProviderV2 struct {
	value *AIAgentProviderV2
	isSet bool
}

func (v NullableAIAgentProviderV2) Get() *AIAgentProviderV2 {
	return v.value
}

func (v *NullableAIAgentProviderV2) Set(val *AIAgentProviderV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderV2(val *AIAgentProviderV2) *NullableAIAgentProviderV2 {
	return &NullableAIAgentProviderV2{value: val, isSet: true}
}

func (v NullableAIAgentProviderV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
