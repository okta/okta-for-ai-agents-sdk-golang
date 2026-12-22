# ResourceServerAuthorizationServerV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | **time.Time** | Timestamp when the authorization server was created | [readonly] 
**Id** | **string** | Unique identifier for the authorization server | [readonly] 
**Issuer** | **string** | OAuth 2.0 issuer identifier for the authorization server | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the authorization server was last updated | [readonly] 
**Metadata** | Pointer to [**AuthorizationServerMetadataV2**](AuthorizationServerMetadataV2.md) |  | [optional] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the authorization server | [readonly] 
**Status** | [**AuthorizationServerStatusV2**](AuthorizationServerStatusV2.md) |  | 
**SubjectMappingExpression** | Pointer to **string** | Okta Expression Language formula that computes the &#x60;sub&#x60; claim value for the ID-JAG token minted for this authorization server. It applies to every resource server linked to this authorization server. Only present when &#x60;protocolSupported&#x60; includes &#x60;IDENTITY_ASSERTION&#x60;.  Not returned for &#x60;OKTA_ORG&#x60; authorization servers. Okta sets the subject of the ID-JAG token for the Okta MCP Server, and you can&#39;t change it. | [optional] 
**Type** | [**AuthorizationServerTypeV2**](AuthorizationServerTypeV2.md) |  | 

## Methods

### NewResourceServerAuthorizationServerV2

`func NewResourceServerAuthorizationServerV2(created time.Time, id string, issuer string, lastUpdated time.Time, orn string, status AuthorizationServerStatusV2, type_ AuthorizationServerTypeV2, ) *ResourceServerAuthorizationServerV2`

NewResourceServerAuthorizationServerV2 instantiates a new ResourceServerAuthorizationServerV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceServerAuthorizationServerV2WithDefaults

`func NewResourceServerAuthorizationServerV2WithDefaults() *ResourceServerAuthorizationServerV2`

NewResourceServerAuthorizationServerV2WithDefaults instantiates a new ResourceServerAuthorizationServerV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *ResourceServerAuthorizationServerV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *ResourceServerAuthorizationServerV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *ResourceServerAuthorizationServerV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetId

`func (o *ResourceServerAuthorizationServerV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResourceServerAuthorizationServerV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResourceServerAuthorizationServerV2) SetId(v string)`

SetId sets Id field to given value.


### GetIssuer

`func (o *ResourceServerAuthorizationServerV2) GetIssuer() string`

GetIssuer returns the Issuer field if non-nil, zero value otherwise.

### GetIssuerOk

`func (o *ResourceServerAuthorizationServerV2) GetIssuerOk() (*string, bool)`

GetIssuerOk returns a tuple with the Issuer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuer

`func (o *ResourceServerAuthorizationServerV2) SetIssuer(v string)`

SetIssuer sets Issuer field to given value.


### GetLastUpdated

`func (o *ResourceServerAuthorizationServerV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *ResourceServerAuthorizationServerV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *ResourceServerAuthorizationServerV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetMetadata

`func (o *ResourceServerAuthorizationServerV2) GetMetadata() AuthorizationServerMetadataV2`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ResourceServerAuthorizationServerV2) GetMetadataOk() (*AuthorizationServerMetadataV2, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ResourceServerAuthorizationServerV2) SetMetadata(v AuthorizationServerMetadataV2)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *ResourceServerAuthorizationServerV2) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceServerAuthorizationServerV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceServerAuthorizationServerV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceServerAuthorizationServerV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetStatus

`func (o *ResourceServerAuthorizationServerV2) GetStatus() AuthorizationServerStatusV2`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ResourceServerAuthorizationServerV2) GetStatusOk() (*AuthorizationServerStatusV2, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ResourceServerAuthorizationServerV2) SetStatus(v AuthorizationServerStatusV2)`

SetStatus sets Status field to given value.


### GetSubjectMappingExpression

`func (o *ResourceServerAuthorizationServerV2) GetSubjectMappingExpression() string`

GetSubjectMappingExpression returns the SubjectMappingExpression field if non-nil, zero value otherwise.

### GetSubjectMappingExpressionOk

`func (o *ResourceServerAuthorizationServerV2) GetSubjectMappingExpressionOk() (*string, bool)`

GetSubjectMappingExpressionOk returns a tuple with the SubjectMappingExpression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectMappingExpression

`func (o *ResourceServerAuthorizationServerV2) SetSubjectMappingExpression(v string)`

SetSubjectMappingExpression sets SubjectMappingExpression field to given value.

### HasSubjectMappingExpression

`func (o *ResourceServerAuthorizationServerV2) HasSubjectMappingExpression() bool`

HasSubjectMappingExpression returns a boolean if a field has been set.

### GetType

`func (o *ResourceServerAuthorizationServerV2) GetType() AuthorizationServerTypeV2`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResourceServerAuthorizationServerV2) GetTypeOk() (*AuthorizationServerTypeV2, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResourceServerAuthorizationServerV2) SetType(v AuthorizationServerTypeV2)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


