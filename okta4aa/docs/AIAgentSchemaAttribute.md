# AIAgentSchemaAttribute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description of the property | [optional] 
**Enum** | Pointer to **[]interface{}** | Enumerated values of the property | [optional] 
**Master** | Pointer to [**NullableAIAgentSchemaAttributeMaster**](AIAgentSchemaAttributeMaster.md) |  | [optional] 
**MaxLength** | Pointer to **NullableInt32** | Maximum character length of a string property | [optional] 
**MinLength** | Pointer to **NullableInt32** | Minimum character length of a string property | [optional] 
**Mutability** | Pointer to **string** | Defines the mutability of the property | [optional] 
**OneOf** | Pointer to [**[]AIAgentSchemaAttributeOneOfInner**](AIAgentSchemaAttributeOneOfInner.md) | Non-empty array of valid JSON schemas.  The &#x60;oneOf&#x60; key is only supported in conjunction with &#x60;enum&#x60; and provides a mechanism to return a display name for the &#x60;enum&#x60; value. Each schema has the following format:  {   \&quot;const\&quot;: \&quot;enumValue\&quot;,   \&quot;title\&quot;: \&quot;display name\&quot; }  When &#x60;enum&#x60; is used in conjunction with &#x60;oneOf&#x60;, you must keep the set of enumerated values and their order. | [optional] 
**Permissions** | Pointer to [**[]AIAgentSchemaAttributePermission**](AIAgentSchemaAttributePermission.md) | Access control permissions for the property | [optional] 
**Required** | Pointer to **NullableBool** | Determines whether the property is required | [optional] 
**Scope** | Pointer to **NullableString** | Determines the property access scope | [optional] 
**Title** | Pointer to **string** | Display name for the property | [optional] 
**Type** | Pointer to **string** | Type of property | [optional] 

## Methods

### NewAIAgentSchemaAttribute

`func NewAIAgentSchemaAttribute() *AIAgentSchemaAttribute`

NewAIAgentSchemaAttribute instantiates a new AIAgentSchemaAttribute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentSchemaAttributeWithDefaults

`func NewAIAgentSchemaAttributeWithDefaults() *AIAgentSchemaAttribute`

NewAIAgentSchemaAttributeWithDefaults instantiates a new AIAgentSchemaAttribute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *AIAgentSchemaAttribute) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AIAgentSchemaAttribute) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AIAgentSchemaAttribute) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AIAgentSchemaAttribute) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnum

`func (o *AIAgentSchemaAttribute) GetEnum() []interface{}`

GetEnum returns the Enum field if non-nil, zero value otherwise.

### GetEnumOk

`func (o *AIAgentSchemaAttribute) GetEnumOk() (*[]interface{}, bool)`

GetEnumOk returns a tuple with the Enum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnum

`func (o *AIAgentSchemaAttribute) SetEnum(v []interface{})`

SetEnum sets Enum field to given value.

### HasEnum

`func (o *AIAgentSchemaAttribute) HasEnum() bool`

HasEnum returns a boolean if a field has been set.

### SetEnumNil

`func (o *AIAgentSchemaAttribute) SetEnumNil(b bool)`

 SetEnumNil sets the value for Enum to be an explicit nil

### UnsetEnum
`func (o *AIAgentSchemaAttribute) UnsetEnum()`

UnsetEnum ensures that no value is present for Enum, not even an explicit nil
### GetMaster

`func (o *AIAgentSchemaAttribute) GetMaster() AIAgentSchemaAttributeMaster`

GetMaster returns the Master field if non-nil, zero value otherwise.

### GetMasterOk

`func (o *AIAgentSchemaAttribute) GetMasterOk() (*AIAgentSchemaAttributeMaster, bool)`

GetMasterOk returns a tuple with the Master field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaster

`func (o *AIAgentSchemaAttribute) SetMaster(v AIAgentSchemaAttributeMaster)`

SetMaster sets Master field to given value.

### HasMaster

`func (o *AIAgentSchemaAttribute) HasMaster() bool`

HasMaster returns a boolean if a field has been set.

### SetMasterNil

`func (o *AIAgentSchemaAttribute) SetMasterNil(b bool)`

 SetMasterNil sets the value for Master to be an explicit nil

### UnsetMaster
`func (o *AIAgentSchemaAttribute) UnsetMaster()`

UnsetMaster ensures that no value is present for Master, not even an explicit nil
### GetMaxLength

`func (o *AIAgentSchemaAttribute) GetMaxLength() int32`

GetMaxLength returns the MaxLength field if non-nil, zero value otherwise.

### GetMaxLengthOk

`func (o *AIAgentSchemaAttribute) GetMaxLengthOk() (*int32, bool)`

GetMaxLengthOk returns a tuple with the MaxLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxLength

`func (o *AIAgentSchemaAttribute) SetMaxLength(v int32)`

SetMaxLength sets MaxLength field to given value.

### HasMaxLength

`func (o *AIAgentSchemaAttribute) HasMaxLength() bool`

HasMaxLength returns a boolean if a field has been set.

### SetMaxLengthNil

`func (o *AIAgentSchemaAttribute) SetMaxLengthNil(b bool)`

 SetMaxLengthNil sets the value for MaxLength to be an explicit nil

### UnsetMaxLength
`func (o *AIAgentSchemaAttribute) UnsetMaxLength()`

UnsetMaxLength ensures that no value is present for MaxLength, not even an explicit nil
### GetMinLength

`func (o *AIAgentSchemaAttribute) GetMinLength() int32`

GetMinLength returns the MinLength field if non-nil, zero value otherwise.

### GetMinLengthOk

`func (o *AIAgentSchemaAttribute) GetMinLengthOk() (*int32, bool)`

GetMinLengthOk returns a tuple with the MinLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinLength

`func (o *AIAgentSchemaAttribute) SetMinLength(v int32)`

SetMinLength sets MinLength field to given value.

### HasMinLength

`func (o *AIAgentSchemaAttribute) HasMinLength() bool`

HasMinLength returns a boolean if a field has been set.

### SetMinLengthNil

`func (o *AIAgentSchemaAttribute) SetMinLengthNil(b bool)`

 SetMinLengthNil sets the value for MinLength to be an explicit nil

### UnsetMinLength
`func (o *AIAgentSchemaAttribute) UnsetMinLength()`

UnsetMinLength ensures that no value is present for MinLength, not even an explicit nil
### GetMutability

`func (o *AIAgentSchemaAttribute) GetMutability() string`

GetMutability returns the Mutability field if non-nil, zero value otherwise.

### GetMutabilityOk

`func (o *AIAgentSchemaAttribute) GetMutabilityOk() (*string, bool)`

GetMutabilityOk returns a tuple with the Mutability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMutability

`func (o *AIAgentSchemaAttribute) SetMutability(v string)`

SetMutability sets Mutability field to given value.

### HasMutability

`func (o *AIAgentSchemaAttribute) HasMutability() bool`

HasMutability returns a boolean if a field has been set.

### GetOneOf

`func (o *AIAgentSchemaAttribute) GetOneOf() []AIAgentSchemaAttributeOneOfInner`

GetOneOf returns the OneOf field if non-nil, zero value otherwise.

### GetOneOfOk

`func (o *AIAgentSchemaAttribute) GetOneOfOk() (*[]AIAgentSchemaAttributeOneOfInner, bool)`

GetOneOfOk returns a tuple with the OneOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOneOf

`func (o *AIAgentSchemaAttribute) SetOneOf(v []AIAgentSchemaAttributeOneOfInner)`

SetOneOf sets OneOf field to given value.

### HasOneOf

`func (o *AIAgentSchemaAttribute) HasOneOf() bool`

HasOneOf returns a boolean if a field has been set.

### SetOneOfNil

`func (o *AIAgentSchemaAttribute) SetOneOfNil(b bool)`

 SetOneOfNil sets the value for OneOf to be an explicit nil

### UnsetOneOf
`func (o *AIAgentSchemaAttribute) UnsetOneOf()`

UnsetOneOf ensures that no value is present for OneOf, not even an explicit nil
### GetPermissions

`func (o *AIAgentSchemaAttribute) GetPermissions() []AIAgentSchemaAttributePermission`

GetPermissions returns the Permissions field if non-nil, zero value otherwise.

### GetPermissionsOk

`func (o *AIAgentSchemaAttribute) GetPermissionsOk() (*[]AIAgentSchemaAttributePermission, bool)`

GetPermissionsOk returns a tuple with the Permissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermissions

`func (o *AIAgentSchemaAttribute) SetPermissions(v []AIAgentSchemaAttributePermission)`

SetPermissions sets Permissions field to given value.

### HasPermissions

`func (o *AIAgentSchemaAttribute) HasPermissions() bool`

HasPermissions returns a boolean if a field has been set.

### SetPermissionsNil

`func (o *AIAgentSchemaAttribute) SetPermissionsNil(b bool)`

 SetPermissionsNil sets the value for Permissions to be an explicit nil

### UnsetPermissions
`func (o *AIAgentSchemaAttribute) UnsetPermissions()`

UnsetPermissions ensures that no value is present for Permissions, not even an explicit nil
### GetRequired

`func (o *AIAgentSchemaAttribute) GetRequired() bool`

GetRequired returns the Required field if non-nil, zero value otherwise.

### GetRequiredOk

`func (o *AIAgentSchemaAttribute) GetRequiredOk() (*bool, bool)`

GetRequiredOk returns a tuple with the Required field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequired

`func (o *AIAgentSchemaAttribute) SetRequired(v bool)`

SetRequired sets Required field to given value.

### HasRequired

`func (o *AIAgentSchemaAttribute) HasRequired() bool`

HasRequired returns a boolean if a field has been set.

### SetRequiredNil

`func (o *AIAgentSchemaAttribute) SetRequiredNil(b bool)`

 SetRequiredNil sets the value for Required to be an explicit nil

### UnsetRequired
`func (o *AIAgentSchemaAttribute) UnsetRequired()`

UnsetRequired ensures that no value is present for Required, not even an explicit nil
### GetScope

`func (o *AIAgentSchemaAttribute) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *AIAgentSchemaAttribute) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *AIAgentSchemaAttribute) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *AIAgentSchemaAttribute) HasScope() bool`

HasScope returns a boolean if a field has been set.

### SetScopeNil

`func (o *AIAgentSchemaAttribute) SetScopeNil(b bool)`

 SetScopeNil sets the value for Scope to be an explicit nil

### UnsetScope
`func (o *AIAgentSchemaAttribute) UnsetScope()`

UnsetScope ensures that no value is present for Scope, not even an explicit nil
### GetTitle

`func (o *AIAgentSchemaAttribute) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *AIAgentSchemaAttribute) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *AIAgentSchemaAttribute) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *AIAgentSchemaAttribute) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *AIAgentSchemaAttribute) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AIAgentSchemaAttribute) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AIAgentSchemaAttribute) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AIAgentSchemaAttribute) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


