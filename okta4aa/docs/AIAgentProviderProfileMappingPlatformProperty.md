# AIAgentProviderProfileMappingPlatformProperty

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Platform** | **string** | The hosting platform of the AI agent. Required when &#x60;externalId&#x60; is provided. | 
**SourceExpression** | **string** | OEL expression that maps the source attribute value to the target field, for this platform only | 

## Methods

### NewAIAgentProviderProfileMappingPlatformProperty

`func NewAIAgentProviderProfileMappingPlatformProperty(platform string, sourceExpression string, ) *AIAgentProviderProfileMappingPlatformProperty`

NewAIAgentProviderProfileMappingPlatformProperty instantiates a new AIAgentProviderProfileMappingPlatformProperty object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentProviderProfileMappingPlatformPropertyWithDefaults

`func NewAIAgentProviderProfileMappingPlatformPropertyWithDefaults() *AIAgentProviderProfileMappingPlatformProperty`

NewAIAgentProviderProfileMappingPlatformPropertyWithDefaults instantiates a new AIAgentProviderProfileMappingPlatformProperty object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPlatform

`func (o *AIAgentProviderProfileMappingPlatformProperty) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *AIAgentProviderProfileMappingPlatformProperty) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *AIAgentProviderProfileMappingPlatformProperty) SetPlatform(v string)`

SetPlatform sets Platform field to given value.


### GetSourceExpression

`func (o *AIAgentProviderProfileMappingPlatformProperty) GetSourceExpression() string`

GetSourceExpression returns the SourceExpression field if non-nil, zero value otherwise.

### GetSourceExpressionOk

`func (o *AIAgentProviderProfileMappingPlatformProperty) GetSourceExpressionOk() (*string, bool)`

GetSourceExpressionOk returns a tuple with the SourceExpression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceExpression

`func (o *AIAgentProviderProfileMappingPlatformProperty) SetSourceExpression(v string)`

SetSourceExpression sets SourceExpression field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


