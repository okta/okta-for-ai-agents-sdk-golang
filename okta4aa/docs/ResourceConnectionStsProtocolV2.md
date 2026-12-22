# ResourceConnectionStsProtocolV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credential** | Pointer to [**ResourceConnectionCredentialV2**](ResourceConnectionCredentialV2.md) |  | [optional] 
**ProtocolType** | [**ResourceConnectionStsProtocolTypeV2**](ResourceConnectionStsProtocolTypeV2.md) |  | 

## Methods

### NewResourceConnectionStsProtocolV2

`func NewResourceConnectionStsProtocolV2(protocolType ResourceConnectionStsProtocolTypeV2, ) *ResourceConnectionStsProtocolV2`

NewResourceConnectionStsProtocolV2 instantiates a new ResourceConnectionStsProtocolV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionStsProtocolV2WithDefaults

`func NewResourceConnectionStsProtocolV2WithDefaults() *ResourceConnectionStsProtocolV2`

NewResourceConnectionStsProtocolV2WithDefaults instantiates a new ResourceConnectionStsProtocolV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredential

`func (o *ResourceConnectionStsProtocolV2) GetCredential() ResourceConnectionCredentialV2`

GetCredential returns the Credential field if non-nil, zero value otherwise.

### GetCredentialOk

`func (o *ResourceConnectionStsProtocolV2) GetCredentialOk() (*ResourceConnectionCredentialV2, bool)`

GetCredentialOk returns a tuple with the Credential field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredential

`func (o *ResourceConnectionStsProtocolV2) SetCredential(v ResourceConnectionCredentialV2)`

SetCredential sets Credential field to given value.

### HasCredential

`func (o *ResourceConnectionStsProtocolV2) HasCredential() bool`

HasCredential returns a boolean if a field has been set.

### GetProtocolType

`func (o *ResourceConnectionStsProtocolV2) GetProtocolType() ResourceConnectionStsProtocolTypeV2`

GetProtocolType returns the ProtocolType field if non-nil, zero value otherwise.

### GetProtocolTypeOk

`func (o *ResourceConnectionStsProtocolV2) GetProtocolTypeOk() (*ResourceConnectionStsProtocolTypeV2, bool)`

GetProtocolTypeOk returns a tuple with the ProtocolType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolType

`func (o *ResourceConnectionStsProtocolV2) SetProtocolType(v ResourceConnectionStsProtocolTypeV2)`

SetProtocolType sets ProtocolType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


