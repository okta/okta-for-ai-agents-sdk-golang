# CreateAIAgentRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Profile** | [**AIAgentProfile**](AIAgentProfile.md) |  | 
**ResourceUrl** | Pointer to **string** | The resource URL for the agent-to-agent (A2A) server associated with this AI agent. When provided, an A2A resource server is automatically created for this agent. This field is immutable after creation. | [optional] 
**SignOnProvider** | Pointer to [**WorkloadPrincipalSignOnProviderRequest**](WorkloadPrincipalSignOnProviderRequest.md) |  | [optional] 
**OauthClient** | Pointer to [**WorkloadPrincipalOAuthClientCimdRequest**](WorkloadPrincipalOAuthClientCimdRequest.md) |  | [optional] 

## Methods

### NewCreateAIAgentRequestV2

`func NewCreateAIAgentRequestV2(profile AIAgentProfile, ) *CreateAIAgentRequestV2`

NewCreateAIAgentRequestV2 instantiates a new CreateAIAgentRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAIAgentRequestV2WithDefaults

`func NewCreateAIAgentRequestV2WithDefaults() *CreateAIAgentRequestV2`

NewCreateAIAgentRequestV2WithDefaults instantiates a new CreateAIAgentRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProfile

`func (o *CreateAIAgentRequestV2) GetProfile() AIAgentProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *CreateAIAgentRequestV2) GetProfileOk() (*AIAgentProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *CreateAIAgentRequestV2) SetProfile(v AIAgentProfile)`

SetProfile sets Profile field to given value.


### GetResourceUrl

`func (o *CreateAIAgentRequestV2) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *CreateAIAgentRequestV2) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *CreateAIAgentRequestV2) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.

### HasResourceUrl

`func (o *CreateAIAgentRequestV2) HasResourceUrl() bool`

HasResourceUrl returns a boolean if a field has been set.

### GetSignOnProvider

`func (o *CreateAIAgentRequestV2) GetSignOnProvider() WorkloadPrincipalSignOnProviderRequest`

GetSignOnProvider returns the SignOnProvider field if non-nil, zero value otherwise.

### GetSignOnProviderOk

`func (o *CreateAIAgentRequestV2) GetSignOnProviderOk() (*WorkloadPrincipalSignOnProviderRequest, bool)`

GetSignOnProviderOk returns a tuple with the SignOnProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignOnProvider

`func (o *CreateAIAgentRequestV2) SetSignOnProvider(v WorkloadPrincipalSignOnProviderRequest)`

SetSignOnProvider sets SignOnProvider field to given value.

### HasSignOnProvider

`func (o *CreateAIAgentRequestV2) HasSignOnProvider() bool`

HasSignOnProvider returns a boolean if a field has been set.

### GetOauthClient

`func (o *CreateAIAgentRequestV2) GetOauthClient() WorkloadPrincipalOAuthClientCimdRequest`

GetOauthClient returns the OauthClient field if non-nil, zero value otherwise.

### GetOauthClientOk

`func (o *CreateAIAgentRequestV2) GetOauthClientOk() (*WorkloadPrincipalOAuthClientCimdRequest, bool)`

GetOauthClientOk returns a tuple with the OauthClient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClient

`func (o *CreateAIAgentRequestV2) SetOauthClient(v WorkloadPrincipalOAuthClientCimdRequest)`

SetOauthClient sets OauthClient field to given value.

### HasOauthClient

`func (o *CreateAIAgentRequestV2) HasOauthClient() bool`

HasOauthClient returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


