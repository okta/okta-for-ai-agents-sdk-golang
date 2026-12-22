# AIAgentProviderProfileMappingProperty

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SourceExpression** | Pointer to **string** | OEL expression that maps the source attribute value to the target field | [optional] 
**TargetField** | Pointer to **string** | Target AI agent profile attribute name | [optional] 
**PerPlatform** | Pointer to [**[]AIAgentProviderProfileMappingPlatformProperty**](AIAgentProviderProfileMappingPlatformProperty.md) | Optional per-platform sources for this attribute, for integrations covering several platforms whose source fields differ. On a write, the service composes &#x60;sourceExpression&#x60; from these entries and stores the composed expression. On a read, &#x60;sourceExpression&#x60; is always populated and this array accompanies it when the attribute&#39;s source differs per platform. Each entry updates only the platform it names. Platforms that you don&#39;t include keep their current sources, and an entry with an empty &#x60;sourceExpression&#x60; removes that platform&#39;s source.  | [optional] 

## Methods

### NewAIAgentProviderProfileMappingProperty

`func NewAIAgentProviderProfileMappingProperty() *AIAgentProviderProfileMappingProperty`

NewAIAgentProviderProfileMappingProperty instantiates a new AIAgentProviderProfileMappingProperty object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentProviderProfileMappingPropertyWithDefaults

`func NewAIAgentProviderProfileMappingPropertyWithDefaults() *AIAgentProviderProfileMappingProperty`

NewAIAgentProviderProfileMappingPropertyWithDefaults instantiates a new AIAgentProviderProfileMappingProperty object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSourceExpression

`func (o *AIAgentProviderProfileMappingProperty) GetSourceExpression() string`

GetSourceExpression returns the SourceExpression field if non-nil, zero value otherwise.

### GetSourceExpressionOk

`func (o *AIAgentProviderProfileMappingProperty) GetSourceExpressionOk() (*string, bool)`

GetSourceExpressionOk returns a tuple with the SourceExpression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceExpression

`func (o *AIAgentProviderProfileMappingProperty) SetSourceExpression(v string)`

SetSourceExpression sets SourceExpression field to given value.

### HasSourceExpression

`func (o *AIAgentProviderProfileMappingProperty) HasSourceExpression() bool`

HasSourceExpression returns a boolean if a field has been set.

### GetTargetField

`func (o *AIAgentProviderProfileMappingProperty) GetTargetField() string`

GetTargetField returns the TargetField field if non-nil, zero value otherwise.

### GetTargetFieldOk

`func (o *AIAgentProviderProfileMappingProperty) GetTargetFieldOk() (*string, bool)`

GetTargetFieldOk returns a tuple with the TargetField field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetField

`func (o *AIAgentProviderProfileMappingProperty) SetTargetField(v string)`

SetTargetField sets TargetField field to given value.

### HasTargetField

`func (o *AIAgentProviderProfileMappingProperty) HasTargetField() bool`

HasTargetField returns a boolean if a field has been set.

### GetPerPlatform

`func (o *AIAgentProviderProfileMappingProperty) GetPerPlatform() []AIAgentProviderProfileMappingPlatformProperty`

GetPerPlatform returns the PerPlatform field if non-nil, zero value otherwise.

### GetPerPlatformOk

`func (o *AIAgentProviderProfileMappingProperty) GetPerPlatformOk() (*[]AIAgentProviderProfileMappingPlatformProperty, bool)`

GetPerPlatformOk returns a tuple with the PerPlatform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerPlatform

`func (o *AIAgentProviderProfileMappingProperty) SetPerPlatform(v []AIAgentProviderProfileMappingPlatformProperty)`

SetPerPlatform sets PerPlatform field to given value.

### HasPerPlatform

`func (o *AIAgentProviderProfileMappingProperty) HasPerPlatform() bool`

HasPerPlatform returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


