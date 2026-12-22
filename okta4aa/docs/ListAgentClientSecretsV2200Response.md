# ListAgentClientSecretsV2200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]AgentClientSecretV2**](AgentClientSecretV2.md) |  | 
**Links** | Pointer to [**AgentCredentialListLinksV2**](AgentCredentialListLinksV2.md) |  | [optional] 

## Methods

### NewListAgentClientSecretsV2200Response

`func NewListAgentClientSecretsV2200Response(data []AgentClientSecretV2, ) *ListAgentClientSecretsV2200Response`

NewListAgentClientSecretsV2200Response instantiates a new ListAgentClientSecretsV2200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAgentClientSecretsV2200ResponseWithDefaults

`func NewListAgentClientSecretsV2200ResponseWithDefaults() *ListAgentClientSecretsV2200Response`

NewListAgentClientSecretsV2200ResponseWithDefaults instantiates a new ListAgentClientSecretsV2200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListAgentClientSecretsV2200Response) GetData() []AgentClientSecretV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListAgentClientSecretsV2200Response) GetDataOk() (*[]AgentClientSecretV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListAgentClientSecretsV2200Response) SetData(v []AgentClientSecretV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListAgentClientSecretsV2200Response) GetLinks() AgentCredentialListLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListAgentClientSecretsV2200Response) GetLinksOk() (*AgentCredentialListLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListAgentClientSecretsV2200Response) SetLinks(v AgentCredentialListLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListAgentClientSecretsV2200Response) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


