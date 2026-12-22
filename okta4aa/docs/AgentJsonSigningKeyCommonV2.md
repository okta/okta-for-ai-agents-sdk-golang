# AgentJsonSigningKeyCommonV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Alg** | Pointer to **string** | Algorithm that&#39;s used in the JSON Web Key | [optional] 
**Use** | Pointer to **string** | Acceptable use of the JSON Web Key.  You can only use signing keys for AI agents, so the value of &#x60;use&#x60; is always &#x60;sig&#x60;. | [optional] 

## Methods

### NewAgentJsonSigningKeyCommonV2

`func NewAgentJsonSigningKeyCommonV2() *AgentJsonSigningKeyCommonV2`

NewAgentJsonSigningKeyCommonV2 instantiates a new AgentJsonSigningKeyCommonV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentJsonSigningKeyCommonV2WithDefaults

`func NewAgentJsonSigningKeyCommonV2WithDefaults() *AgentJsonSigningKeyCommonV2`

NewAgentJsonSigningKeyCommonV2WithDefaults instantiates a new AgentJsonSigningKeyCommonV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlg

`func (o *AgentJsonSigningKeyCommonV2) GetAlg() string`

GetAlg returns the Alg field if non-nil, zero value otherwise.

### GetAlgOk

`func (o *AgentJsonSigningKeyCommonV2) GetAlgOk() (*string, bool)`

GetAlgOk returns a tuple with the Alg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlg

`func (o *AgentJsonSigningKeyCommonV2) SetAlg(v string)`

SetAlg sets Alg field to given value.

### HasAlg

`func (o *AgentJsonSigningKeyCommonV2) HasAlg() bool`

HasAlg returns a boolean if a field has been set.

### GetUse

`func (o *AgentJsonSigningKeyCommonV2) GetUse() string`

GetUse returns the Use field if non-nil, zero value otherwise.

### GetUseOk

`func (o *AgentJsonSigningKeyCommonV2) GetUseOk() (*string, bool)`

GetUseOk returns a tuple with the Use field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUse

`func (o *AgentJsonSigningKeyCommonV2) SetUse(v string)`

SetUse sets Use field to given value.

### HasUse

`func (o *AgentJsonSigningKeyCommonV2) HasUse() bool`

HasUse returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


