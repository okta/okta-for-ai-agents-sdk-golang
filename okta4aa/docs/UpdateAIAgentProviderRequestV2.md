# UpdateAIAgentProviderRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Configuration** | Pointer to **map[string]interface{}** | Provider-specific configuration used to connect to the AI agent provider and import agents. The properties depend on the type of the source. | [optional] 
**Owners** | Pointer to [**NullableUpdateAIAgentProviderRequestV2Owners**](UpdateAIAgentProviderRequestV2Owners.md) |  | [optional] 
**Schedule** | Pointer to [**NullableUpdateAIAgentProviderRequestV2Schedule**](UpdateAIAgentProviderRequestV2Schedule.md) |  | [optional] 
**Stage** | Pointer to [**NullablePatchAIAgentProviderStage**](PatchAIAgentProviderStage.md) |  | [optional] 
**DeDupExpression** | Pointer to **NullableString** | Expression to uniquely identify imported agents. If not provided, the default behavior is to use the agent&#39;s external ID as the unique identifier. | [optional] 

## Methods

### NewUpdateAIAgentProviderRequestV2

`func NewUpdateAIAgentProviderRequestV2() *UpdateAIAgentProviderRequestV2`

NewUpdateAIAgentProviderRequestV2 instantiates a new UpdateAIAgentProviderRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateAIAgentProviderRequestV2WithDefaults

`func NewUpdateAIAgentProviderRequestV2WithDefaults() *UpdateAIAgentProviderRequestV2`

NewUpdateAIAgentProviderRequestV2WithDefaults instantiates a new UpdateAIAgentProviderRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfiguration

`func (o *UpdateAIAgentProviderRequestV2) GetConfiguration() map[string]interface{}`

GetConfiguration returns the Configuration field if non-nil, zero value otherwise.

### GetConfigurationOk

`func (o *UpdateAIAgentProviderRequestV2) GetConfigurationOk() (*map[string]interface{}, bool)`

GetConfigurationOk returns a tuple with the Configuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfiguration

`func (o *UpdateAIAgentProviderRequestV2) SetConfiguration(v map[string]interface{})`

SetConfiguration sets Configuration field to given value.

### HasConfiguration

`func (o *UpdateAIAgentProviderRequestV2) HasConfiguration() bool`

HasConfiguration returns a boolean if a field has been set.

### SetConfigurationNil

`func (o *UpdateAIAgentProviderRequestV2) SetConfigurationNil(b bool)`

 SetConfigurationNil sets the value for Configuration to be an explicit nil

### UnsetConfiguration
`func (o *UpdateAIAgentProviderRequestV2) UnsetConfiguration()`

UnsetConfiguration ensures that no value is present for Configuration, not even an explicit nil
### GetOwners

`func (o *UpdateAIAgentProviderRequestV2) GetOwners() UpdateAIAgentProviderRequestV2Owners`

GetOwners returns the Owners field if non-nil, zero value otherwise.

### GetOwnersOk

`func (o *UpdateAIAgentProviderRequestV2) GetOwnersOk() (*UpdateAIAgentProviderRequestV2Owners, bool)`

GetOwnersOk returns a tuple with the Owners field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwners

`func (o *UpdateAIAgentProviderRequestV2) SetOwners(v UpdateAIAgentProviderRequestV2Owners)`

SetOwners sets Owners field to given value.

### HasOwners

`func (o *UpdateAIAgentProviderRequestV2) HasOwners() bool`

HasOwners returns a boolean if a field has been set.

### SetOwnersNil

`func (o *UpdateAIAgentProviderRequestV2) SetOwnersNil(b bool)`

 SetOwnersNil sets the value for Owners to be an explicit nil

### UnsetOwners
`func (o *UpdateAIAgentProviderRequestV2) UnsetOwners()`

UnsetOwners ensures that no value is present for Owners, not even an explicit nil
### GetSchedule

`func (o *UpdateAIAgentProviderRequestV2) GetSchedule() UpdateAIAgentProviderRequestV2Schedule`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *UpdateAIAgentProviderRequestV2) GetScheduleOk() (*UpdateAIAgentProviderRequestV2Schedule, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *UpdateAIAgentProviderRequestV2) SetSchedule(v UpdateAIAgentProviderRequestV2Schedule)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *UpdateAIAgentProviderRequestV2) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.

### SetScheduleNil

`func (o *UpdateAIAgentProviderRequestV2) SetScheduleNil(b bool)`

 SetScheduleNil sets the value for Schedule to be an explicit nil

### UnsetSchedule
`func (o *UpdateAIAgentProviderRequestV2) UnsetSchedule()`

UnsetSchedule ensures that no value is present for Schedule, not even an explicit nil
### GetStage

`func (o *UpdateAIAgentProviderRequestV2) GetStage() PatchAIAgentProviderStage`

GetStage returns the Stage field if non-nil, zero value otherwise.

### GetStageOk

`func (o *UpdateAIAgentProviderRequestV2) GetStageOk() (*PatchAIAgentProviderStage, bool)`

GetStageOk returns a tuple with the Stage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStage

`func (o *UpdateAIAgentProviderRequestV2) SetStage(v PatchAIAgentProviderStage)`

SetStage sets Stage field to given value.

### HasStage

`func (o *UpdateAIAgentProviderRequestV2) HasStage() bool`

HasStage returns a boolean if a field has been set.

### SetStageNil

`func (o *UpdateAIAgentProviderRequestV2) SetStageNil(b bool)`

 SetStageNil sets the value for Stage to be an explicit nil

### UnsetStage
`func (o *UpdateAIAgentProviderRequestV2) UnsetStage()`

UnsetStage ensures that no value is present for Stage, not even an explicit nil
### GetDeDupExpression

`func (o *UpdateAIAgentProviderRequestV2) GetDeDupExpression() string`

GetDeDupExpression returns the DeDupExpression field if non-nil, zero value otherwise.

### GetDeDupExpressionOk

`func (o *UpdateAIAgentProviderRequestV2) GetDeDupExpressionOk() (*string, bool)`

GetDeDupExpressionOk returns a tuple with the DeDupExpression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeDupExpression

`func (o *UpdateAIAgentProviderRequestV2) SetDeDupExpression(v string)`

SetDeDupExpression sets DeDupExpression field to given value.

### HasDeDupExpression

`func (o *UpdateAIAgentProviderRequestV2) HasDeDupExpression() bool`

HasDeDupExpression returns a boolean if a field has been set.

### SetDeDupExpressionNil

`func (o *UpdateAIAgentProviderRequestV2) SetDeDupExpressionNil(b bool)`

 SetDeDupExpressionNil sets the value for DeDupExpression to be an explicit nil

### UnsetDeDupExpression
`func (o *UpdateAIAgentProviderRequestV2) UnsetDeDupExpression()`

UnsetDeDupExpression ensures that no value is present for DeDupExpression, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


