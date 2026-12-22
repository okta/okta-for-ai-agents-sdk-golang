# DelegationLinkFromV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientOrn** | **string** | The [Okta Resource Name (ORN)](/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the OAuth 2.0 client whose tokens are accepted | 
**TokenType** | [**DelegationLinkTokenTypeV2**](DelegationLinkTokenTypeV2.md) |  | 
**Type** | **string** | The type of token source | 
**AppInstanceOrn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the app instance | 

## Methods

### NewDelegationLinkFromV2

`func NewDelegationLinkFromV2(clientOrn string, tokenType DelegationLinkTokenTypeV2, type_ string, appInstanceOrn string, ) *DelegationLinkFromV2`

NewDelegationLinkFromV2 instantiates a new DelegationLinkFromV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDelegationLinkFromV2WithDefaults

`func NewDelegationLinkFromV2WithDefaults() *DelegationLinkFromV2`

NewDelegationLinkFromV2WithDefaults instantiates a new DelegationLinkFromV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientOrn

`func (o *DelegationLinkFromV2) GetClientOrn() string`

GetClientOrn returns the ClientOrn field if non-nil, zero value otherwise.

### GetClientOrnOk

`func (o *DelegationLinkFromV2) GetClientOrnOk() (*string, bool)`

GetClientOrnOk returns a tuple with the ClientOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientOrn

`func (o *DelegationLinkFromV2) SetClientOrn(v string)`

SetClientOrn sets ClientOrn field to given value.


### GetTokenType

`func (o *DelegationLinkFromV2) GetTokenType() DelegationLinkTokenTypeV2`

GetTokenType returns the TokenType field if non-nil, zero value otherwise.

### GetTokenTypeOk

`func (o *DelegationLinkFromV2) GetTokenTypeOk() (*DelegationLinkTokenTypeV2, bool)`

GetTokenTypeOk returns a tuple with the TokenType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenType

`func (o *DelegationLinkFromV2) SetTokenType(v DelegationLinkTokenTypeV2)`

SetTokenType sets TokenType field to given value.


### GetType

`func (o *DelegationLinkFromV2) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DelegationLinkFromV2) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DelegationLinkFromV2) SetType(v string)`

SetType sets Type field to given value.


### GetAppInstanceOrn

`func (o *DelegationLinkFromV2) GetAppInstanceOrn() string`

GetAppInstanceOrn returns the AppInstanceOrn field if non-nil, zero value otherwise.

### GetAppInstanceOrnOk

`func (o *DelegationLinkFromV2) GetAppInstanceOrnOk() (*string, bool)`

GetAppInstanceOrnOk returns a tuple with the AppInstanceOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppInstanceOrn

`func (o *DelegationLinkFromV2) SetAppInstanceOrn(v string)`

SetAppInstanceOrn sets AppInstanceOrn field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


