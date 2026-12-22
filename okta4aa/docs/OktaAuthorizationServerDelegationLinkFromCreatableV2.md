# OktaAuthorizationServerDelegationLinkFromCreatableV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientOrn** | **string** | The [Okta Resource Name (ORN)](/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the OAuth 2.0 client whose tokens are accepted | 
**TokenType** | [**DelegationLinkTokenTypeV2**](DelegationLinkTokenTypeV2.md) |  | 
**Type** | **string** | The type of token source | 

## Methods

### NewOktaAuthorizationServerDelegationLinkFromCreatableV2

`func NewOktaAuthorizationServerDelegationLinkFromCreatableV2(clientOrn string, tokenType DelegationLinkTokenTypeV2, type_ string, ) *OktaAuthorizationServerDelegationLinkFromCreatableV2`

NewOktaAuthorizationServerDelegationLinkFromCreatableV2 instantiates a new OktaAuthorizationServerDelegationLinkFromCreatableV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaAuthorizationServerDelegationLinkFromCreatableV2WithDefaults

`func NewOktaAuthorizationServerDelegationLinkFromCreatableV2WithDefaults() *OktaAuthorizationServerDelegationLinkFromCreatableV2`

NewOktaAuthorizationServerDelegationLinkFromCreatableV2WithDefaults instantiates a new OktaAuthorizationServerDelegationLinkFromCreatableV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientOrn

`func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetClientOrn() string`

GetClientOrn returns the ClientOrn field if non-nil, zero value otherwise.

### GetClientOrnOk

`func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetClientOrnOk() (*string, bool)`

GetClientOrnOk returns a tuple with the ClientOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientOrn

`func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) SetClientOrn(v string)`

SetClientOrn sets ClientOrn field to given value.


### GetTokenType

`func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetTokenType() DelegationLinkTokenTypeV2`

GetTokenType returns the TokenType field if non-nil, zero value otherwise.

### GetTokenTypeOk

`func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetTokenTypeOk() (*DelegationLinkTokenTypeV2, bool)`

GetTokenTypeOk returns a tuple with the TokenType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenType

`func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) SetTokenType(v DelegationLinkTokenTypeV2)`

SetTokenType sets TokenType field to given value.


### GetType

`func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OktaAuthorizationServerDelegationLinkFromCreatableV2) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


