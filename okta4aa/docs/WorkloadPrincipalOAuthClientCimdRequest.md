# WorkloadPrincipalOAuthClientCimdRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientIdMatchPattern** | Pointer to **string** | The HTTPS URL of the agent&#39;s Client ID Metadata Document (CIMD). This URL is used as the agent&#39;s OAuth &#x60;client_id&#x60; at the token endpoint and is returned in &#x60;oauthClient.clientId&#x60; on subsequent GET requests. Required when the value of &#x60;signOnProvider&#x60; is &#x60;NEW_OIDC_APP&#x60; or there&#39;s no value. Omit it when &#x60;signOnProvider&#x60; is &#x60;EXISTING_APP&#x60;. The agent adopts the existing app&#39;s CIMD identity instead. | [optional] 
**Type** | Pointer to **string** | OAuth client type. Must be &#x60;CIMD&#x60; for CIMD-based agent registration. This field is immutable after creation. Required when the value of &#x60;signOnProvider&#x60;  is &#x60;NEW_OIDC_APP&#x60; or there&#39;s no value. Omit it when &#x60;signOnProvider&#x60; is &#x60;EXISTING_APP&#x60;.  The agent adopts the existing app&#39;s CIMD identity instead. | [optional] 

## Methods

### NewWorkloadPrincipalOAuthClientCimdRequest

`func NewWorkloadPrincipalOAuthClientCimdRequest() *WorkloadPrincipalOAuthClientCimdRequest`

NewWorkloadPrincipalOAuthClientCimdRequest instantiates a new WorkloadPrincipalOAuthClientCimdRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkloadPrincipalOAuthClientCimdRequestWithDefaults

`func NewWorkloadPrincipalOAuthClientCimdRequestWithDefaults() *WorkloadPrincipalOAuthClientCimdRequest`

NewWorkloadPrincipalOAuthClientCimdRequestWithDefaults instantiates a new WorkloadPrincipalOAuthClientCimdRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientIdMatchPattern

`func (o *WorkloadPrincipalOAuthClientCimdRequest) GetClientIdMatchPattern() string`

GetClientIdMatchPattern returns the ClientIdMatchPattern field if non-nil, zero value otherwise.

### GetClientIdMatchPatternOk

`func (o *WorkloadPrincipalOAuthClientCimdRequest) GetClientIdMatchPatternOk() (*string, bool)`

GetClientIdMatchPatternOk returns a tuple with the ClientIdMatchPattern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdMatchPattern

`func (o *WorkloadPrincipalOAuthClientCimdRequest) SetClientIdMatchPattern(v string)`

SetClientIdMatchPattern sets ClientIdMatchPattern field to given value.

### HasClientIdMatchPattern

`func (o *WorkloadPrincipalOAuthClientCimdRequest) HasClientIdMatchPattern() bool`

HasClientIdMatchPattern returns a boolean if a field has been set.

### GetType

`func (o *WorkloadPrincipalOAuthClientCimdRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *WorkloadPrincipalOAuthClientCimdRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *WorkloadPrincipalOAuthClientCimdRequest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *WorkloadPrincipalOAuthClientCimdRequest) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


