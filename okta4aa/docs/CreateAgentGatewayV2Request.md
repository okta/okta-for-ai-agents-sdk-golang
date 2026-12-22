# CreateAgentGatewayV2Request

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Profile** | [**CreateAgentGatewayV2RequestProfile**](CreateAgentGatewayV2RequestProfile.md) |  | 
**ResourcePath** | **string** | A URI path suffix that uniquely identifies this agent gateway | 

## Methods

### NewCreateAgentGatewayV2Request

`func NewCreateAgentGatewayV2Request(profile CreateAgentGatewayV2RequestProfile, resourcePath string, ) *CreateAgentGatewayV2Request`

NewCreateAgentGatewayV2Request instantiates a new CreateAgentGatewayV2Request object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAgentGatewayV2RequestWithDefaults

`func NewCreateAgentGatewayV2RequestWithDefaults() *CreateAgentGatewayV2Request`

NewCreateAgentGatewayV2RequestWithDefaults instantiates a new CreateAgentGatewayV2Request object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProfile

`func (o *CreateAgentGatewayV2Request) GetProfile() CreateAgentGatewayV2RequestProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *CreateAgentGatewayV2Request) GetProfileOk() (*CreateAgentGatewayV2RequestProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *CreateAgentGatewayV2Request) SetProfile(v CreateAgentGatewayV2RequestProfile)`

SetProfile sets Profile field to given value.


### GetResourcePath

`func (o *CreateAgentGatewayV2Request) GetResourcePath() string`

GetResourcePath returns the ResourcePath field if non-nil, zero value otherwise.

### GetResourcePathOk

`func (o *CreateAgentGatewayV2Request) GetResourcePathOk() (*string, bool)`

GetResourcePathOk returns a tuple with the ResourcePath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourcePath

`func (o *CreateAgentGatewayV2Request) SetResourcePath(v string)`

SetResourcePath sets ResourcePath field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


