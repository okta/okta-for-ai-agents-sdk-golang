# AgentJsonSigningKeyResponseV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**E** | Pointer to **string** | The public exponent of the RSA key, represented as a Base64URL-encoded string.  This value is used in combination with the modulus (&#x60;n&#x60;) to verify signatures and encrypt data. | [optional] 
**Kty** | **string** | Cryptographic algorithm family for the certificate&#39;s key pair | 
**N** | Pointer to **string** | The modulus of the RSA public key, represented as a Base64URL-encoded string.  This is the primary component of the RSA key and, with the exponent (&#x60;e&#x60;), is used for cryptographic signature verification and encryption. | [optional] 
**Kid** | Pointer to **string** | The unique identifier of the JSON Web Key in the AI agent&#39;s JSON Web Key Set (JWKS) | [optional] 
**Status** | Pointer to **string** | Status of the AI agent JSON Web Key | [optional] [default to "ACTIVE"]
**Alg** | Pointer to **string** | Algorithm that&#39;s used in the JSON Web Key | [optional] 
**Use** | Pointer to **string** | Acceptable use of the JSON Web Key.  You can only use signing keys for AI agents, so the value of &#x60;use&#x60; is always &#x60;sig&#x60;. | [optional] 
**Created** | Pointer to **string** | Timestamp of when the AI agent JSON Web Key was created | [optional] [readonly] 
**Id** | Pointer to **string** | The unique identifier of the AI agent JSON Web Key | [optional] [readonly] 
**LastUpdated** | Pointer to **string** | Timestamp of when the AI agent JSON Web Key was last updated | [optional] [readonly] 
**Links** | Pointer to [**AgentCredentialLinksV2**](AgentCredentialLinksV2.md) |  | [optional] 
**Crv** | Pointer to **string** | The cryptographic curve that&#39;s used for the key pair | [optional] 
**X** | Pointer to **string** | The public x coordinate for the elliptic curve point | [optional] 
**Y** | Pointer to **string** | The public y coordinate for the elliptic curve point | [optional] 

## Methods

### NewAgentJsonSigningKeyResponseV2

`func NewAgentJsonSigningKeyResponseV2(kty string, ) *AgentJsonSigningKeyResponseV2`

NewAgentJsonSigningKeyResponseV2 instantiates a new AgentJsonSigningKeyResponseV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentJsonSigningKeyResponseV2WithDefaults

`func NewAgentJsonSigningKeyResponseV2WithDefaults() *AgentJsonSigningKeyResponseV2`

NewAgentJsonSigningKeyResponseV2WithDefaults instantiates a new AgentJsonSigningKeyResponseV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetE

`func (o *AgentJsonSigningKeyResponseV2) GetE() string`

GetE returns the E field if non-nil, zero value otherwise.

### GetEOk

`func (o *AgentJsonSigningKeyResponseV2) GetEOk() (*string, bool)`

GetEOk returns a tuple with the E field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetE

`func (o *AgentJsonSigningKeyResponseV2) SetE(v string)`

SetE sets E field to given value.

### HasE

`func (o *AgentJsonSigningKeyResponseV2) HasE() bool`

HasE returns a boolean if a field has been set.

### GetKty

`func (o *AgentJsonSigningKeyResponseV2) GetKty() string`

GetKty returns the Kty field if non-nil, zero value otherwise.

### GetKtyOk

`func (o *AgentJsonSigningKeyResponseV2) GetKtyOk() (*string, bool)`

GetKtyOk returns a tuple with the Kty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKty

`func (o *AgentJsonSigningKeyResponseV2) SetKty(v string)`

SetKty sets Kty field to given value.


### GetN

`func (o *AgentJsonSigningKeyResponseV2) GetN() string`

GetN returns the N field if non-nil, zero value otherwise.

### GetNOk

`func (o *AgentJsonSigningKeyResponseV2) GetNOk() (*string, bool)`

GetNOk returns a tuple with the N field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetN

`func (o *AgentJsonSigningKeyResponseV2) SetN(v string)`

SetN sets N field to given value.

### HasN

`func (o *AgentJsonSigningKeyResponseV2) HasN() bool`

HasN returns a boolean if a field has been set.

### GetKid

`func (o *AgentJsonSigningKeyResponseV2) GetKid() string`

GetKid returns the Kid field if non-nil, zero value otherwise.

### GetKidOk

`func (o *AgentJsonSigningKeyResponseV2) GetKidOk() (*string, bool)`

GetKidOk returns a tuple with the Kid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKid

`func (o *AgentJsonSigningKeyResponseV2) SetKid(v string)`

SetKid sets Kid field to given value.

### HasKid

`func (o *AgentJsonSigningKeyResponseV2) HasKid() bool`

HasKid returns a boolean if a field has been set.

### GetStatus

`func (o *AgentJsonSigningKeyResponseV2) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AgentJsonSigningKeyResponseV2) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AgentJsonSigningKeyResponseV2) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AgentJsonSigningKeyResponseV2) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetAlg

`func (o *AgentJsonSigningKeyResponseV2) GetAlg() string`

GetAlg returns the Alg field if non-nil, zero value otherwise.

### GetAlgOk

`func (o *AgentJsonSigningKeyResponseV2) GetAlgOk() (*string, bool)`

GetAlgOk returns a tuple with the Alg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlg

`func (o *AgentJsonSigningKeyResponseV2) SetAlg(v string)`

SetAlg sets Alg field to given value.

### HasAlg

`func (o *AgentJsonSigningKeyResponseV2) HasAlg() bool`

HasAlg returns a boolean if a field has been set.

### GetUse

`func (o *AgentJsonSigningKeyResponseV2) GetUse() string`

GetUse returns the Use field if non-nil, zero value otherwise.

### GetUseOk

`func (o *AgentJsonSigningKeyResponseV2) GetUseOk() (*string, bool)`

GetUseOk returns a tuple with the Use field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUse

`func (o *AgentJsonSigningKeyResponseV2) SetUse(v string)`

SetUse sets Use field to given value.

### HasUse

`func (o *AgentJsonSigningKeyResponseV2) HasUse() bool`

HasUse returns a boolean if a field has been set.

### GetCreated

`func (o *AgentJsonSigningKeyResponseV2) GetCreated() string`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AgentJsonSigningKeyResponseV2) GetCreatedOk() (*string, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AgentJsonSigningKeyResponseV2) SetCreated(v string)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *AgentJsonSigningKeyResponseV2) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetId

`func (o *AgentJsonSigningKeyResponseV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AgentJsonSigningKeyResponseV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AgentJsonSigningKeyResponseV2) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AgentJsonSigningKeyResponseV2) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLastUpdated

`func (o *AgentJsonSigningKeyResponseV2) GetLastUpdated() string`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *AgentJsonSigningKeyResponseV2) GetLastUpdatedOk() (*string, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *AgentJsonSigningKeyResponseV2) SetLastUpdated(v string)`

SetLastUpdated sets LastUpdated field to given value.

### HasLastUpdated

`func (o *AgentJsonSigningKeyResponseV2) HasLastUpdated() bool`

HasLastUpdated returns a boolean if a field has been set.

### GetLinks

`func (o *AgentJsonSigningKeyResponseV2) GetLinks() AgentCredentialLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AgentJsonSigningKeyResponseV2) GetLinksOk() (*AgentCredentialLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AgentJsonSigningKeyResponseV2) SetLinks(v AgentCredentialLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AgentJsonSigningKeyResponseV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetCrv

`func (o *AgentJsonSigningKeyResponseV2) GetCrv() string`

GetCrv returns the Crv field if non-nil, zero value otherwise.

### GetCrvOk

`func (o *AgentJsonSigningKeyResponseV2) GetCrvOk() (*string, bool)`

GetCrvOk returns a tuple with the Crv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrv

`func (o *AgentJsonSigningKeyResponseV2) SetCrv(v string)`

SetCrv sets Crv field to given value.

### HasCrv

`func (o *AgentJsonSigningKeyResponseV2) HasCrv() bool`

HasCrv returns a boolean if a field has been set.

### GetX

`func (o *AgentJsonSigningKeyResponseV2) GetX() string`

GetX returns the X field if non-nil, zero value otherwise.

### GetXOk

`func (o *AgentJsonSigningKeyResponseV2) GetXOk() (*string, bool)`

GetXOk returns a tuple with the X field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetX

`func (o *AgentJsonSigningKeyResponseV2) SetX(v string)`

SetX sets X field to given value.

### HasX

`func (o *AgentJsonSigningKeyResponseV2) HasX() bool`

HasX returns a boolean if a field has been set.

### GetY

`func (o *AgentJsonSigningKeyResponseV2) GetY() string`

GetY returns the Y field if non-nil, zero value otherwise.

### GetYOk

`func (o *AgentJsonSigningKeyResponseV2) GetYOk() (*string, bool)`

GetYOk returns a tuple with the Y field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetY

`func (o *AgentJsonSigningKeyResponseV2) SetY(v string)`

SetY sets Y field to given value.

### HasY

`func (o *AgentJsonSigningKeyResponseV2) HasY() bool`

HasY returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


