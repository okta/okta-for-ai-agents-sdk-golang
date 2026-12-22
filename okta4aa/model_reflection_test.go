package okta4aa

import "testing"

// Generated table of every model type in the package, driven by the reflection harness in
// model_reflection_helpers_test.go. Go has no runtime type registry, so the types are listed
// here; regenerate this file when models are added or removed.

func TestModels_GettersSettersAndJSON(t *testing.T) {
	runModelTests(t, []modelCase{
		{name: "A2AServerV2", newZero: func() interface{} { return NewA2AServerV2WithDefaults() }, newNullable: func() interface{} { return NewNullableA2AServerV2(&A2AServerV2{}) }},
		{name: "AIAgentEmbedded", newZero: func() interface{} { return NewAIAgentEmbeddedWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentEmbedded(&AIAgentEmbedded{}) }},
		{name: "AIAgentLinksV2", newZero: func() interface{} { return NewAIAgentLinksV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentLinksV2(&AIAgentLinksV2{}) }},
		{name: "AIAgentProfile", newZero: func() interface{} { return NewAIAgentProfileWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentProfile(&AIAgentProfile{}) }},
		{name: "AIAgentProviderAttributeV2", newZero: func() interface{} { return NewAIAgentProviderAttributeV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentProviderAttributeV2(&AIAgentProviderAttributeV2{}) }},
		{name: "AIAgentProviderAttributesV2", newZero: func() interface{} { return NewAIAgentProviderAttributesV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentProviderAttributesV2(&AIAgentProviderAttributesV2{}) }},
		{name: "AIAgentProviderEmbedded", newZero: func() interface{} { return NewAIAgentProviderEmbeddedWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentProviderEmbedded(&AIAgentProviderEmbedded{}) }},
		{name: "AIAgentProviderProfileMapping", newZero: func() interface{} { return NewAIAgentProviderProfileMappingWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentProviderProfileMapping(&AIAgentProviderProfileMapping{}) }},
		{name: "AIAgentProviderProfileMappingPlatformProperty", newZero: func() interface{} { return NewAIAgentProviderProfileMappingPlatformPropertyWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentProviderProfileMappingPlatformProperty(&AIAgentProviderProfileMappingPlatformProperty{})
		}},
		{name: "AIAgentProviderProfileMappingProperty", newZero: func() interface{} { return NewAIAgentProviderProfileMappingPropertyWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentProviderProfileMappingProperty(&AIAgentProviderProfileMappingProperty{})
		}},
		{name: "AIAgentProviderProfileMappingV2", newZero: func() interface{} { return NewAIAgentProviderProfileMappingV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentProviderProfileMappingV2(&AIAgentProviderProfileMappingV2{})
		}},
		{name: "AIAgentProviderSourcePriorityItem", newZero: func() interface{} { return NewAIAgentProviderSourcePriorityItemWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentProviderSourcePriorityItem(&AIAgentProviderSourcePriorityItem{})
		}},
		{name: "AIAgentProviderSourcePriorityListV2", newZero: func() interface{} { return NewAIAgentProviderSourcePriorityListV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentProviderSourcePriorityListV2(&AIAgentProviderSourcePriorityListV2{})
		}},
		{name: "AIAgentProviderSourcePriorityV2", newZero: func() interface{} { return NewAIAgentProviderSourcePriorityV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentProviderSourcePriorityV2(&AIAgentProviderSourcePriorityV2{})
		}},
		{name: "AIAgentProviderStatsListV2", newZero: func() interface{} { return NewAIAgentProviderStatsListV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentProviderStatsListV2(&AIAgentProviderStatsListV2{}) }},
		{name: "AIAgentProviderStatsV2", newZero: func() interface{} { return NewAIAgentProviderStatsV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentProviderStatsV2(&AIAgentProviderStatsV2{}) }},
		{name: "AIAgentProviderV2", newZero: func() interface{} { return NewAIAgentProviderV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentProviderV2(&AIAgentProviderV2{}) }},
		{name: "AIAgentProvidersV2", newZero: func() interface{} { return NewAIAgentProvidersV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentProvidersV2(&AIAgentProvidersV2{}) }},
		{name: "AIAgentSchemaAttribute", newZero: func() interface{} { return NewAIAgentSchemaAttributeWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentSchemaAttribute(&AIAgentSchemaAttribute{}) }},
		{name: "AIAgentSchemaAttributeMaster", newZero: func() interface{} { return NewAIAgentSchemaAttributeMasterWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentSchemaAttributeMaster(&AIAgentSchemaAttributeMaster{}) }},
		{name: "AIAgentSchemaAttributeOneOfInner", newZero: func() interface{} { return NewAIAgentSchemaAttributeOneOfInnerWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentSchemaAttributeOneOfInner(&AIAgentSchemaAttributeOneOfInner{})
		}},
		{name: "AIAgentSchemaAttributePermission", newZero: func() interface{} { return NewAIAgentSchemaAttributePermissionWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentSchemaAttributePermission(&AIAgentSchemaAttributePermission{})
		}},
		{name: "AIAgentSchemaBase", newZero: func() interface{} { return NewAIAgentSchemaBaseWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentSchemaBase(&AIAgentSchemaBase{}) }},
		{name: "AIAgentSchemaBaseProperties", newZero: func() interface{} { return NewAIAgentSchemaBasePropertiesWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentSchemaBaseProperties(&AIAgentSchemaBaseProperties{}) }},
		{name: "AIAgentSchemaCustom", newZero: func() interface{} { return NewAIAgentSchemaCustomWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentSchemaCustom(&AIAgentSchemaCustom{}) }},
		{name: "AIAgentSchemaDefinitions", newZero: func() interface{} { return NewAIAgentSchemaDefinitionsWithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentSchemaDefinitions(&AIAgentSchemaDefinitions{}) }},
		{name: "AIAgentSchemaV2", newZero: func() interface{} { return NewAIAgentSchemaV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentSchemaV2(&AIAgentSchemaV2{}) }},
		{name: "AIAgentStagingAttributeDifference", newZero: func() interface{} { return NewAIAgentStagingAttributeDifferenceWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentStagingAttributeDifference(&AIAgentStagingAttributeDifference{})
		}},
		{name: "AIAgentStagingBulkActionRequestV2", newZero: func() interface{} { return NewAIAgentStagingBulkActionRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableAIAgentStagingBulkActionRequestV2(&AIAgentStagingBulkActionRequestV2{})
		}},
		{name: "AIAgentStagingListV2", newZero: func() interface{} { return NewAIAgentStagingListV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentStagingListV2(&AIAgentStagingListV2{}) }},
		{name: "AIAgentStagingReviewAgentV2", newZero: func() interface{} { return NewAIAgentStagingReviewAgentV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentStagingReviewAgentV2(&AIAgentStagingReviewAgentV2{}) }},
		{name: "AIAgentStagingReviewV2", newZero: func() interface{} { return NewAIAgentStagingReviewV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentStagingReviewV2(&AIAgentStagingReviewV2{}) }},
		{name: "AIAgentStagingStatsV2", newZero: func() interface{} { return NewAIAgentStagingStatsV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentStagingStatsV2(&AIAgentStagingStatsV2{}) }},
		{name: "AIAgentStagingV2", newZero: func() interface{} { return NewAIAgentStagingV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentStagingV2(&AIAgentStagingV2{}) }},
		{name: "AIAgentV2", newZero: func() interface{} { return NewAIAgentV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAIAgentV2(&AIAgentV2{}) }},
		{name: "AgentClientSecretRequestBodyV2", newZero: func() interface{} { return NewAgentClientSecretRequestBodyV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableAgentClientSecretRequestBodyV2(&AgentClientSecretRequestBodyV2{})
		}},
		{name: "AgentClientSecretV2", newZero: func() interface{} { return NewAgentClientSecretV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentClientSecretV2(&AgentClientSecretV2{}) }},
		{name: "AgentCredentialLinksV2", newZero: func() interface{} { return NewAgentCredentialLinksV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentCredentialLinksV2(&AgentCredentialLinksV2{}) }},
		{name: "AgentCredentialListLinksV2", newZero: func() interface{} { return NewAgentCredentialListLinksV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentCredentialListLinksV2(&AgentCredentialListLinksV2{}) }},
		{name: "AgentGatewayAttachedAgentSummary", newZero: func() interface{} { return NewAgentGatewayAttachedAgentSummaryWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAgentGatewayAttachedAgentSummary(&AgentGatewayAttachedAgentSummary{})
		}},
		{name: "AgentGatewayAttachedAgentSummaryProfile", newZero: func() interface{} { return NewAgentGatewayAttachedAgentSummaryProfileWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAgentGatewayAttachedAgentSummaryProfile(&AgentGatewayAttachedAgentSummaryProfile{})
		}},
		{name: "AgentGatewayBase", newZero: func() interface{} { return NewAgentGatewayBaseWithDefaults() }, newNullable: func() interface{} { return NewNullableAgentGatewayBase(&AgentGatewayBase{}) }},
		{name: "AgentGatewayProfile", newZero: func() interface{} { return NewAgentGatewayProfileWithDefaults() }, newNullable: func() interface{} { return NewNullableAgentGatewayProfile(&AgentGatewayProfile{}) }},
		{name: "AgentGatewayResourceConnectionSummary", newZero: func() interface{} { return NewAgentGatewayResourceConnectionSummaryWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAgentGatewayResourceConnectionSummary(&AgentGatewayResourceConnectionSummary{})
		}},
		{name: "AgentGatewayResourceConnectionSummaryResource", newZero: func() interface{} { return NewAgentGatewayResourceConnectionSummaryResourceWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAgentGatewayResourceConnectionSummaryResource(&AgentGatewayResourceConnectionSummaryResource{})
		}},
		{name: "AgentGatewaySelectedTool", newZero: func() interface{} { return NewAgentGatewaySelectedToolWithDefaults() }, newNullable: func() interface{} { return NewNullableAgentGatewaySelectedTool(&AgentGatewaySelectedTool{}) }},
		{name: "AgentGatewaySelectedToolEmbedded", newZero: func() interface{} { return NewAgentGatewaySelectedToolEmbeddedWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAgentGatewaySelectedToolEmbedded(&AgentGatewaySelectedToolEmbedded{})
		}},
		{name: "AgentGatewayServerResource", newZero: func() interface{} { return NewAgentGatewayServerResourceWithDefaults() }, newNullable: func() interface{} { return NewNullableAgentGatewayServerResource(&AgentGatewayServerResource{}) }},
		{name: "AgentGatewayServerResourceEmbedded", newZero: func() interface{} { return NewAgentGatewayServerResourceEmbeddedWithDefaults() }, newNullable: func() interface{} {
			return NewNullableAgentGatewayServerResourceEmbedded(&AgentGatewayServerResourceEmbedded{})
		}},
		{name: "AgentGatewayToolProfile", newZero: func() interface{} { return NewAgentGatewayToolProfileWithDefaults() }, newNullable: func() interface{} { return NewNullableAgentGatewayToolProfile(&AgentGatewayToolProfile{}) }},
		{name: "AgentJsonSigningKeyCommonV2", newZero: func() interface{} { return NewAgentJsonSigningKeyCommonV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentJsonSigningKeyCommonV2(&AgentJsonSigningKeyCommonV2{}) }},
		{name: "AgentJsonWebKeyECRequestV2", newZero: func() interface{} { return NewAgentJsonWebKeyECRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentJsonWebKeyECRequestV2(&AgentJsonWebKeyECRequestV2{}) }},
		{name: "AgentJsonWebKeyECResponseV2", newZero: func() interface{} { return NewAgentJsonWebKeyECResponseV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentJsonWebKeyECResponseV2(&AgentJsonWebKeyECResponseV2{}) }},
		{name: "AgentJsonWebKeyRequestBaseV2", newZero: func() interface{} { return NewAgentJsonWebKeyRequestBaseV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentJsonWebKeyRequestBaseV2(&AgentJsonWebKeyRequestBaseV2{}) }},
		{name: "AgentJsonWebKeyResponseBaseV2", newZero: func() interface{} { return NewAgentJsonWebKeyResponseBaseV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentJsonWebKeyResponseBaseV2(&AgentJsonWebKeyResponseBaseV2{}) }},
		{name: "AgentJsonWebKeyRsaRequestV2", newZero: func() interface{} { return NewAgentJsonWebKeyRsaRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentJsonWebKeyRsaRequestV2(&AgentJsonWebKeyRsaRequestV2{}) }},
		{name: "AgentJsonWebKeyRsaResponseV2", newZero: func() interface{} { return NewAgentJsonWebKeyRsaResponseV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentJsonWebKeyRsaResponseV2(&AgentJsonWebKeyRsaResponseV2{}) }},
		{name: "AgentJwksUriRequestV2", newZero: func() interface{} { return NewAgentJwksUriRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentJwksUriRequestV2(&AgentJwksUriRequestV2{}) }},
		{name: "AgentJwksUriResponseV2", newZero: func() interface{} { return NewAgentJwksUriResponseV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentJwksUriResponseV2(&AgentJwksUriResponseV2{}) }},
		{name: "AgentPublicKeyModeRequestV2", newZero: func() interface{} { return NewAgentPublicKeyModeRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentPublicKeyModeRequestV2(&AgentPublicKeyModeRequestV2{}) }},
		{name: "AgentPublicKeyModeResponseV2", newZero: func() interface{} { return NewAgentPublicKeyModeResponseV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAgentPublicKeyModeResponseV2(&AgentPublicKeyModeResponseV2{}) }},
		{name: "ApiServerAppV2", newZero: func() interface{} { return NewApiServerAppV2WithDefaults() }, newNullable: func() interface{} { return NewNullableApiServerAppV2(&ApiServerAppV2{}) }},
		{name: "ApiServerAuthorizationServerLinkListV2", newZero: func() interface{} { return NewApiServerAuthorizationServerLinkListV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableApiServerAuthorizationServerLinkListV2(&ApiServerAuthorizationServerLinkListV2{})
		}},
		{name: "ApiServerAuthorizationServerLinkV2", newZero: func() interface{} { return NewApiServerAuthorizationServerLinkV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableApiServerAuthorizationServerLinkV2(&ApiServerAuthorizationServerLinkV2{})
		}},
		{name: "ApiServerMetadataV2", newZero: func() interface{} { return NewApiServerMetadataV2WithDefaults() }, newNullable: func() interface{} { return NewNullableApiServerMetadataV2(&ApiServerMetadataV2{}) }},
		{name: "ApiServerV2", newZero: func() interface{} { return NewApiServerV2WithDefaults() }, newNullable: func() interface{} { return NewNullableApiServerV2(&ApiServerV2{}) }},
		{name: "AuthorizationServerMetadataV2", newZero: func() interface{} { return NewAuthorizationServerMetadataV2WithDefaults() }, newNullable: func() interface{} { return NewNullableAuthorizationServerMetadataV2(&AuthorizationServerMetadataV2{}) }},
		{name: "ClientAuthSettingsAdditionalRequestParametersV2", newZero: func() interface{} { return NewClientAuthSettingsAdditionalRequestParametersV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsAdditionalRequestParametersV2(&ClientAuthSettingsAdditionalRequestParametersV2{})
		}},
		{name: "ClientAuthSettingsAdditionalRequestParametersV2Authorize", newZero: func() interface{} { return NewClientAuthSettingsAdditionalRequestParametersV2AuthorizeWithDefaults() }, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsAdditionalRequestParametersV2Authorize(&ClientAuthSettingsAdditionalRequestParametersV2Authorize{})
		}},
		{name: "ClientAuthSettingsAdditionalRequestParametersV2Token", newZero: func() interface{} { return NewClientAuthSettingsAdditionalRequestParametersV2TokenWithDefaults() }, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsAdditionalRequestParametersV2Token(&ClientAuthSettingsAdditionalRequestParametersV2Token{})
		}},
		{name: "ClientAuthSettingsAuthorizationServerConfigurationV2", newZero: func() interface{} { return NewClientAuthSettingsAuthorizationServerConfigurationV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsAuthorizationServerConfigurationV2(&ClientAuthSettingsAuthorizationServerConfigurationV2{})
		}},
		{name: "ClientAuthSettingsClientCredentialsV2", newZero: func() interface{} { return NewClientAuthSettingsClientCredentialsV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsClientCredentialsV2(&ClientAuthSettingsClientCredentialsV2{})
		}},
		{name: "ClientAuthSettingsClientCredentialsWriteV2", newZero: func() interface{} { return NewClientAuthSettingsClientCredentialsWriteV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsClientCredentialsWriteV2(&ClientAuthSettingsClientCredentialsWriteV2{})
		}},
		{name: "ClientAuthSettingsCreatableV2", newZero: func() interface{} { return NewClientAuthSettingsCreatableV2WithDefaults() }, newNullable: func() interface{} { return NewNullableClientAuthSettingsCreatableV2(&ClientAuthSettingsCreatableV2{}) }},
		{name: "ClientAuthSettingsCreatableV2OauthClientConfiguration", newZero: func() interface{} { return NewClientAuthSettingsCreatableV2OauthClientConfigurationWithDefaults() }, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsCreatableV2OauthClientConfiguration(&ClientAuthSettingsCreatableV2OauthClientConfiguration{})
		}},
		{name: "ClientAuthSettingsListV2", newZero: func() interface{} { return NewClientAuthSettingsListV2WithDefaults() }, newNullable: func() interface{} { return NewNullableClientAuthSettingsListV2(&ClientAuthSettingsListV2{}) }},
		{name: "ClientAuthSettingsPatchableV2", newZero: func() interface{} { return NewClientAuthSettingsPatchableV2WithDefaults() }, newNullable: func() interface{} { return NewNullableClientAuthSettingsPatchableV2(&ClientAuthSettingsPatchableV2{}) }},
		{name: "ClientAuthSettingsPatchableV2AuthorizationServerConfiguration", newZero: func() interface{} {
			return NewClientAuthSettingsPatchableV2AuthorizationServerConfigurationWithDefaults()
		}, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration(&ClientAuthSettingsPatchableV2AuthorizationServerConfiguration{})
		}},
		{name: "ClientAuthSettingsPatchableV2OauthClientConfiguration", newZero: func() interface{} { return NewClientAuthSettingsPatchableV2OauthClientConfigurationWithDefaults() }, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsPatchableV2OauthClientConfiguration(&ClientAuthSettingsPatchableV2OauthClientConfiguration{})
		}},
		{name: "ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters", newZero: func() interface{} {
			return NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersWithDefaults()
		}, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters(&ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters{})
		}},
		{name: "ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize", newZero: func() interface{} {
			return NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorizeWithDefaults()
		}, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize(&ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersAuthorize{})
		}},
		{name: "ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken", newZero: func() interface{} {
			return NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersTokenWithDefaults()
		}, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken(&ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken{})
		}},
		{name: "ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials", newZero: func() interface{} {
			return NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentialsWithDefaults()
		}, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials(&ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials{})
		}},
		{name: "ClientAuthSettingsResponseV2", newZero: func() interface{} { return NewClientAuthSettingsResponseV2WithDefaults() }, newNullable: func() interface{} { return NewNullableClientAuthSettingsResponseV2(&ClientAuthSettingsResponseV2{}) }},
		{name: "ClientAuthSettingsResponseV2OauthClientConfiguration", newZero: func() interface{} { return NewClientAuthSettingsResponseV2OauthClientConfigurationWithDefaults() }, newNullable: func() interface{} {
			return NewNullableClientAuthSettingsResponseV2OauthClientConfiguration(&ClientAuthSettingsResponseV2OauthClientConfiguration{})
		}},
		{name: "CreateAIAgentProviderRequestV2", newZero: func() interface{} { return NewCreateAIAgentProviderRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableCreateAIAgentProviderRequestV2(&CreateAIAgentProviderRequestV2{})
		}},
		{name: "CreateAIAgentRequestV2", newZero: func() interface{} { return NewCreateAIAgentRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableCreateAIAgentRequestV2(&CreateAIAgentRequestV2{}) }},
		{name: "CreateAgentGatewayV2Request", newZero: func() interface{} { return NewCreateAgentGatewayV2RequestWithDefaults() }, newNullable: func() interface{} { return NewNullableCreateAgentGatewayV2Request(&CreateAgentGatewayV2Request{}) }},
		{name: "CreateAgentGatewayV2RequestProfile", newZero: func() interface{} { return NewCreateAgentGatewayV2RequestProfileWithDefaults() }, newNullable: func() interface{} {
			return NewNullableCreateAgentGatewayV2RequestProfile(&CreateAgentGatewayV2RequestProfile{})
		}},
		{name: "CreateApiServerMetadataRequestV2", newZero: func() interface{} { return NewCreateApiServerMetadataRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableCreateApiServerMetadataRequestV2(&CreateApiServerMetadataRequestV2{})
		}},
		{name: "CreateApiServerRequestV2", newZero: func() interface{} { return NewCreateApiServerRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableCreateApiServerRequestV2(&CreateApiServerRequestV2{}) }},
		{name: "CreateMCPServerMetadataRequestV2", newZero: func() interface{} { return NewCreateMCPServerMetadataRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableCreateMCPServerMetadataRequestV2(&CreateMCPServerMetadataRequestV2{})
		}},
		{name: "CreateMCPServerRequestV2", newZero: func() interface{} { return NewCreateMCPServerRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableCreateMCPServerRequestV2(&CreateMCPServerRequestV2{}) }},
		{name: "CreateOINMCPServerMetadataRequestV2", newZero: func() interface{} { return NewCreateOINMCPServerMetadataRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableCreateOINMCPServerMetadataRequestV2(&CreateOINMCPServerMetadataRequestV2{})
		}},
		{name: "CreateOINMCPServerRequestV2", newZero: func() interface{} { return NewCreateOINMCPServerRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableCreateOINMCPServerRequestV2(&CreateOINMCPServerRequestV2{}) }},
		{name: "DelegationLinkAgentMetadataV2", newZero: func() interface{} { return NewDelegationLinkAgentMetadataV2WithDefaults() }, newNullable: func() interface{} { return NewNullableDelegationLinkAgentMetadataV2(&DelegationLinkAgentMetadataV2{}) }},
		{name: "DelegationLinkAppMetadataV2", newZero: func() interface{} { return NewDelegationLinkAppMetadataV2WithDefaults() }, newNullable: func() interface{} { return NewNullableDelegationLinkAppMetadataV2(&DelegationLinkAppMetadataV2{}) }},
		{name: "DelegationLinkCreatableV2", newZero: func() interface{} { return NewDelegationLinkCreatableV2WithDefaults() }, newNullable: func() interface{} { return NewNullableDelegationLinkCreatableV2(&DelegationLinkCreatableV2{}) }},
		{name: "DelegationLinkCustomAuthorizationServerMetadataV2", newZero: func() interface{} { return NewDelegationLinkCustomAuthorizationServerMetadataV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableDelegationLinkCustomAuthorizationServerMetadataV2(&DelegationLinkCustomAuthorizationServerMetadataV2{})
		}},
		{name: "DelegationLinkEmbeddedV2", newZero: func() interface{} { return NewDelegationLinkEmbeddedV2WithDefaults() }, newNullable: func() interface{} { return NewNullableDelegationLinkEmbeddedV2(&DelegationLinkEmbeddedV2{}) }},
		{name: "DelegationLinkListV2", newZero: func() interface{} { return NewDelegationLinkListV2WithDefaults() }, newNullable: func() interface{} { return NewNullableDelegationLinkListV2(&DelegationLinkListV2{}) }},
		{name: "DelegationLinkToCreatableV2", newZero: func() interface{} { return NewDelegationLinkToCreatableV2WithDefaults() }, newNullable: func() interface{} { return NewNullableDelegationLinkToCreatableV2(&DelegationLinkToCreatableV2{}) }},
		{name: "DelegationLinkToV2", newZero: func() interface{} { return NewDelegationLinkToV2WithDefaults() }, newNullable: func() interface{} { return NewNullableDelegationLinkToV2(&DelegationLinkToV2{}) }},
		{name: "DelegationLinkV2", newZero: func() interface{} { return NewDelegationLinkV2WithDefaults() }, newNullable: func() interface{} { return NewNullableDelegationLinkV2(&DelegationLinkV2{}) }},
		{name: "DiscoverMCPServerRequestV2", newZero: func() interface{} { return NewDiscoverMCPServerRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableDiscoverMCPServerRequestV2(&DiscoverMCPServerRequestV2{}) }},
		{name: "Error", newZero: func() interface{} { return NewErrorWithDefaults() }, newNullable: func() interface{} { return NewNullableError(&Error{}) }},
		{name: "ErrorCause", newZero: func() interface{} { return NewErrorCauseWithDefaults() }, newNullable: func() interface{} { return NewNullableErrorCause(&ErrorCause{}) }},
		{name: "HrefHints", newZero: func() interface{} { return NewHrefHintsWithDefaults() }, newNullable: func() interface{} { return NewNullableHrefHints(&HrefHints{}) }},
		{name: "HrefObject", newZero: func() interface{} { return NewHrefObjectWithDefaults() }, newNullable: func() interface{} { return NewNullableHrefObject(&HrefObject{}) }},
		{name: "HrefObjectNextLink", newZero: func() interface{} { return NewHrefObjectNextLinkWithDefaults() }, newNullable: func() interface{} { return NewNullableHrefObjectNextLink(&HrefObjectNextLink{}) }},
		{name: "HrefObjectSelfLink", newZero: func() interface{} { return NewHrefObjectSelfLinkWithDefaults() }, newNullable: func() interface{} { return NewNullableHrefObjectSelfLink(&HrefObjectSelfLink{}) }},
		{name: "LinkMCPServerAuthorizationServerRequestV2", newZero: func() interface{} { return NewLinkMCPServerAuthorizationServerRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableLinkMCPServerAuthorizationServerRequestV2(&LinkMCPServerAuthorizationServerRequestV2{})
		}},
		{name: "LinkResourceServerAuthorizationServerRequestV2", newZero: func() interface{} { return NewLinkResourceServerAuthorizationServerRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableLinkResourceServerAuthorizationServerRequestV2(&LinkResourceServerAuthorizationServerRequestV2{})
		}},
		{name: "LinksNext", newZero: func() interface{} { return NewLinksNextWithDefaults() }, newNullable: func() interface{} { return NewNullableLinksNext(&LinksNext{}) }},
		{name: "LinksSelf", newZero: func() interface{} { return NewLinksSelfWithDefaults() }, newNullable: func() interface{} { return NewNullableLinksSelf(&LinksSelf{}) }},
		{name: "LinksSelfAndNext", newZero: func() interface{} { return NewLinksSelfAndNextWithDefaults() }, newNullable: func() interface{} { return NewNullableLinksSelfAndNext(&LinksSelfAndNext{}) }},
		{name: "ListA2AServersV2200Response", newZero: func() interface{} { return NewListA2AServersV2200ResponseWithDefaults() }, newNullable: func() interface{} { return NewNullableListA2AServersV2200Response(&ListA2AServersV2200Response{}) }},
		{name: "ListAIAgentsV2200Response", newZero: func() interface{} { return NewListAIAgentsV2200ResponseWithDefaults() }, newNullable: func() interface{} { return NewNullableListAIAgentsV2200Response(&ListAIAgentsV2200Response{}) }},
		{name: "ListAgentClientSecretsV2200Response", newZero: func() interface{} { return NewListAgentClientSecretsV2200ResponseWithDefaults() }, newNullable: func() interface{} {
			return NewNullableListAgentClientSecretsV2200Response(&ListAgentClientSecretsV2200Response{})
		}},
		{name: "ListAgentGatewayTools200Response", newZero: func() interface{} { return NewListAgentGatewayTools200ResponseWithDefaults() }, newNullable: func() interface{} {
			return NewNullableListAgentGatewayTools200Response(&ListAgentGatewayTools200Response{})
		}},
		{name: "ListAgentGatewayTools200ResponseLinks", newZero: func() interface{} { return NewListAgentGatewayTools200ResponseLinksWithDefaults() }, newNullable: func() interface{} {
			return NewNullableListAgentGatewayTools200ResponseLinks(&ListAgentGatewayTools200ResponseLinks{})
		}},
		{name: "ListAgentGateways200Response", newZero: func() interface{} { return NewListAgentGateways200ResponseWithDefaults() }, newNullable: func() interface{} { return NewNullableListAgentGateways200Response(&ListAgentGateways200Response{}) }},
		{name: "ListAgentGatewaysV2200Response", newZero: func() interface{} { return NewListAgentGatewaysV2200ResponseWithDefaults() }, newNullable: func() interface{} {
			return NewNullableListAgentGatewaysV2200Response(&ListAgentGatewaysV2200Response{})
		}},
		{name: "ListAgentJwkV2200Response", newZero: func() interface{} { return NewListAgentJwkV2200ResponseWithDefaults() }, newNullable: func() interface{} { return NewNullableListAgentJwkV2200Response(&ListAgentJwkV2200Response{}) }},
		{name: "ListApiServersV2200Response", newZero: func() interface{} { return NewListApiServersV2200ResponseWithDefaults() }, newNullable: func() interface{} { return NewNullableListApiServersV2200Response(&ListApiServersV2200Response{}) }},
		{name: "ListMCPServersV2200Response", newZero: func() interface{} { return NewListMCPServersV2200ResponseWithDefaults() }, newNullable: func() interface{} { return NewNullableListMCPServersV2200Response(&ListMCPServersV2200Response{}) }},
		{name: "MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2", newZero: func() interface{} {
			return NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults()
		}, newNullable: func() interface{} {
			return NewNullableMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2(&MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{})
		}},
		{name: "MCPServerAuthorizationServerLinkListV2", newZero: func() interface{} { return NewMCPServerAuthorizationServerLinkListV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableMCPServerAuthorizationServerLinkListV2(&MCPServerAuthorizationServerLinkListV2{})
		}},
		{name: "MCPServerAuthorizationServerLinkV2", newZero: func() interface{} { return NewMCPServerAuthorizationServerLinkV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableMCPServerAuthorizationServerLinkV2(&MCPServerAuthorizationServerLinkV2{})
		}},
		{name: "MCPServerAuthorizationServerProtocolConfigurationsV2", newZero: func() interface{} { return NewMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableMCPServerAuthorizationServerProtocolConfigurationsV2(&MCPServerAuthorizationServerProtocolConfigurationsV2{})
		}},
		{name: "MCPServerAuthorizationServerStsProtocolConfigurationV2", newZero: func() interface{} { return NewMCPServerAuthorizationServerStsProtocolConfigurationV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableMCPServerAuthorizationServerStsProtocolConfigurationV2(&MCPServerAuthorizationServerStsProtocolConfigurationV2{})
		}},
		{name: "MCPServerClientV2", newZero: func() interface{} { return NewMCPServerClientV2WithDefaults() }, newNullable: func() interface{} { return NewNullableMCPServerClientV2(&MCPServerClientV2{}) }},
		{name: "MCPServerDiscoveredToolV2", newZero: func() interface{} { return NewMCPServerDiscoveredToolV2WithDefaults() }, newNullable: func() interface{} { return NewNullableMCPServerDiscoveredToolV2(&MCPServerDiscoveredToolV2{}) }},
		{name: "MCPServerDiscoveredToolsListV2", newZero: func() interface{} { return NewMCPServerDiscoveredToolsListV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableMCPServerDiscoveredToolsListV2(&MCPServerDiscoveredToolsListV2{})
		}},
		{name: "MCPServerDiscoveredToolsListV2Links", newZero: func() interface{} { return NewMCPServerDiscoveredToolsListV2LinksWithDefaults() }, newNullable: func() interface{} {
			return NewNullableMCPServerDiscoveredToolsListV2Links(&MCPServerDiscoveredToolsListV2Links{})
		}},
		{name: "MCPServerDiscoveryCredentialClientAuthInputV2", newZero: func() interface{} { return NewMCPServerDiscoveryCredentialClientAuthInputV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableMCPServerDiscoveryCredentialClientAuthInputV2(&MCPServerDiscoveryCredentialClientAuthInputV2{})
		}},
		{name: "MCPServerDiscoveryCredentialIdentityAssertionInputV2", newZero: func() interface{} { return NewMCPServerDiscoveryCredentialIdentityAssertionInputV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableMCPServerDiscoveryCredentialIdentityAssertionInputV2(&MCPServerDiscoveryCredentialIdentityAssertionInputV2{})
		}},
		{name: "MCPServerDiscoveryCredentialV2", newZero: func() interface{} { return NewMCPServerDiscoveryCredentialV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableMCPServerDiscoveryCredentialV2(&MCPServerDiscoveryCredentialV2{})
		}},
		{name: "MCPServerMetadataV2", newZero: func() interface{} { return NewMCPServerMetadataV2WithDefaults() }, newNullable: func() interface{} { return NewNullableMCPServerMetadataV2(&MCPServerMetadataV2{}) }},
		{name: "MCPServerToolDiscoveryListV2", newZero: func() interface{} { return NewMCPServerToolDiscoveryListV2WithDefaults() }, newNullable: func() interface{} { return NewNullableMCPServerToolDiscoveryListV2(&MCPServerToolDiscoveryListV2{}) }},
		{name: "MCPServerToolDiscoveryV2", newZero: func() interface{} { return NewMCPServerToolDiscoveryV2WithDefaults() }, newNullable: func() interface{} { return NewNullableMCPServerToolDiscoveryV2(&MCPServerToolDiscoveryV2{}) }},
		{name: "MCPServerV2", newZero: func() interface{} { return NewMCPServerV2WithDefaults() }, newNullable: func() interface{} { return NewNullableMCPServerV2(&MCPServerV2{}) }},
		{name: "OktaAuthorizationServerDelegationLinkFromCreatableV2", newZero: func() interface{} { return NewOktaAuthorizationServerDelegationLinkFromCreatableV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableOktaAuthorizationServerDelegationLinkFromCreatableV2(&OktaAuthorizationServerDelegationLinkFromCreatableV2{})
		}},
		{name: "OktaAuthorizationServerDelegationLinkFromV2", newZero: func() interface{} { return NewOktaAuthorizationServerDelegationLinkFromV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableOktaAuthorizationServerDelegationLinkFromV2(&OktaAuthorizationServerDelegationLinkFromV2{})
		}},
		{name: "OrgConfigPropertyValueV2", newZero: func() interface{} { return NewOrgConfigPropertyValueV2WithDefaults() }, newNullable: func() interface{} { return NewNullableOrgConfigPropertyValueV2(&OrgConfigPropertyValueV2{}) }},
		{name: "Owners", newZero: func() interface{} { return NewOwnersWithDefaults() }, newNullable: func() interface{} { return NewNullableOwners(&Owners{}) }},
		{name: "PatchAIAgentProfile", newZero: func() interface{} { return NewPatchAIAgentProfileWithDefaults() }, newNullable: func() interface{} { return NewNullablePatchAIAgentProfile(&PatchAIAgentProfile{}) }},
		{name: "PatchAIAgentRequestV2", newZero: func() interface{} { return NewPatchAIAgentRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullablePatchAIAgentRequestV2(&PatchAIAgentRequestV2{}) }},
		{name: "PatchAgentGatewayV2Request", newZero: func() interface{} { return NewPatchAgentGatewayV2RequestWithDefaults() }, newNullable: func() interface{} { return NewNullablePatchAgentGatewayV2Request(&PatchAgentGatewayV2Request{}) }},
		{name: "PatchAgentGatewayV2RequestProfile", newZero: func() interface{} { return NewPatchAgentGatewayV2RequestProfileWithDefaults() }, newNullable: func() interface{} {
			return NewNullablePatchAgentGatewayV2RequestProfile(&PatchAgentGatewayV2RequestProfile{})
		}},
		{name: "PatchApiServerMetadataRequestV2", newZero: func() interface{} { return NewPatchApiServerMetadataRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullablePatchApiServerMetadataRequestV2(&PatchApiServerMetadataRequestV2{})
		}},
		{name: "PatchApiServerRequestV2", newZero: func() interface{} { return NewPatchApiServerRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullablePatchApiServerRequestV2(&PatchApiServerRequestV2{}) }},
		{name: "PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2", newZero: func() interface{} {
			return NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults()
		}, newNullable: func() interface{} {
			return NewNullablePatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2(&PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2{})
		}},
		{name: "PatchMCPServerAuthorizationServerProtocolConfigurationsV2", newZero: func() interface{} { return NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullablePatchMCPServerAuthorizationServerProtocolConfigurationsV2(&PatchMCPServerAuthorizationServerProtocolConfigurationsV2{})
		}},
		{name: "PatchMCPServerAuthorizationServerRequestV2", newZero: func() interface{} { return NewPatchMCPServerAuthorizationServerRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullablePatchMCPServerAuthorizationServerRequestV2(&PatchMCPServerAuthorizationServerRequestV2{})
		}},
		{name: "PatchMCPServerMetadataRequestV2", newZero: func() interface{} { return NewPatchMCPServerMetadataRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullablePatchMCPServerMetadataRequestV2(&PatchMCPServerMetadataRequestV2{})
		}},
		{name: "PatchMCPServerRequestV2", newZero: func() interface{} { return NewPatchMCPServerRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullablePatchMCPServerRequestV2(&PatchMCPServerRequestV2{}) }},
		{name: "PotentialConnectionListV2", newZero: func() interface{} { return NewPotentialConnectionListV2WithDefaults() }, newNullable: func() interface{} { return NewNullablePotentialConnectionListV2(&PotentialConnectionListV2{}) }},
		{name: "PotentialConnectionV2", newZero: func() interface{} { return NewPotentialConnectionV2WithDefaults() }, newNullable: func() interface{} { return NewNullablePotentialConnectionV2(&PotentialConnectionV2{}) }},
		{name: "ReplaceAIAgentProviderRequestV2", newZero: func() interface{} { return NewReplaceAIAgentProviderRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableReplaceAIAgentProviderRequestV2(&ReplaceAIAgentProviderRequestV2{})
		}},
		{name: "ReplaceAIAgentProviderSourcePrioritiesRequestV2", newZero: func() interface{} { return NewReplaceAIAgentProviderSourcePrioritiesRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableReplaceAIAgentProviderSourcePrioritiesRequestV2(&ReplaceAIAgentProviderSourcePrioritiesRequestV2{})
		}},
		{name: "ResourceConnectionA2aServerResourceV2", newZero: func() interface{} { return NewResourceConnectionA2aServerResourceV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionA2aServerResourceV2(&ResourceConnectionA2aServerResourceV2{})
		}},
		{name: "ResourceConnectionActorV2", newZero: func() interface{} { return NewResourceConnectionActorV2WithDefaults() }, newNullable: func() interface{} { return NewNullableResourceConnectionActorV2(&ResourceConnectionActorV2{}) }},
		{name: "ResourceConnectionApiServerResourceV2", newZero: func() interface{} { return NewResourceConnectionApiServerResourceV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionApiServerResourceV2(&ResourceConnectionApiServerResourceV2{})
		}},
		{name: "ResourceConnectionAppInstanceV2", newZero: func() interface{} { return NewResourceConnectionAppInstanceV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionAppInstanceV2(&ResourceConnectionAppInstanceV2{})
		}},
		{name: "ResourceConnectionAuthorizationServerV2", newZero: func() interface{} { return NewResourceConnectionAuthorizationServerV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionAuthorizationServerV2(&ResourceConnectionAuthorizationServerV2{})
		}},
		{name: "ResourceConnectionCredentialV2", newZero: func() interface{} { return NewResourceConnectionCredentialV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionCredentialV2(&ResourceConnectionCredentialV2{})
		}},
		{name: "ResourceConnectionIdentityAssertionProtocolV2", newZero: func() interface{} { return NewResourceConnectionIdentityAssertionProtocolV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionIdentityAssertionProtocolV2(&ResourceConnectionIdentityAssertionProtocolV2{})
		}},
		{name: "ResourceConnectionListV2", newZero: func() interface{} { return NewResourceConnectionListV2WithDefaults() }, newNullable: func() interface{} { return NewNullableResourceConnectionListV2(&ResourceConnectionListV2{}) }},
		{name: "ResourceConnectionMcpServerResourceV2", newZero: func() interface{} { return NewResourceConnectionMcpServerResourceV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionMcpServerResourceV2(&ResourceConnectionMcpServerResourceV2{})
		}},
		{name: "ResourceConnectionPatchV2", newZero: func() interface{} { return NewResourceConnectionPatchV2WithDefaults() }, newNullable: func() interface{} { return NewNullableResourceConnectionPatchV2(&ResourceConnectionPatchV2{}) }},
		{name: "ResourceConnectionProtocolPatchV2", newZero: func() interface{} { return NewResourceConnectionProtocolPatchV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionProtocolPatchV2(&ResourceConnectionProtocolPatchV2{})
		}},
		{name: "ResourceConnectionServiceAccountResourceV2", newZero: func() interface{} { return NewResourceConnectionServiceAccountResourceV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionServiceAccountResourceV2(&ResourceConnectionServiceAccountResourceV2{})
		}},
		{name: "ResourceConnectionStsProtocolV2", newZero: func() interface{} { return NewResourceConnectionStsProtocolV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionStsProtocolV2(&ResourceConnectionStsProtocolV2{})
		}},
		{name: "ResourceConnectionV2", newZero: func() interface{} { return NewResourceConnectionV2WithDefaults() }, newNullable: func() interface{} { return NewNullableResourceConnectionV2(&ResourceConnectionV2{}) }},
		{name: "ResourceConnectionVaultSecretResourceV2", newZero: func() interface{} { return NewResourceConnectionVaultSecretResourceV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceConnectionVaultSecretResourceV2(&ResourceConnectionVaultSecretResourceV2{})
		}},
		{name: "ResourceConnectionWebLinksV2", newZero: func() interface{} { return NewResourceConnectionWebLinksV2WithDefaults() }, newNullable: func() interface{} { return NewNullableResourceConnectionWebLinksV2(&ResourceConnectionWebLinksV2{}) }},
		{name: "ResourceServerAuthorizationServerLinkListV2", newZero: func() interface{} { return NewResourceServerAuthorizationServerLinkListV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceServerAuthorizationServerLinkListV2(&ResourceServerAuthorizationServerLinkListV2{})
		}},
		{name: "ResourceServerAuthorizationServerLinkV2", newZero: func() interface{} { return NewResourceServerAuthorizationServerLinkV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceServerAuthorizationServerLinkV2(&ResourceServerAuthorizationServerLinkV2{})
		}},
		{name: "ResourceServerAuthorizationServerV2", newZero: func() interface{} { return NewResourceServerAuthorizationServerV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceServerAuthorizationServerV2(&ResourceServerAuthorizationServerV2{})
		}},
		{name: "ResourceServerEmbeddedCountsV2", newZero: func() interface{} { return NewResourceServerEmbeddedCountsV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceServerEmbeddedCountsV2(&ResourceServerEmbeddedCountsV2{})
		}},
		{name: "ResourceServerEmbeddedV2", newZero: func() interface{} { return NewResourceServerEmbeddedV2WithDefaults() }, newNullable: func() interface{} { return NewNullableResourceServerEmbeddedV2(&ResourceServerEmbeddedV2{}) }},
		{name: "ResourceServerOperationErrorDetails", newZero: func() interface{} { return NewResourceServerOperationErrorDetailsWithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceServerOperationErrorDetails(&ResourceServerOperationErrorDetails{})
		}},
		{name: "ResourceServerOperationListResponse", newZero: func() interface{} { return NewResourceServerOperationListResponseWithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceServerOperationListResponse(&ResourceServerOperationListResponse{})
		}},
		{name: "ResourceServerOperationListResponseLinks", newZero: func() interface{} { return NewResourceServerOperationListResponseLinksWithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceServerOperationListResponseLinks(&ResourceServerOperationListResponseLinks{})
		}},
		{name: "ResourceServerOperationResponse", newZero: func() interface{} { return NewResourceServerOperationResponseWithDefaults() }, newNullable: func() interface{} {
			return NewNullableResourceServerOperationResponse(&ResourceServerOperationResponse{})
		}},
		{name: "ResourceServerResource", newZero: func() interface{} { return NewResourceServerResourceWithDefaults() }, newNullable: func() interface{} { return NewNullableResourceServerResource(&ResourceServerResource{}) }},
		{name: "SamlApplicationDelegationLinkFromCreatableV2", newZero: func() interface{} { return NewSamlApplicationDelegationLinkFromCreatableV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableSamlApplicationDelegationLinkFromCreatableV2(&SamlApplicationDelegationLinkFromCreatableV2{})
		}},
		{name: "SamlApplicationDelegationLinkFromV2", newZero: func() interface{} { return NewSamlApplicationDelegationLinkFromV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableSamlApplicationDelegationLinkFromV2(&SamlApplicationDelegationLinkFromV2{})
		}},
		{name: "Schedule", newZero: func() interface{} { return NewScheduleWithDefaults() }, newNullable: func() interface{} { return NewNullableSchedule(&Schedule{}) }},
		{name: "UpdateAIAgentProviderRequestV2", newZero: func() interface{} { return NewUpdateAIAgentProviderRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableUpdateAIAgentProviderRequestV2(&UpdateAIAgentProviderRequestV2{})
		}},
		{name: "UpdateAIAgentProviderRequestV2Owners", newZero: func() interface{} { return NewUpdateAIAgentProviderRequestV2OwnersWithDefaults() }, newNullable: func() interface{} {
			return NewNullableUpdateAIAgentProviderRequestV2Owners(&UpdateAIAgentProviderRequestV2Owners{})
		}},
		{name: "UpdateAIAgentProviderRequestV2Schedule", newZero: func() interface{} { return NewUpdateAIAgentProviderRequestV2ScheduleWithDefaults() }, newNullable: func() interface{} {
			return NewNullableUpdateAIAgentProviderRequestV2Schedule(&UpdateAIAgentProviderRequestV2Schedule{})
		}},
		{name: "UpdateAIAgentRequestV2", newZero: func() interface{} { return NewUpdateAIAgentRequestV2WithDefaults() }, newNullable: func() interface{} { return NewNullableUpdateAIAgentRequestV2(&UpdateAIAgentRequestV2{}) }},
		{name: "ValidateAIAgentProviderRequestV2", newZero: func() interface{} { return NewValidateAIAgentProviderRequestV2WithDefaults() }, newNullable: func() interface{} {
			return NewNullableValidateAIAgentProviderRequestV2(&ValidateAIAgentProviderRequestV2{})
		}},
		{name: "WorkloadPrincipalOAuthClient", newZero: func() interface{} { return NewWorkloadPrincipalOAuthClientWithDefaults() }, newNullable: func() interface{} { return NewNullableWorkloadPrincipalOAuthClient(&WorkloadPrincipalOAuthClient{}) }},
		{name: "WorkloadPrincipalOAuthClientCimdRequest", newZero: func() interface{} { return NewWorkloadPrincipalOAuthClientCimdRequestWithDefaults() }, newNullable: func() interface{} {
			return NewNullableWorkloadPrincipalOAuthClientCimdRequest(&WorkloadPrincipalOAuthClientCimdRequest{})
		}},
		{name: "WorkloadPrincipalSignOnProvider", newZero: func() interface{} { return NewWorkloadPrincipalSignOnProviderWithDefaults() }, newNullable: func() interface{} {
			return NewNullableWorkloadPrincipalSignOnProvider(&WorkloadPrincipalSignOnProvider{})
		}},
		{name: "WorkloadPrincipalSignOnProviderExistingApp", newZero: func() interface{} { return NewWorkloadPrincipalSignOnProviderExistingAppWithDefaults() }, newNullable: func() interface{} {
			return NewNullableWorkloadPrincipalSignOnProviderExistingApp(&WorkloadPrincipalSignOnProviderExistingApp{})
		}},
		{name: "WorkloadPrincipalSignOnProviderNewOidcApp", newZero: func() interface{} { return NewWorkloadPrincipalSignOnProviderNewOidcAppWithDefaults() }, newNullable: func() interface{} {
			return NewNullableWorkloadPrincipalSignOnProviderNewOidcApp(&WorkloadPrincipalSignOnProviderNewOidcApp{})
		}},
	})
}

func TestModels_Unions(t *testing.T) {
	runModelTests(t, []modelCase{
		{name: "AgentJsonSigningKeyRequestV2", newZero: func() interface{} { return &AgentJsonSigningKeyRequestV2{} }, newNullable: func() interface{} { return NewNullableAgentJsonSigningKeyRequestV2(&AgentJsonSigningKeyRequestV2{}) }},
		{name: "AgentJsonSigningKeyResponseV2", newZero: func() interface{} { return &AgentJsonSigningKeyResponseV2{} }, newNullable: func() interface{} { return NewNullableAgentJsonSigningKeyResponseV2(&AgentJsonSigningKeyResponseV2{}) }},
		{name: "DelegationLinkFromCreatableV2", newZero: func() interface{} { return &DelegationLinkFromCreatableV2{} }, newNullable: func() interface{} { return NewNullableDelegationLinkFromCreatableV2(&DelegationLinkFromCreatableV2{}) }},
		{name: "DelegationLinkFromV2", newZero: func() interface{} { return &DelegationLinkFromV2{} }, newNullable: func() interface{} { return NewNullableDelegationLinkFromV2(&DelegationLinkFromV2{}) }},
		{name: "MCPServerDiscoveryCredentialInputV2", newZero: func() interface{} { return &MCPServerDiscoveryCredentialInputV2{} }, newNullable: func() interface{} {
			return NewNullableMCPServerDiscoveryCredentialInputV2(&MCPServerDiscoveryCredentialInputV2{})
		}},
		{name: "PatchWorkloadPrincipalSignOnProviderRequest", newZero: func() interface{} { return &PatchWorkloadPrincipalSignOnProviderRequest{} }, newNullable: func() interface{} {
			return NewNullablePatchWorkloadPrincipalSignOnProviderRequest(&PatchWorkloadPrincipalSignOnProviderRequest{})
		}},
		{name: "RegisterMCPServerRequestV2", newZero: func() interface{} { return &RegisterMCPServerRequestV2{} }, newNullable: func() interface{} { return NewNullableRegisterMCPServerRequestV2(&RegisterMCPServerRequestV2{}) }},
		{name: "ResourceConnectionProtocolV2", newZero: func() interface{} { return &ResourceConnectionProtocolV2{} }, newNullable: func() interface{} { return NewNullableResourceConnectionProtocolV2(&ResourceConnectionProtocolV2{}) }},
		{name: "ResourceConnectionResourceV2", newZero: func() interface{} { return &ResourceConnectionResourceV2{} }, newNullable: func() interface{} { return NewNullableResourceConnectionResourceV2(&ResourceConnectionResourceV2{}) }},
		{name: "WorkloadPrincipalSignOnProviderRequest", newZero: func() interface{} { return &WorkloadPrincipalSignOnProviderRequest{} }, newNullable: func() interface{} {
			return NewNullableWorkloadPrincipalSignOnProviderRequest(&WorkloadPrincipalSignOnProviderRequest{})
		}},
	})
}

func TestModels_Enums(t *testing.T) {
	runEnumTests(t, []enumCase{
		{name: "AIAgentProviderStage", values: []interface{}{AIAGENTPROVIDERSTAGE_NEWLY_IMPORTED}, fromValue: func(v interface{}) (interface{}, error) {
			return NewAIAgentProviderStageFromValue(string(v.(AIAgentProviderStage)))
		}, invalid: AIAgentProviderStage("__invalid__")},
		{name: "AIAgentProviderStatus", values: []interface{}{AIAGENTPROVIDERSTATUS_REAUTHENTICATE}, fromValue: func(v interface{}) (interface{}, error) {
			return NewAIAgentProviderStatusFromValue(string(v.(AIAgentProviderStatus)))
		}, invalid: AIAgentProviderStatus("__invalid__")},
		{name: "AIAgentStagingAttributeDifferenceStatus", values: []interface{}{AIAGENTSTAGINGATTRIBUTEDIFFERENCESTATUS_OVERWRITING}, fromValue: func(v interface{}) (interface{}, error) {
			return NewAIAgentStagingAttributeDifferenceStatusFromValue(string(v.(AIAgentStagingAttributeDifferenceStatus)))
		}, invalid: AIAgentStagingAttributeDifferenceStatus("__invalid__")},
		{name: "AIAgentStagingType", values: []interface{}{AIAGENTSTAGINGTYPE_DUPLICATE}, fromValue: func(v interface{}) (interface{}, error) {
			return NewAIAgentStagingTypeFromValue(string(v.(AIAgentStagingType)))
		}, invalid: AIAgentStagingType("__invalid__")},
		{name: "ApiServerStatusV2", values: []interface{}{APISERVERSTATUSV2_INACTIVE}, fromValue: func(v interface{}) (interface{}, error) {
			return NewApiServerStatusV2FromValue(string(v.(ApiServerStatusV2)))
		}, invalid: ApiServerStatusV2("__invalid__")},
		{name: "AuthorizationServerProtocolV2", values: []interface{}{AUTHORIZATIONSERVERPROTOCOLV2_IDENTITY_ASSERTION}, fromValue: func(v interface{}) (interface{}, error) {
			return NewAuthorizationServerProtocolV2FromValue(string(v.(AuthorizationServerProtocolV2)))
		}, invalid: AuthorizationServerProtocolV2("__invalid__")},
		{name: "AuthorizationServerStatusV2", values: []interface{}{AUTHORIZATIONSERVERSTATUSV2_INACTIVE}, fromValue: func(v interface{}) (interface{}, error) {
			return NewAuthorizationServerStatusV2FromValue(string(v.(AuthorizationServerStatusV2)))
		}, invalid: AuthorizationServerStatusV2("__invalid__")},
		{name: "AuthorizationServerTypeV2", values: []interface{}{AUTHORIZATIONSERVERTYPEV2_DISCOVERABLE}, fromValue: func(v interface{}) (interface{}, error) {
			return NewAuthorizationServerTypeV2FromValue(string(v.(AuthorizationServerTypeV2)))
		}, invalid: AuthorizationServerTypeV2("__invalid__")},
		{name: "ClientAuthSettingsCredentialTypeV2", values: []interface{}{CLIENTAUTHSETTINGSCREDENTIALTYPEV2_CLIENT_SECRET}, fromValue: func(v interface{}) (interface{}, error) {
			return NewClientAuthSettingsCredentialTypeV2FromValue(string(v.(ClientAuthSettingsCredentialTypeV2)))
		}, invalid: ClientAuthSettingsCredentialTypeV2("__invalid__")},
		{name: "ClientAuthSettingsGrantTypeV2", values: []interface{}{CLIENTAUTHSETTINGSGRANTTYPEV2_URN_IETF_PARAMS_OAUTH_GRANT_TYPE_JWT_BEARER}, fromValue: func(v interface{}) (interface{}, error) {
			return NewClientAuthSettingsGrantTypeV2FromValue(string(v.(ClientAuthSettingsGrantTypeV2)))
		}, invalid: ClientAuthSettingsGrantTypeV2("__invalid__")},
		{name: "ClientAuthSettingsProtocol", values: []interface{}{CLIENTAUTHSETTINGSPROTOCOL_OAUTH2}, fromValue: func(v interface{}) (interface{}, error) {
			return NewClientAuthSettingsProtocolFromValue(string(v.(ClientAuthSettingsProtocol)))
		}, invalid: ClientAuthSettingsProtocol("__invalid__")},
		{name: "ClientAuthSettingsPurposeV2", values: []interface{}{CLIENTAUTHSETTINGSPURPOSEV2_AGENT_IMPORT}, fromValue: func(v interface{}) (interface{}, error) {
			return NewClientAuthSettingsPurposeV2FromValue(string(v.(ClientAuthSettingsPurposeV2)))
		}, invalid: ClientAuthSettingsPurposeV2("__invalid__")},
		{name: "ClientAuthSettingsRegistrationMethod", values: []interface{}{CLIENTAUTHSETTINGSREGISTRATIONMETHOD_STATIC}, fromValue: func(v interface{}) (interface{}, error) {
			return NewClientAuthSettingsRegistrationMethodFromValue(string(v.(ClientAuthSettingsRegistrationMethod)))
		}, invalid: ClientAuthSettingsRegistrationMethod("__invalid__")},
		{name: "DelegationLinkTokenTypeV2", values: []interface{}{DELEGATIONLINKTOKENTYPEV2_SAML_ASSERTION}, fromValue: func(v interface{}) (interface{}, error) {
			return NewDelegationLinkTokenTypeV2FromValue(string(v.(DelegationLinkTokenTypeV2)))
		}, invalid: DelegationLinkTokenTypeV2("__invalid__")},
		{name: "HttpMethod", values: []interface{}{HTTPMETHOD_DELETE}, fromValue: func(v interface{}) (interface{}, error) { return NewHttpMethodFromValue(string(v.(HttpMethod))) }, invalid: HttpMethod("__invalid__")},
		{name: "MCPServerStatusV2", values: []interface{}{MCPSERVERSTATUSV2_INACTIVE}, fromValue: func(v interface{}) (interface{}, error) {
			return NewMCPServerStatusV2FromValue(string(v.(MCPServerStatusV2)))
		}, invalid: MCPServerStatusV2("__invalid__")},
		{name: "OktaAuthorizationServerApplicationTypeV2", values: []interface{}{OKTAAUTHORIZATIONSERVERAPPLICATIONTYPEV2_SERVICE}, fromValue: func(v interface{}) (interface{}, error) {
			return NewOktaAuthorizationServerApplicationTypeV2FromValue(string(v.(OktaAuthorizationServerApplicationTypeV2)))
		}, invalid: OktaAuthorizationServerApplicationTypeV2("__invalid__")},
		{name: "OktaAuthorizationServerGrantTypeV2", values: []interface{}{OKTAAUTHORIZATIONSERVERGRANTTYPEV2_URN_IETF_PARAMS_OAUTH_GRANT_TYPE_TOKEN_EXCHANGE}, fromValue: func(v interface{}) (interface{}, error) {
			return NewOktaAuthorizationServerGrantTypeV2FromValue(string(v.(OktaAuthorizationServerGrantTypeV2)))
		}, invalid: OktaAuthorizationServerGrantTypeV2("__invalid__")},
		{name: "PatchAIAgentProviderStage", values: []interface{}{PATCHAIAGENTPROVIDERSTAGE_NEWLY_IMPORTED}, fromValue: func(v interface{}) (interface{}, error) {
			return NewPatchAIAgentProviderStageFromValue(string(v.(PatchAIAgentProviderStage)))
		}, invalid: PatchAIAgentProviderStage("__invalid__")},
		{name: "ResourceConnectionA2aServerResourceTypeV2", values: []interface{}{RESOURCECONNECTIONA2ASERVERRESOURCETYPEV2_A2_A_SERVER}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionA2aServerResourceTypeV2FromValue(string(v.(ResourceConnectionA2aServerResourceTypeV2)))
		}, invalid: ResourceConnectionA2aServerResourceTypeV2("__invalid__")},
		{name: "ResourceConnectionActorTypeV2", values: []interface{}{RESOURCECONNECTIONACTORTYPEV2_VIRTUAL_MCP_SERVER}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionActorTypeV2FromValue(string(v.(ResourceConnectionActorTypeV2)))
		}, invalid: ResourceConnectionActorTypeV2("__invalid__")},
		{name: "ResourceConnectionApiServerResourceTypeV2", values: []interface{}{RESOURCECONNECTIONAPISERVERRESOURCETYPEV2_API_SERVER}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionApiServerResourceTypeV2FromValue(string(v.(ResourceConnectionApiServerResourceTypeV2)))
		}, invalid: ResourceConnectionApiServerResourceTypeV2("__invalid__")},
		{name: "ResourceConnectionCredentialTypeV2", values: []interface{}{RESOURCECONNECTIONCREDENTIALTYPEV2_ACCESS_TOKEN}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionCredentialTypeV2FromValue(string(v.(ResourceConnectionCredentialTypeV2)))
		}, invalid: ResourceConnectionCredentialTypeV2("__invalid__")},
		{name: "ResourceConnectionIdentityAssertionProtocolTypeV2", values: []interface{}{RESOURCECONNECTIONIDENTITYASSERTIONPROTOCOLTYPEV2_IDENTITY_ASSERTION}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionIdentityAssertionProtocolTypeV2FromValue(string(v.(ResourceConnectionIdentityAssertionProtocolTypeV2)))
		}, invalid: ResourceConnectionIdentityAssertionProtocolTypeV2("__invalid__")},
		{name: "ResourceConnectionMcpServerResourceTypeV2", values: []interface{}{RESOURCECONNECTIONMCPSERVERRESOURCETYPEV2_MCP_SERVER}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionMcpServerResourceTypeV2FromValue(string(v.(ResourceConnectionMcpServerResourceTypeV2)))
		}, invalid: ResourceConnectionMcpServerResourceTypeV2("__invalid__")},
		{name: "ResourceConnectionServiceAccountResourceTypeV2", values: []interface{}{RESOURCECONNECTIONSERVICEACCOUNTRESOURCETYPEV2_SERVICE_ACCOUNT}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionServiceAccountResourceTypeV2FromValue(string(v.(ResourceConnectionServiceAccountResourceTypeV2)))
		}, invalid: ResourceConnectionServiceAccountResourceTypeV2("__invalid__")},
		{name: "ResourceConnectionStatusV2", values: []interface{}{RESOURCECONNECTIONSTATUSV2_INACTIVE}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionStatusV2FromValue(string(v.(ResourceConnectionStatusV2)))
		}, invalid: ResourceConnectionStatusV2("__invalid__")},
		{name: "ResourceConnectionStsProtocolTypeV2", values: []interface{}{RESOURCECONNECTIONSTSPROTOCOLTYPEV2_STS}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionStsProtocolTypeV2FromValue(string(v.(ResourceConnectionStsProtocolTypeV2)))
		}, invalid: ResourceConnectionStsProtocolTypeV2("__invalid__")},
		{name: "ResourceConnectionVaultSecretResourceTypeV2", values: []interface{}{RESOURCECONNECTIONVAULTSECRETRESOURCETYPEV2_VAULT_SECRET}, fromValue: func(v interface{}) (interface{}, error) {
			return NewResourceConnectionVaultSecretResourceTypeV2FromValue(string(v.(ResourceConnectionVaultSecretResourceTypeV2)))
		}, invalid: ResourceConnectionVaultSecretResourceTypeV2("__invalid__")},
		{name: "ScopeCondition", values: []interface{}{SCOPECONDITION_INCLUDE_ONLY}, fromValue: func(v interface{}) (interface{}, error) {
			return NewScopeConditionFromValue(string(v.(ScopeCondition)))
		}, invalid: ScopeCondition("__invalid__")},
		{name: "SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType", values: []interface{}{SECURESAIWORKLOADPRINCIPALSV2COMPONENTSSCHEMASAGENTPUBLICKEYMODEREQUESTTYPE_JWKS_URI}, fromValue: func(v interface{}) (interface{}, error) {
			return NewSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestTypeFromValue(string(v.(SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType)))
		}, invalid: SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType("__invalid__")},
	})
}
