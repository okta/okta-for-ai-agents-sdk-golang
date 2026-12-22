# ValidateAIAgentProviderRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Configuration** | **map[string]interface{}** | Provider-specific configuration used to connect to the AI agent provider and import agents. The properties depend on the type of the source. | 
**SourceOrn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the source | 

## Methods

### NewValidateAIAgentProviderRequestV2

`func NewValidateAIAgentProviderRequestV2(configuration map[string]interface{}, sourceOrn string, ) *ValidateAIAgentProviderRequestV2`

NewValidateAIAgentProviderRequestV2 instantiates a new ValidateAIAgentProviderRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewValidateAIAgentProviderRequestV2WithDefaults

`func NewValidateAIAgentProviderRequestV2WithDefaults() *ValidateAIAgentProviderRequestV2`

NewValidateAIAgentProviderRequestV2WithDefaults instantiates a new ValidateAIAgentProviderRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfiguration

`func (o *ValidateAIAgentProviderRequestV2) GetConfiguration() map[string]interface{}`

GetConfiguration returns the Configuration field if non-nil, zero value otherwise.

### GetConfigurationOk

`func (o *ValidateAIAgentProviderRequestV2) GetConfigurationOk() (*map[string]interface{}, bool)`

GetConfigurationOk returns a tuple with the Configuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfiguration

`func (o *ValidateAIAgentProviderRequestV2) SetConfiguration(v map[string]interface{})`

SetConfiguration sets Configuration field to given value.


### GetSourceOrn

`func (o *ValidateAIAgentProviderRequestV2) GetSourceOrn() string`

GetSourceOrn returns the SourceOrn field if non-nil, zero value otherwise.

### GetSourceOrnOk

`func (o *ValidateAIAgentProviderRequestV2) GetSourceOrnOk() (*string, bool)`

GetSourceOrnOk returns a tuple with the SourceOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceOrn

`func (o *ValidateAIAgentProviderRequestV2) SetSourceOrn(v string)`

SetSourceOrn sets SourceOrn field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


