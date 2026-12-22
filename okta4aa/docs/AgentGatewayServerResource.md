# AgentGatewayServerResource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | **time.Time** | Timestamp when the agent gateway was created | [readonly] 
**Id** | **string** | Unique identifier for the agent gateway | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the agent gateway was last updated | [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the agent gateway | [readonly] 
**Profile** | [**AgentGatewayProfile**](AgentGatewayProfile.md) |  | 
**Status** | **string** | Current lifecycle status of the agent gateway | 
**ResourcePath** | **string** | Admin-controlled URI path suffix uniquely identifying this agent gateway. Okta uses it to construct the resource URL at runtime. | 
**ResourceUrl** | **string** | Fully resolved URL of the agent gateway resource | [readonly] 
**Embedded** | Pointer to [**AgentGatewayServerResourceEmbedded**](AgentGatewayServerResourceEmbedded.md) |  | [optional] 

## Methods

### NewAgentGatewayServerResource

`func NewAgentGatewayServerResource(created time.Time, id string, lastUpdated time.Time, orn string, profile AgentGatewayProfile, status string, resourcePath string, resourceUrl string, ) *AgentGatewayServerResource`

NewAgentGatewayServerResource instantiates a new AgentGatewayServerResource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentGatewayServerResourceWithDefaults

`func NewAgentGatewayServerResourceWithDefaults() *AgentGatewayServerResource`

NewAgentGatewayServerResourceWithDefaults instantiates a new AgentGatewayServerResource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *AgentGatewayServerResource) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AgentGatewayServerResource) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AgentGatewayServerResource) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetId

`func (o *AgentGatewayServerResource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AgentGatewayServerResource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AgentGatewayServerResource) SetId(v string)`

SetId sets Id field to given value.


### GetLastUpdated

`func (o *AgentGatewayServerResource) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *AgentGatewayServerResource) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *AgentGatewayServerResource) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetOrn

`func (o *AgentGatewayServerResource) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *AgentGatewayServerResource) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *AgentGatewayServerResource) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetProfile

`func (o *AgentGatewayServerResource) GetProfile() AgentGatewayProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *AgentGatewayServerResource) GetProfileOk() (*AgentGatewayProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *AgentGatewayServerResource) SetProfile(v AgentGatewayProfile)`

SetProfile sets Profile field to given value.


### GetStatus

`func (o *AgentGatewayServerResource) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AgentGatewayServerResource) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AgentGatewayServerResource) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetResourcePath

`func (o *AgentGatewayServerResource) GetResourcePath() string`

GetResourcePath returns the ResourcePath field if non-nil, zero value otherwise.

### GetResourcePathOk

`func (o *AgentGatewayServerResource) GetResourcePathOk() (*string, bool)`

GetResourcePathOk returns a tuple with the ResourcePath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourcePath

`func (o *AgentGatewayServerResource) SetResourcePath(v string)`

SetResourcePath sets ResourcePath field to given value.


### GetResourceUrl

`func (o *AgentGatewayServerResource) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *AgentGatewayServerResource) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *AgentGatewayServerResource) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.


### GetEmbedded

`func (o *AgentGatewayServerResource) GetEmbedded() AgentGatewayServerResourceEmbedded`

GetEmbedded returns the Embedded field if non-nil, zero value otherwise.

### GetEmbeddedOk

`func (o *AgentGatewayServerResource) GetEmbeddedOk() (*AgentGatewayServerResourceEmbedded, bool)`

GetEmbeddedOk returns a tuple with the Embedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedded

`func (o *AgentGatewayServerResource) SetEmbedded(v AgentGatewayServerResourceEmbedded)`

SetEmbedded sets Embedded field to given value.

### HasEmbedded

`func (o *AgentGatewayServerResource) HasEmbedded() bool`

HasEmbedded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


