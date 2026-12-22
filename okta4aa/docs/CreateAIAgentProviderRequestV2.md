# CreateAIAgentProviderRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Configuration** | **map[string]interface{}** | Provider-specific configuration used to connect to the AI agent provider and import agents. The properties depend on the type of the source. | 
**Owners** | Pointer to [**Owners**](Owners.md) |  | [optional] 
**Schedule** | Pointer to [**Schedule**](Schedule.md) |  | [optional] 
**SourceOrn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the source | 
**Stage** | Pointer to [**AIAgentProviderStage**](AIAgentProviderStage.md) |  | [optional] 
**DeDupExpression** | Pointer to **string** | Expression to uniquely identify imported agents. If not provided, the default behavior is to use the agent&#39;s external ID as the unique identifier. | [optional] 

## Methods

### NewCreateAIAgentProviderRequestV2

`func NewCreateAIAgentProviderRequestV2(configuration map[string]interface{}, sourceOrn string, ) *CreateAIAgentProviderRequestV2`

NewCreateAIAgentProviderRequestV2 instantiates a new CreateAIAgentProviderRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAIAgentProviderRequestV2WithDefaults

`func NewCreateAIAgentProviderRequestV2WithDefaults() *CreateAIAgentProviderRequestV2`

NewCreateAIAgentProviderRequestV2WithDefaults instantiates a new CreateAIAgentProviderRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfiguration

`func (o *CreateAIAgentProviderRequestV2) GetConfiguration() map[string]interface{}`

GetConfiguration returns the Configuration field if non-nil, zero value otherwise.

### GetConfigurationOk

`func (o *CreateAIAgentProviderRequestV2) GetConfigurationOk() (*map[string]interface{}, bool)`

GetConfigurationOk returns a tuple with the Configuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfiguration

`func (o *CreateAIAgentProviderRequestV2) SetConfiguration(v map[string]interface{})`

SetConfiguration sets Configuration field to given value.


### GetOwners

`func (o *CreateAIAgentProviderRequestV2) GetOwners() Owners`

GetOwners returns the Owners field if non-nil, zero value otherwise.

### GetOwnersOk

`func (o *CreateAIAgentProviderRequestV2) GetOwnersOk() (*Owners, bool)`

GetOwnersOk returns a tuple with the Owners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwners

`func (o *CreateAIAgentProviderRequestV2) SetOwners(v Owners)`

SetOwners sets Owners field to given value.

### HasOwners

`func (o *CreateAIAgentProviderRequestV2) HasOwners() bool`

HasOwners returns a boolean if a field has been set.

### GetSchedule

`func (o *CreateAIAgentProviderRequestV2) GetSchedule() Schedule`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *CreateAIAgentProviderRequestV2) GetScheduleOk() (*Schedule, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *CreateAIAgentProviderRequestV2) SetSchedule(v Schedule)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *CreateAIAgentProviderRequestV2) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.

### GetSourceOrn

`func (o *CreateAIAgentProviderRequestV2) GetSourceOrn() string`

GetSourceOrn returns the SourceOrn field if non-nil, zero value otherwise.

### GetSourceOrnOk

`func (o *CreateAIAgentProviderRequestV2) GetSourceOrnOk() (*string, bool)`

GetSourceOrnOk returns a tuple with the SourceOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceOrn

`func (o *CreateAIAgentProviderRequestV2) SetSourceOrn(v string)`

SetSourceOrn sets SourceOrn field to given value.


### GetStage

`func (o *CreateAIAgentProviderRequestV2) GetStage() AIAgentProviderStage`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *CreateAIAgentProviderRequestV2) GetStageOk() (*AIAgentProviderStage, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *CreateAIAgentProviderRequestV2) SetStage(v AIAgentProviderStage)`

SetStage sets Stage field to given value.

### HasStage

`func (o *CreateAIAgentProviderRequestV2) HasStage() bool`

HasStage returns a boolean if a field has been set.

### GetDeDupExpression

`func (o *CreateAIAgentProviderRequestV2) GetDeDupExpression() string`

GetDeDupExpression returns the DeDupExpression field if non-nil, zero value otherwise.

### GetDeDupExpressionOk

`func (o *CreateAIAgentProviderRequestV2) GetDeDupExpressionOk() (*string, bool)`

GetDeDupExpressionOk returns a tuple with the DeDupExpression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeDupExpression

`func (o *CreateAIAgentProviderRequestV2) SetDeDupExpression(v string)`

SetDeDupExpression sets DeDupExpression field to given value.

### HasDeDupExpression

`func (o *CreateAIAgentProviderRequestV2) HasDeDupExpression() bool`

HasDeDupExpression returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


