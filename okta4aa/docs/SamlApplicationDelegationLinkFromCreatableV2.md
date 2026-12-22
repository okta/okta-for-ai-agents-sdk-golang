# SamlApplicationDelegationLinkFromCreatableV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppInstanceOrn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the app instance | 
**TokenType** | [**DelegationLinkTokenTypeV2**](DelegationLinkTokenTypeV2.md) |  | 
**Type** | **string** | The type of token source | 

## Methods

### NewSamlApplicationDelegationLinkFromCreatableV2

`func NewSamlApplicationDelegationLinkFromCreatableV2(appInstanceOrn string, tokenType DelegationLinkTokenTypeV2, type_ string, ) *SamlApplicationDelegationLinkFromCreatableV2`

NewSamlApplicationDelegationLinkFromCreatableV2 instantiates a new SamlApplicationDelegationLinkFromCreatableV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSamlApplicationDelegationLinkFromCreatableV2WithDefaults

`func NewSamlApplicationDelegationLinkFromCreatableV2WithDefaults() *SamlApplicationDelegationLinkFromCreatableV2`

NewSamlApplicationDelegationLinkFromCreatableV2WithDefaults instantiates a new SamlApplicationDelegationLinkFromCreatableV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppInstanceOrn

`func (o *SamlApplicationDelegationLinkFromCreatableV2) GetAppInstanceOrn() string`

GetAppInstanceOrn returns the AppInstanceOrn field if non-nil, zero value otherwise.

### GetAppInstanceOrnOk

`func (o *SamlApplicationDelegationLinkFromCreatableV2) GetAppInstanceOrnOk() (*string, bool)`

GetAppInstanceOrnOk returns a tuple with the AppInstanceOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppInstanceOrn

`func (o *SamlApplicationDelegationLinkFromCreatableV2) SetAppInstanceOrn(v string)`

SetAppInstanceOrn sets AppInstanceOrn field to given value.


### GetTokenType

`func (o *SamlApplicationDelegationLinkFromCreatableV2) GetTokenType() DelegationLinkTokenTypeV2`

GetTokenType returns the TokenType field if non-nil, zero value otherwise.

### GetTokenTypeOk

`func (o *SamlApplicationDelegationLinkFromCreatableV2) GetTokenTypeOk() (*DelegationLinkTokenTypeV2, bool)`

GetTokenTypeOk returns a tuple with the TokenType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenType

`func (o *SamlApplicationDelegationLinkFromCreatableV2) SetTokenType(v DelegationLinkTokenTypeV2)`

SetTokenType sets TokenType field to given value.


### GetType

`func (o *SamlApplicationDelegationLinkFromCreatableV2) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SamlApplicationDelegationLinkFromCreatableV2) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SamlApplicationDelegationLinkFromCreatableV2) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


