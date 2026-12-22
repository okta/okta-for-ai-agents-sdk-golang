# AIAgentProviderV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Configuration** | Pointer to **map[string]interface{}** | Provider-specific configuration used to connect to the AI agent provider and import agents. The properties depend on the type of the source. | [optional] 
**Id** | **string** | The ID of the AI agent provider | 
**IntegrationDate** | Pointer to **time.Time** | The date and time when the AI agent provider was integrated | [optional] 
**LastImportDate** | Pointer to **time.Time** | The date and time when the last import from the AI agent provider occurred | [optional] 
**NextScheduledImportDate** | Pointer to **time.Time** | The date and time of the next scheduled import from the AI agent provider | [optional] 
**Owners** | Pointer to [**Owners**](Owners.md) |  | [optional] 
**Schedule** | Pointer to [**Schedule**](Schedule.md) |  | [optional] 
**SourceId** | **string** | The ID of the source | 
**SourceName** | **string** | The name of the source | 
**SourceOrn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the source | 
**SourceType** | **string** | The type of the source | 
**Status** | [**AIAgentProviderStatus**](AIAgentProviderStatus.md) |  | 
**Stage** | Pointer to [**AIAgentProviderStage**](AIAgentProviderStage.md) |  | [optional] 
**DeDupExpression** | Pointer to **string** | Expression to uniquely identify imported agents. If not provided, the default behavior is to use the agent&#39;s external ID as the unique identifier. | [optional] 
**ImportInProgress** | Pointer to **bool** | Whether an import job for this provider is currently queued or running. | [optional] 
**Embedded** | Pointer to [**AIAgentProviderEmbedded**](AIAgentProviderEmbedded.md) |  | [optional] 

## Methods

### NewAIAgentProviderV2

`func NewAIAgentProviderV2(id string, sourceId string, sourceName string, sourceOrn string, sourceType string, status AIAgentProviderStatus, ) *AIAgentProviderV2`

NewAIAgentProviderV2 instantiates a new AIAgentProviderV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentProviderV2WithDefaults

`func NewAIAgentProviderV2WithDefaults() *AIAgentProviderV2`

NewAIAgentProviderV2WithDefaults instantiates a new AIAgentProviderV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfiguration

`func (o *AIAgentProviderV2) GetConfiguration() map[string]interface{}`

GetConfiguration returns the Configuration field if non-nil, zero value otherwise.

### GetConfigurationOk

`func (o *AIAgentProviderV2) GetConfigurationOk() (*map[string]interface{}, bool)`

GetConfigurationOk returns a tuple with the Configuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfiguration

`func (o *AIAgentProviderV2) SetConfiguration(v map[string]interface{})`

SetConfiguration sets Configuration field to given value.

### HasConfiguration

`func (o *AIAgentProviderV2) HasConfiguration() bool`

HasConfiguration returns a boolean if a field has been set.

### GetId

`func (o *AIAgentProviderV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AIAgentProviderV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AIAgentProviderV2) SetId(v string)`

SetId sets Id field to given value.


### GetIntegrationDate

`func (o *AIAgentProviderV2) GetIntegrationDate() time.Time`

GetIntegrationDate returns the IntegrationDate field if non-nil, zero value otherwise.

### GetIntegrationDateOk

`func (o *AIAgentProviderV2) GetIntegrationDateOk() (*time.Time, bool)`

GetIntegrationDateOk returns a tuple with the IntegrationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationDate

`func (o *AIAgentProviderV2) SetIntegrationDate(v time.Time)`

SetIntegrationDate sets IntegrationDate field to given value.

### HasIntegrationDate

`func (o *AIAgentProviderV2) HasIntegrationDate() bool`

HasIntegrationDate returns a boolean if a field has been set.

### GetLastImportDate

`func (o *AIAgentProviderV2) GetLastImportDate() time.Time`

GetLastImportDate returns the LastImportDate field if non-nil, zero value otherwise.

### GetLastImportDateOk

`func (o *AIAgentProviderV2) GetLastImportDateOk() (*time.Time, bool)`

GetLastImportDateOk returns a tuple with the LastImportDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastImportDate

`func (o *AIAgentProviderV2) SetLastImportDate(v time.Time)`

SetLastImportDate sets LastImportDate field to given value.

### HasLastImportDate

`func (o *AIAgentProviderV2) HasLastImportDate() bool`

HasLastImportDate returns a boolean if a field has been set.

### GetNextScheduledImportDate

`func (o *AIAgentProviderV2) GetNextScheduledImportDate() time.Time`

GetNextScheduledImportDate returns the NextScheduledImportDate field if non-nil, zero value otherwise.

### GetNextScheduledImportDateOk

`func (o *AIAgentProviderV2) GetNextScheduledImportDateOk() (*time.Time, bool)`

GetNextScheduledImportDateOk returns a tuple with the NextScheduledImportDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextScheduledImportDate

`func (o *AIAgentProviderV2) SetNextScheduledImportDate(v time.Time)`

SetNextScheduledImportDate sets NextScheduledImportDate field to given value.

### HasNextScheduledImportDate

`func (o *AIAgentProviderV2) HasNextScheduledImportDate() bool`

HasNextScheduledImportDate returns a boolean if a field has been set.

### GetOwners

`func (o *AIAgentProviderV2) GetOwners() Owners`

GetOwners returns the Owners field if non-nil, zero value otherwise.

### GetOwnersOk

`func (o *AIAgentProviderV2) GetOwnersOk() (*Owners, bool)`

GetOwnersOk returns a tuple with the Owners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwners

`func (o *AIAgentProviderV2) SetOwners(v Owners)`

SetOwners sets Owners field to given value.

### HasOwners

`func (o *AIAgentProviderV2) HasOwners() bool`

HasOwners returns a boolean if a field has been set.

### GetSchedule

`func (o *AIAgentProviderV2) GetSchedule() Schedule`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *AIAgentProviderV2) GetScheduleOk() (*Schedule, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *AIAgentProviderV2) SetSchedule(v Schedule)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *AIAgentProviderV2) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.

### GetSourceId

`func (o *AIAgentProviderV2) GetSourceId() string`

GetSourceId returns the SourceId field if non-nil, zero value otherwise.

### GetSourceIdOk

`func (o *AIAgentProviderV2) GetSourceIdOk() (*string, bool)`

GetSourceIdOk returns a tuple with the SourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceId

`func (o *AIAgentProviderV2) SetSourceId(v string)`

SetSourceId sets SourceId field to given value.


### GetSourceName

`func (o *AIAgentProviderV2) GetSourceName() string`

GetSourceName returns the SourceName field if non-nil, zero value otherwise.

### GetSourceNameOk

`func (o *AIAgentProviderV2) GetSourceNameOk() (*string, bool)`

GetSourceNameOk returns a tuple with the SourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceName

`func (o *AIAgentProviderV2) SetSourceName(v string)`

SetSourceName sets SourceName field to given value.


### GetSourceOrn

`func (o *AIAgentProviderV2) GetSourceOrn() string`

GetSourceOrn returns the SourceOrn field if non-nil, zero value otherwise.

### GetSourceOrnOk

`func (o *AIAgentProviderV2) GetSourceOrnOk() (*string, bool)`

GetSourceOrnOk returns a tuple with the SourceOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceOrn

`func (o *AIAgentProviderV2) SetSourceOrn(v string)`

SetSourceOrn sets SourceOrn field to given value.


### GetSourceType

`func (o *AIAgentProviderV2) GetSourceType() string`

GetSourceType returns the SourceType field if non-nil, zero value otherwise.

### GetSourceTypeOk

`func (o *AIAgentProviderV2) GetSourceTypeOk() (*string, bool)`

GetSourceTypeOk returns a tuple with the SourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceType

`func (o *AIAgentProviderV2) SetSourceType(v string)`

SetSourceType sets SourceType field to given value.


### GetStatus

`func (o *AIAgentProviderV2) GetStatus() AIAgentProviderStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AIAgentProviderV2) GetStatusOk() (*AIAgentProviderStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AIAgentProviderV2) SetStatus(v AIAgentProviderStatus)`

SetStatus sets Status field to given value.


### GetStage

`func (o *AIAgentProviderV2) GetStage() AIAgentProviderStage`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *AIAgentProviderV2) GetStageOk() (*AIAgentProviderStage, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *AIAgentProviderV2) SetStage(v AIAgentProviderStage)`

SetStage sets Stage field to given value.

### HasStage

`func (o *AIAgentProviderV2) HasStage() bool`

HasStage returns a boolean if a field has been set.

### GetDeDupExpression

`func (o *AIAgentProviderV2) GetDeDupExpression() string`

GetDeDupExpression returns the DeDupExpression field if non-nil, zero value otherwise.

### GetDeDupExpressionOk

`func (o *AIAgentProviderV2) GetDeDupExpressionOk() (*string, bool)`

GetDeDupExpressionOk returns a tuple with the DeDupExpression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeDupExpression

`func (o *AIAgentProviderV2) SetDeDupExpression(v string)`

SetDeDupExpression sets DeDupExpression field to given value.

### HasDeDupExpression

`func (o *AIAgentProviderV2) HasDeDupExpression() bool`

HasDeDupExpression returns a boolean if a field has been set.

### GetImportInProgress

`func (o *AIAgentProviderV2) GetImportInProgress() bool`

GetImportInProgress returns the ImportInProgress field if non-nil, zero value otherwise.

### GetImportInProgressOk

`func (o *AIAgentProviderV2) GetImportInProgressOk() (*bool, bool)`

GetImportInProgressOk returns a tuple with the ImportInProgress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImportInProgress

`func (o *AIAgentProviderV2) SetImportInProgress(v bool)`

SetImportInProgress sets ImportInProgress field to given value.

### HasImportInProgress

`func (o *AIAgentProviderV2) HasImportInProgress() bool`

HasImportInProgress returns a boolean if a field has been set.

### GetEmbedded

`func (o *AIAgentProviderV2) GetEmbedded() AIAgentProviderEmbedded`

GetEmbedded returns the Embedded field if non-nil, zero value otherwise.

### GetEmbeddedOk

`func (o *AIAgentProviderV2) GetEmbeddedOk() (*AIAgentProviderEmbedded, bool)`

GetEmbeddedOk returns a tuple with the Embedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedded

`func (o *AIAgentProviderV2) SetEmbedded(v AIAgentProviderEmbedded)`

SetEmbedded sets Embedded field to given value.

### HasEmbedded

`func (o *AIAgentProviderV2) HasEmbedded() bool`

HasEmbedded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


