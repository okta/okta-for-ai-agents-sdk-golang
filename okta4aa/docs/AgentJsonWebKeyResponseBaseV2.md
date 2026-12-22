# AgentJsonWebKeyResponseBaseV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | Pointer to **string** | Timestamp of when the AI agent JSON Web Key was created | [optional] [readonly] 
**Id** | Pointer to **string** | The unique identifier of the AI agent JSON Web Key | [optional] [readonly] 
**LastUpdated** | Pointer to **string** | Timestamp of when the AI agent JSON Web Key was last updated | [optional] [readonly] 
**Links** | Pointer to [**AgentCredentialLinksV2**](AgentCredentialLinksV2.md) |  | [optional] 

## Methods

### NewAgentJsonWebKeyResponseBaseV2

`func NewAgentJsonWebKeyResponseBaseV2() *AgentJsonWebKeyResponseBaseV2`

NewAgentJsonWebKeyResponseBaseV2 instantiates a new AgentJsonWebKeyResponseBaseV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentJsonWebKeyResponseBaseV2WithDefaults

`func NewAgentJsonWebKeyResponseBaseV2WithDefaults() *AgentJsonWebKeyResponseBaseV2`

NewAgentJsonWebKeyResponseBaseV2WithDefaults instantiates a new AgentJsonWebKeyResponseBaseV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *AgentJsonWebKeyResponseBaseV2) GetCreated() string`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AgentJsonWebKeyResponseBaseV2) GetCreatedOk() (*string, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AgentJsonWebKeyResponseBaseV2) SetCreated(v string)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *AgentJsonWebKeyResponseBaseV2) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetId

`func (o *AgentJsonWebKeyResponseBaseV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AgentJsonWebKeyResponseBaseV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AgentJsonWebKeyResponseBaseV2) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AgentJsonWebKeyResponseBaseV2) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLastUpdated

`func (o *AgentJsonWebKeyResponseBaseV2) GetLastUpdated() string`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *AgentJsonWebKeyResponseBaseV2) GetLastUpdatedOk() (*string, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *AgentJsonWebKeyResponseBaseV2) SetLastUpdated(v string)`

SetLastUpdated sets LastUpdated field to given value.

### HasLastUpdated

`func (o *AgentJsonWebKeyResponseBaseV2) HasLastUpdated() bool`

HasLastUpdated returns a boolean if a field has been set.

### GetLinks

`func (o *AgentJsonWebKeyResponseBaseV2) GetLinks() AgentCredentialLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AgentJsonWebKeyResponseBaseV2) GetLinksOk() (*AgentCredentialLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AgentJsonWebKeyResponseBaseV2) SetLinks(v AgentCredentialLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AgentJsonWebKeyResponseBaseV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


