# PatchAIAgentRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Profile** | Pointer to [**PatchAIAgentProfile**](PatchAIAgentProfile.md) |  | [optional] 
**ResourceUrl** | Pointer to **NullableString** | The resource URL for the agent-to-agent (A2A) server that is associated with this AI agent. When provided, an A2A resource server is automatically created for this agent. This field can only be set once, and only for agents that don&#39;t already have an associated A2A server. | [optional] 
**SignOnProvider** | Pointer to [**NullablePatchWorkloadPrincipalSignOnProviderRequest**](PatchWorkloadPrincipalSignOnProviderRequest.md) |  | [optional] 
**OauthClient** | Pointer to [**WorkloadPrincipalOAuthClientCimdRequest**](WorkloadPrincipalOAuthClientCimdRequest.md) |  | [optional] 

## Methods

### NewPatchAIAgentRequestV2

`func NewPatchAIAgentRequestV2() *PatchAIAgentRequestV2`

NewPatchAIAgentRequestV2 instantiates a new PatchAIAgentRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPatchAIAgentRequestV2WithDefaults

`func NewPatchAIAgentRequestV2WithDefaults() *PatchAIAgentRequestV2`

NewPatchAIAgentRequestV2WithDefaults instantiates a new PatchAIAgentRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProfile

`func (o *PatchAIAgentRequestV2) GetProfile() PatchAIAgentProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *PatchAIAgentRequestV2) GetProfileOk() (*PatchAIAgentProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *PatchAIAgentRequestV2) SetProfile(v PatchAIAgentProfile)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *PatchAIAgentRequestV2) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetResourceUrl

`func (o *PatchAIAgentRequestV2) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *PatchAIAgentRequestV2) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *PatchAIAgentRequestV2) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.

### HasResourceUrl

`func (o *PatchAIAgentRequestV2) HasResourceUrl() bool`

HasResourceUrl returns a boolean if a field has been set.

### SetResourceUrlNil

`func (o *PatchAIAgentRequestV2) SetResourceUrlNil(b bool)`

 SetResourceUrlNil sets the value for ResourceUrl to be an explicit nil

### UnsetResourceUrl
`func (o *PatchAIAgentRequestV2) UnsetResourceUrl()`

UnsetResourceUrl ensures that no value is present for ResourceUrl, not even an explicit nil
### GetSignOnProvider

`func (o *PatchAIAgentRequestV2) GetSignOnProvider() PatchWorkloadPrincipalSignOnProviderRequest`

GetSignOnProvider returns the SignOnProvider field if non-nil, zero value otherwise.

### GetSignOnProviderOk

`func (o *PatchAIAgentRequestV2) GetSignOnProviderOk() (*PatchWorkloadPrincipalSignOnProviderRequest, bool)`

GetSignOnProviderOk returns a tuple with the SignOnProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignOnProvider

`func (o *PatchAIAgentRequestV2) SetSignOnProvider(v PatchWorkloadPrincipalSignOnProviderRequest)`

SetSignOnProvider sets SignOnProvider field to given value.

### HasSignOnProvider

`func (o *PatchAIAgentRequestV2) HasSignOnProvider() bool`

HasSignOnProvider returns a boolean if a field has been set.

### SetSignOnProviderNil

`func (o *PatchAIAgentRequestV2) SetSignOnProviderNil(b bool)`

 SetSignOnProviderNil sets the value for SignOnProvider to be an explicit nil

### UnsetSignOnProvider
`func (o *PatchAIAgentRequestV2) UnsetSignOnProvider()`

UnsetSignOnProvider ensures that no value is present for SignOnProvider, not even an explicit nil
### GetOauthClient

`func (o *PatchAIAgentRequestV2) GetOauthClient() WorkloadPrincipalOAuthClientCimdRequest`

GetOauthClient returns the OauthClient field if non-nil, zero value otherwise.

### GetOauthClientOk

`func (o *PatchAIAgentRequestV2) GetOauthClientOk() (*WorkloadPrincipalOAuthClientCimdRequest, bool)`

GetOauthClientOk returns a tuple with the OauthClient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClient

`func (o *PatchAIAgentRequestV2) SetOauthClient(v WorkloadPrincipalOAuthClientCimdRequest)`

SetOauthClient sets OauthClient field to given value.

### HasOauthClient

`func (o *PatchAIAgentRequestV2) HasOauthClient() bool`

HasOauthClient returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


