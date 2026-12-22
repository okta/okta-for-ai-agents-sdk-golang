# AgentGatewayBase

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | **time.Time** | Timestamp when the agent gateway was created | [readonly] 
**Id** | **string** | Unique identifier for the agent gateway | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the agent gateway was last updated | [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the agent gateway | [readonly] 
**Profile** | [**AgentGatewayProfile**](AgentGatewayProfile.md) |  | 
**Status** | **string** | Current lifecycle status of the agent gateway | 

## Methods

### NewAgentGatewayBase

`func NewAgentGatewayBase(created time.Time, id string, lastUpdated time.Time, orn string, profile AgentGatewayProfile, status string, ) *AgentGatewayBase`

NewAgentGatewayBase instantiates a new AgentGatewayBase object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentGatewayBaseWithDefaults

`func NewAgentGatewayBaseWithDefaults() *AgentGatewayBase`

NewAgentGatewayBaseWithDefaults instantiates a new AgentGatewayBase object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *AgentGatewayBase) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AgentGatewayBase) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AgentGatewayBase) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetId

`func (o *AgentGatewayBase) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AgentGatewayBase) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AgentGatewayBase) SetId(v string)`

SetId sets Id field to given value.


### GetLastUpdated

`func (o *AgentGatewayBase) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *AgentGatewayBase) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *AgentGatewayBase) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetOrn

`func (o *AgentGatewayBase) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *AgentGatewayBase) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *AgentGatewayBase) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetProfile

`func (o *AgentGatewayBase) GetProfile() AgentGatewayProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *AgentGatewayBase) GetProfileOk() (*AgentGatewayProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *AgentGatewayBase) SetProfile(v AgentGatewayProfile)`

SetProfile sets Profile field to given value.


### GetStatus

`func (o *AgentGatewayBase) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AgentGatewayBase) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AgentGatewayBase) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


