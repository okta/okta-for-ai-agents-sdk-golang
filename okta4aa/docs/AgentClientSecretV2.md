# AgentClientSecretV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientSecret** | Pointer to **string** | The client secret string. Only returned in plaintext on creation. | [optional] [readonly] 
**Created** | Pointer to **string** | Timestamp when the client secret was created | [optional] [readonly] 
**Id** | Pointer to **string** | The unique ID of the AI agent client secret | [optional] [readonly] 
**LastUpdated** | Pointer to **string** | Timestamp when the client secret was last updated | [optional] [readonly] 
**SecretHash** | Pointer to **string** | Hash of the client secret | [optional] [readonly] 
**Status** | Pointer to **string** | Status of the AI agent client secret | [optional] [default to "ACTIVE"]
**Links** | Pointer to [**AgentCredentialLinksV2**](AgentCredentialLinksV2.md) |  | [optional] 

## Methods

### NewAgentClientSecretV2

`func NewAgentClientSecretV2() *AgentClientSecretV2`

NewAgentClientSecretV2 instantiates a new AgentClientSecretV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentClientSecretV2WithDefaults

`func NewAgentClientSecretV2WithDefaults() *AgentClientSecretV2`

NewAgentClientSecretV2WithDefaults instantiates a new AgentClientSecretV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientSecret

`func (o *AgentClientSecretV2) GetClientSecret() string`

GetClientSecret returns the ClientSecret field if non-nil, zero value otherwise.

### GetClientSecretOk

`func (o *AgentClientSecretV2) GetClientSecretOk() (*string, bool)`

GetClientSecretOk returns a tuple with the ClientSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientSecret

`func (o *AgentClientSecretV2) SetClientSecret(v string)`

SetClientSecret sets ClientSecret field to given value.

### HasClientSecret

`func (o *AgentClientSecretV2) HasClientSecret() bool`

HasClientSecret returns a boolean if a field has been set.

### GetCreated

`func (o *AgentClientSecretV2) GetCreated() string`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AgentClientSecretV2) GetCreatedOk() (*string, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AgentClientSecretV2) SetCreated(v string)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *AgentClientSecretV2) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetId

`func (o *AgentClientSecretV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AgentClientSecretV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AgentClientSecretV2) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AgentClientSecretV2) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLastUpdated

`func (o *AgentClientSecretV2) GetLastUpdated() string`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *AgentClientSecretV2) GetLastUpdatedOk() (*string, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *AgentClientSecretV2) SetLastUpdated(v string)`

SetLastUpdated sets LastUpdated field to given value.

### HasLastUpdated

`func (o *AgentClientSecretV2) HasLastUpdated() bool`

HasLastUpdated returns a boolean if a field has been set.

### GetSecretHash

`func (o *AgentClientSecretV2) GetSecretHash() string`

GetSecretHash returns the SecretHash field if non-nil, zero value otherwise.

### GetSecretHashOk

`func (o *AgentClientSecretV2) GetSecretHashOk() (*string, bool)`

GetSecretHashOk returns a tuple with the SecretHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecretHash

`func (o *AgentClientSecretV2) SetSecretHash(v string)`

SetSecretHash sets SecretHash field to given value.

### HasSecretHash

`func (o *AgentClientSecretV2) HasSecretHash() bool`

HasSecretHash returns a boolean if a field has been set.

### GetStatus

`func (o *AgentClientSecretV2) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AgentClientSecretV2) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AgentClientSecretV2) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AgentClientSecretV2) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetLinks

`func (o *AgentClientSecretV2) GetLinks() AgentCredentialLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AgentClientSecretV2) GetLinksOk() (*AgentCredentialLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AgentClientSecretV2) SetLinks(v AgentCredentialLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AgentClientSecretV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


