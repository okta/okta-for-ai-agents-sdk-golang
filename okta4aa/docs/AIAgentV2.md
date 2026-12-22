# AIAgentV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | Pointer to **time.Time** | Timestamp when the AI agent was created | [optional] [readonly] 
**Id** | Pointer to **string** | Unique ID for the AI agent in Okta | [optional] [readonly] 
**LastUpdated** | Pointer to **time.Time** | Timestamp when the AI agent was updated | [optional] [readonly] 
**Profile** | Pointer to [**AIAgentProfile**](AIAgentProfile.md) |  | [optional] 
**Source** | Pointer to **string** | How the AI agent was added to Okta. The following are the current values: * &#x60;MANUAL&#x60;: The AI agent was created manually * &#x60;IMPORTED&#x60;: The AI agent was imported from an AI agent provider * &#x60;DISCOVERED&#x60;: The AI agent was discovered automatically  | [optional] [readonly] 
**Status** | Pointer to **string** | When an AI agent is created, it&#39;s in the &#x60;STAGED&#x60; status. After credentials and owners are associated with the agent, you can set it to the &#x60;ACTIVE&#x60; status. | [optional] 
**Links** | Pointer to [**AIAgentLinksV2**](AIAgentLinksV2.md) |  | [optional] 
**OauthClient** | Pointer to [**WorkloadPrincipalOAuthClient**](WorkloadPrincipalOAuthClient.md) |  | [optional] 
**SignOnProvider** | Pointer to [**WorkloadPrincipalSignOnProvider**](WorkloadPrincipalSignOnProvider.md) |  | [optional] 
**Embedded** | Pointer to [**AIAgentEmbedded**](AIAgentEmbedded.md) |  | [optional] 

## Methods

### NewAIAgentV2

`func NewAIAgentV2() *AIAgentV2`

NewAIAgentV2 instantiates a new AIAgentV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentV2WithDefaults

`func NewAIAgentV2WithDefaults() *AIAgentV2`

NewAIAgentV2WithDefaults instantiates a new AIAgentV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *AIAgentV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AIAgentV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AIAgentV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *AIAgentV2) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetId

`func (o *AIAgentV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AIAgentV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AIAgentV2) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AIAgentV2) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLastUpdated

`func (o *AIAgentV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *AIAgentV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *AIAgentV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.

### HasLastUpdated

`func (o *AIAgentV2) HasLastUpdated() bool`

HasLastUpdated returns a boolean if a field has been set.

### GetProfile

`func (o *AIAgentV2) GetProfile() AIAgentProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *AIAgentV2) GetProfileOk() (*AIAgentProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *AIAgentV2) SetProfile(v AIAgentProfile)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *AIAgentV2) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetSource

`func (o *AIAgentV2) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *AIAgentV2) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *AIAgentV2) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *AIAgentV2) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetStatus

`func (o *AIAgentV2) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AIAgentV2) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AIAgentV2) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AIAgentV2) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetLinks

`func (o *AIAgentV2) GetLinks() AIAgentLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AIAgentV2) GetLinksOk() (*AIAgentLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AIAgentV2) SetLinks(v AIAgentLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AIAgentV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetOauthClient

`func (o *AIAgentV2) GetOauthClient() WorkloadPrincipalOAuthClient`

GetOauthClient returns the OauthClient field if non-nil, zero value otherwise.

### GetOauthClientOk

`func (o *AIAgentV2) GetOauthClientOk() (*WorkloadPrincipalOAuthClient, bool)`

GetOauthClientOk returns a tuple with the OauthClient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClient

`func (o *AIAgentV2) SetOauthClient(v WorkloadPrincipalOAuthClient)`

SetOauthClient sets OauthClient field to given value.

### HasOauthClient

`func (o *AIAgentV2) HasOauthClient() bool`

HasOauthClient returns a boolean if a field has been set.

### GetSignOnProvider

`func (o *AIAgentV2) GetSignOnProvider() WorkloadPrincipalSignOnProvider`

GetSignOnProvider returns the SignOnProvider field if non-nil, zero value otherwise.

### GetSignOnProviderOk

`func (o *AIAgentV2) GetSignOnProviderOk() (*WorkloadPrincipalSignOnProvider, bool)`

GetSignOnProviderOk returns a tuple with the SignOnProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignOnProvider

`func (o *AIAgentV2) SetSignOnProvider(v WorkloadPrincipalSignOnProvider)`

SetSignOnProvider sets SignOnProvider field to given value.

### HasSignOnProvider

`func (o *AIAgentV2) HasSignOnProvider() bool`

HasSignOnProvider returns a boolean if a field has been set.

### GetEmbedded

`func (o *AIAgentV2) GetEmbedded() AIAgentEmbedded`

GetEmbedded returns the Embedded field if non-nil, zero value otherwise.

### GetEmbeddedOk

`func (o *AIAgentV2) GetEmbeddedOk() (*AIAgentEmbedded, bool)`

GetEmbeddedOk returns a tuple with the Embedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedded

`func (o *AIAgentV2) SetEmbedded(v AIAgentEmbedded)`

SetEmbedded sets Embedded field to given value.

### HasEmbedded

`func (o *AIAgentV2) HasEmbedded() bool`

HasEmbedded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


