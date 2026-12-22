# DelegationLinkAppMetadataV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApplicationType** | Pointer to [**OktaAuthorizationServerApplicationTypeV2**](OktaAuthorizationServerApplicationTypeV2.md) |  | [optional] 
**ClientName** | Pointer to **string** | The display name of the client application. | [optional] 
**GrantTypes** | Pointer to [**[]OktaAuthorizationServerGrantTypeV2**](OktaAuthorizationServerGrantTypeV2.md) | The OAuth 2.0 grant types supported by the client application. Omitted when no public grant types apply. | [optional] 

## Methods

### NewDelegationLinkAppMetadataV2

`func NewDelegationLinkAppMetadataV2() *DelegationLinkAppMetadataV2`

NewDelegationLinkAppMetadataV2 instantiates a new DelegationLinkAppMetadataV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDelegationLinkAppMetadataV2WithDefaults

`func NewDelegationLinkAppMetadataV2WithDefaults() *DelegationLinkAppMetadataV2`

NewDelegationLinkAppMetadataV2WithDefaults instantiates a new DelegationLinkAppMetadataV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApplicationType

`func (o *DelegationLinkAppMetadataV2) GetApplicationType() OktaAuthorizationServerApplicationTypeV2`

GetApplicationType returns the ApplicationType field if non-nil, zero value otherwise.

### GetApplicationTypeOk

`func (o *DelegationLinkAppMetadataV2) GetApplicationTypeOk() (*OktaAuthorizationServerApplicationTypeV2, bool)`

GetApplicationTypeOk returns a tuple with the ApplicationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplicationType

`func (o *DelegationLinkAppMetadataV2) SetApplicationType(v OktaAuthorizationServerApplicationTypeV2)`

SetApplicationType sets ApplicationType field to given value.

### HasApplicationType

`func (o *DelegationLinkAppMetadataV2) HasApplicationType() bool`

HasApplicationType returns a boolean if a field has been set.

### GetClientName

`func (o *DelegationLinkAppMetadataV2) GetClientName() string`

GetClientName returns the ClientName field if non-nil, zero value otherwise.

### GetClientNameOk

`func (o *DelegationLinkAppMetadataV2) GetClientNameOk() (*string, bool)`

GetClientNameOk returns a tuple with the ClientName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientName

`func (o *DelegationLinkAppMetadataV2) SetClientName(v string)`

SetClientName sets ClientName field to given value.

### HasClientName

`func (o *DelegationLinkAppMetadataV2) HasClientName() bool`

HasClientName returns a boolean if a field has been set.

### GetGrantTypes

`func (o *DelegationLinkAppMetadataV2) GetGrantTypes() []OktaAuthorizationServerGrantTypeV2`

GetGrantTypes returns the GrantTypes field if non-nil, zero value otherwise.

### GetGrantTypesOk

`func (o *DelegationLinkAppMetadataV2) GetGrantTypesOk() (*[]OktaAuthorizationServerGrantTypeV2, bool)`

GetGrantTypesOk returns a tuple with the GrantTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrantTypes

`func (o *DelegationLinkAppMetadataV2) SetGrantTypes(v []OktaAuthorizationServerGrantTypeV2)`

SetGrantTypes sets GrantTypes field to given value.

### HasGrantTypes

`func (o *DelegationLinkAppMetadataV2) HasGrantTypes() bool`

HasGrantTypes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


