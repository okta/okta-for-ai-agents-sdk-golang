# WorkloadPrincipalOAuthClient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientId** | **string** | The workload principal&#39;s OAuth &#x60;clientId&#x60;. | [readonly] 
**Type** | Pointer to **string** | OAuth client type. The value is &#x60;CIMD&#x60; for CIMD-based agent registration. | [optional] [readonly] 

## Methods

### NewWorkloadPrincipalOAuthClient

`func NewWorkloadPrincipalOAuthClient(clientId string, ) *WorkloadPrincipalOAuthClient`

NewWorkloadPrincipalOAuthClient instantiates a new WorkloadPrincipalOAuthClient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkloadPrincipalOAuthClientWithDefaults

`func NewWorkloadPrincipalOAuthClientWithDefaults() *WorkloadPrincipalOAuthClient`

NewWorkloadPrincipalOAuthClientWithDefaults instantiates a new WorkloadPrincipalOAuthClient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientId

`func (o *WorkloadPrincipalOAuthClient) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *WorkloadPrincipalOAuthClient) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *WorkloadPrincipalOAuthClient) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetType

`func (o *WorkloadPrincipalOAuthClient) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *WorkloadPrincipalOAuthClient) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *WorkloadPrincipalOAuthClient) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *WorkloadPrincipalOAuthClient) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


