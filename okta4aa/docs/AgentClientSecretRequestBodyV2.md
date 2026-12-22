# AgentClientSecretRequestBodyV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientSecret** | Pointer to **string** | The client secret string. If not provided, Okta generates a secure random secret. | [optional] 
**Status** | Pointer to **string** | Status of the client secret | [optional] 

## Methods

### NewAgentClientSecretRequestBodyV2

`func NewAgentClientSecretRequestBodyV2() *AgentClientSecretRequestBodyV2`

NewAgentClientSecretRequestBodyV2 instantiates a new AgentClientSecretRequestBodyV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentClientSecretRequestBodyV2WithDefaults

`func NewAgentClientSecretRequestBodyV2WithDefaults() *AgentClientSecretRequestBodyV2`

NewAgentClientSecretRequestBodyV2WithDefaults instantiates a new AgentClientSecretRequestBodyV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientSecret

`func (o *AgentClientSecretRequestBodyV2) GetClientSecret() string`

GetClientSecret returns the ClientSecret field if non-nil, zero value otherwise.

### GetClientSecretOk

`func (o *AgentClientSecretRequestBodyV2) GetClientSecretOk() (*string, bool)`

GetClientSecretOk returns a tuple with the ClientSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientSecret

`func (o *AgentClientSecretRequestBodyV2) SetClientSecret(v string)`

SetClientSecret sets ClientSecret field to given value.

### HasClientSecret

`func (o *AgentClientSecretRequestBodyV2) HasClientSecret() bool`

HasClientSecret returns a boolean if a field has been set.

### GetStatus

`func (o *AgentClientSecretRequestBodyV2) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AgentClientSecretRequestBodyV2) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AgentClientSecretRequestBodyV2) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AgentClientSecretRequestBodyV2) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


