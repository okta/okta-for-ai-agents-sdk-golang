# ListAgentJwkV2200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]AgentJsonSigningKeyResponseV2**](AgentJsonSigningKeyResponseV2.md) |  | 
**Links** | Pointer to [**AgentCredentialListLinksV2**](AgentCredentialListLinksV2.md) |  | [optional] 

## Methods

### NewListAgentJwkV2200Response

`func NewListAgentJwkV2200Response(data []AgentJsonSigningKeyResponseV2, ) *ListAgentJwkV2200Response`

NewListAgentJwkV2200Response instantiates a new ListAgentJwkV2200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAgentJwkV2200ResponseWithDefaults

`func NewListAgentJwkV2200ResponseWithDefaults() *ListAgentJwkV2200Response`

NewListAgentJwkV2200ResponseWithDefaults instantiates a new ListAgentJwkV2200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListAgentJwkV2200Response) GetData() []AgentJsonSigningKeyResponseV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListAgentJwkV2200Response) GetDataOk() (*[]AgentJsonSigningKeyResponseV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListAgentJwkV2200Response) SetData(v []AgentJsonSigningKeyResponseV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListAgentJwkV2200Response) GetLinks() AgentCredentialListLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListAgentJwkV2200Response) GetLinksOk() (*AgentCredentialListLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListAgentJwkV2200Response) SetLinks(v AgentCredentialListLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListAgentJwkV2200Response) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


