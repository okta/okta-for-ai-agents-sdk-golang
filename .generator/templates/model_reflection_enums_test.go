package okta4aa

import "reflect"

// Generated alongside model_reflection_test.go: a sample member and the Nullable constructor for
// every enum type, used by sampleValue and runEnumTests.

var enumSamples = map[reflect.Type]reflect.Value{
	reflect.TypeOf(AIAgentProviderStage("")):                                                        reflect.ValueOf(AIAGENTPROVIDERSTAGE_NEWLY_IMPORTED),
	reflect.TypeOf(AIAgentProviderStatus("")):                                                       reflect.ValueOf(AIAGENTPROVIDERSTATUS_REAUTHENTICATE),
	reflect.TypeOf(AIAgentStagingAttributeDifferenceStatus("")):                                     reflect.ValueOf(AIAGENTSTAGINGATTRIBUTEDIFFERENCESTATUS_OVERWRITING),
	reflect.TypeOf(AIAgentStagingType("")):                                                          reflect.ValueOf(AIAGENTSTAGINGTYPE_DUPLICATE),
	reflect.TypeOf(ApiServerStatusV2("")):                                                           reflect.ValueOf(APISERVERSTATUSV2_INACTIVE),
	reflect.TypeOf(AuthorizationServerProtocolV2("")):                                               reflect.ValueOf(AUTHORIZATIONSERVERPROTOCOLV2_IDENTITY_ASSERTION),
	reflect.TypeOf(AuthorizationServerStatusV2("")):                                                 reflect.ValueOf(AUTHORIZATIONSERVERSTATUSV2_INACTIVE),
	reflect.TypeOf(AuthorizationServerTypeV2("")):                                                   reflect.ValueOf(AUTHORIZATIONSERVERTYPEV2_DISCOVERABLE),
	reflect.TypeOf(ClientAuthSettingsCredentialTypeV2("")):                                          reflect.ValueOf(CLIENTAUTHSETTINGSCREDENTIALTYPEV2_CLIENT_SECRET),
	reflect.TypeOf(ClientAuthSettingsGrantTypeV2("")):                                               reflect.ValueOf(CLIENTAUTHSETTINGSGRANTTYPEV2_URN_IETF_PARAMS_OAUTH_GRANT_TYPE_JWT_BEARER),
	reflect.TypeOf(ClientAuthSettingsProtocol("")):                                                  reflect.ValueOf(CLIENTAUTHSETTINGSPROTOCOL_OAUTH2),
	reflect.TypeOf(ClientAuthSettingsPurposeV2("")):                                                 reflect.ValueOf(CLIENTAUTHSETTINGSPURPOSEV2_AGENT_IMPORT),
	reflect.TypeOf(ClientAuthSettingsRegistrationMethod("")):                                        reflect.ValueOf(CLIENTAUTHSETTINGSREGISTRATIONMETHOD_STATIC),
	reflect.TypeOf(DelegationLinkTokenTypeV2("")):                                                   reflect.ValueOf(DELEGATIONLINKTOKENTYPEV2_SAML_ASSERTION),
	reflect.TypeOf(HttpMethod("")):                                                                  reflect.ValueOf(HTTPMETHOD_DELETE),
	reflect.TypeOf(MCPServerStatusV2("")):                                                           reflect.ValueOf(MCPSERVERSTATUSV2_INACTIVE),
	reflect.TypeOf(OktaAuthorizationServerApplicationTypeV2("")):                                    reflect.ValueOf(OKTAAUTHORIZATIONSERVERAPPLICATIONTYPEV2_SERVICE),
	reflect.TypeOf(OktaAuthorizationServerGrantTypeV2("")):                                          reflect.ValueOf(OKTAAUTHORIZATIONSERVERGRANTTYPEV2_URN_IETF_PARAMS_OAUTH_GRANT_TYPE_TOKEN_EXCHANGE),
	reflect.TypeOf(PatchAIAgentProviderStage("")):                                                   reflect.ValueOf(PATCHAIAGENTPROVIDERSTAGE_NEWLY_IMPORTED),
	reflect.TypeOf(ResourceConnectionA2aServerResourceTypeV2("")):                                   reflect.ValueOf(RESOURCECONNECTIONA2ASERVERRESOURCETYPEV2_A2_A_SERVER),
	reflect.TypeOf(ResourceConnectionActorTypeV2("")):                                               reflect.ValueOf(RESOURCECONNECTIONACTORTYPEV2_VIRTUAL_MCP_SERVER),
	reflect.TypeOf(ResourceConnectionApiServerResourceTypeV2("")):                                   reflect.ValueOf(RESOURCECONNECTIONAPISERVERRESOURCETYPEV2_API_SERVER),
	reflect.TypeOf(ResourceConnectionCredentialTypeV2("")):                                          reflect.ValueOf(RESOURCECONNECTIONCREDENTIALTYPEV2_ACCESS_TOKEN),
	reflect.TypeOf(ResourceConnectionIdentityAssertionProtocolTypeV2("")):                           reflect.ValueOf(RESOURCECONNECTIONIDENTITYASSERTIONPROTOCOLTYPEV2_IDENTITY_ASSERTION),
	reflect.TypeOf(ResourceConnectionMcpServerResourceTypeV2("")):                                   reflect.ValueOf(RESOURCECONNECTIONMCPSERVERRESOURCETYPEV2_MCP_SERVER),
	reflect.TypeOf(ResourceConnectionServiceAccountResourceTypeV2("")):                              reflect.ValueOf(RESOURCECONNECTIONSERVICEACCOUNTRESOURCETYPEV2_SERVICE_ACCOUNT),
	reflect.TypeOf(ResourceConnectionStatusV2("")):                                                  reflect.ValueOf(RESOURCECONNECTIONSTATUSV2_INACTIVE),
	reflect.TypeOf(ResourceConnectionStsProtocolTypeV2("")):                                         reflect.ValueOf(RESOURCECONNECTIONSTSPROTOCOLTYPEV2_STS),
	reflect.TypeOf(ResourceConnectionVaultSecretResourceTypeV2("")):                                 reflect.ValueOf(RESOURCECONNECTIONVAULTSECRETRESOURCETYPEV2_VAULT_SECRET),
	reflect.TypeOf(ScopeCondition("")):                                                              reflect.ValueOf(SCOPECONDITION_INCLUDE_ONLY),
	reflect.TypeOf(SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType("")): reflect.ValueOf(SECURESAIWORKLOADPRINCIPALSV2COMPONENTSSCHEMASAGENTPUBLICKEYMODEREQUESTTYPE_JWKS_URI),
}

var nullableEnumCtors = map[string]func(interface{}) interface{}{
	"AIAgentProviderStage":  func(v interface{}) interface{} { return NewNullableAIAgentProviderStage(v.(*AIAgentProviderStage)) },
	"AIAgentProviderStatus": func(v interface{}) interface{} { return NewNullableAIAgentProviderStatus(v.(*AIAgentProviderStatus)) },
	"AIAgentStagingAttributeDifferenceStatus": func(v interface{}) interface{} {
		return NewNullableAIAgentStagingAttributeDifferenceStatus(v.(*AIAgentStagingAttributeDifferenceStatus))
	},
	"AIAgentStagingType": func(v interface{}) interface{} { return NewNullableAIAgentStagingType(v.(*AIAgentStagingType)) },
	"ApiServerStatusV2":  func(v interface{}) interface{} { return NewNullableApiServerStatusV2(v.(*ApiServerStatusV2)) },
	"AuthorizationServerProtocolV2": func(v interface{}) interface{} {
		return NewNullableAuthorizationServerProtocolV2(v.(*AuthorizationServerProtocolV2))
	},
	"AuthorizationServerStatusV2": func(v interface{}) interface{} {
		return NewNullableAuthorizationServerStatusV2(v.(*AuthorizationServerStatusV2))
	},
	"AuthorizationServerTypeV2": func(v interface{}) interface{} {
		return NewNullableAuthorizationServerTypeV2(v.(*AuthorizationServerTypeV2))
	},
	"ClientAuthSettingsCredentialTypeV2": func(v interface{}) interface{} {
		return NewNullableClientAuthSettingsCredentialTypeV2(v.(*ClientAuthSettingsCredentialTypeV2))
	},
	"ClientAuthSettingsGrantTypeV2": func(v interface{}) interface{} {
		return NewNullableClientAuthSettingsGrantTypeV2(v.(*ClientAuthSettingsGrantTypeV2))
	},
	"ClientAuthSettingsProtocol": func(v interface{}) interface{} {
		return NewNullableClientAuthSettingsProtocol(v.(*ClientAuthSettingsProtocol))
	},
	"ClientAuthSettingsPurposeV2": func(v interface{}) interface{} {
		return NewNullableClientAuthSettingsPurposeV2(v.(*ClientAuthSettingsPurposeV2))
	},
	"ClientAuthSettingsRegistrationMethod": func(v interface{}) interface{} {
		return NewNullableClientAuthSettingsRegistrationMethod(v.(*ClientAuthSettingsRegistrationMethod))
	},
	"DelegationLinkTokenTypeV2": func(v interface{}) interface{} {
		return NewNullableDelegationLinkTokenTypeV2(v.(*DelegationLinkTokenTypeV2))
	},
	"HttpMethod":        func(v interface{}) interface{} { return NewNullableHttpMethod(v.(*HttpMethod)) },
	"MCPServerStatusV2": func(v interface{}) interface{} { return NewNullableMCPServerStatusV2(v.(*MCPServerStatusV2)) },
	"OktaAuthorizationServerApplicationTypeV2": func(v interface{}) interface{} {
		return NewNullableOktaAuthorizationServerApplicationTypeV2(v.(*OktaAuthorizationServerApplicationTypeV2))
	},
	"OktaAuthorizationServerGrantTypeV2": func(v interface{}) interface{} {
		return NewNullableOktaAuthorizationServerGrantTypeV2(v.(*OktaAuthorizationServerGrantTypeV2))
	},
	"PatchAIAgentProviderStage": func(v interface{}) interface{} {
		return NewNullablePatchAIAgentProviderStage(v.(*PatchAIAgentProviderStage))
	},
	"ResourceConnectionA2aServerResourceTypeV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionA2aServerResourceTypeV2(v.(*ResourceConnectionA2aServerResourceTypeV2))
	},
	"ResourceConnectionActorTypeV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionActorTypeV2(v.(*ResourceConnectionActorTypeV2))
	},
	"ResourceConnectionApiServerResourceTypeV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionApiServerResourceTypeV2(v.(*ResourceConnectionApiServerResourceTypeV2))
	},
	"ResourceConnectionCredentialTypeV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionCredentialTypeV2(v.(*ResourceConnectionCredentialTypeV2))
	},
	"ResourceConnectionIdentityAssertionProtocolTypeV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionIdentityAssertionProtocolTypeV2(v.(*ResourceConnectionIdentityAssertionProtocolTypeV2))
	},
	"ResourceConnectionMcpServerResourceTypeV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionMcpServerResourceTypeV2(v.(*ResourceConnectionMcpServerResourceTypeV2))
	},
	"ResourceConnectionServiceAccountResourceTypeV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionServiceAccountResourceTypeV2(v.(*ResourceConnectionServiceAccountResourceTypeV2))
	},
	"ResourceConnectionStatusV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionStatusV2(v.(*ResourceConnectionStatusV2))
	},
	"ResourceConnectionStsProtocolTypeV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionStsProtocolTypeV2(v.(*ResourceConnectionStsProtocolTypeV2))
	},
	"ResourceConnectionVaultSecretResourceTypeV2": func(v interface{}) interface{} {
		return NewNullableResourceConnectionVaultSecretResourceTypeV2(v.(*ResourceConnectionVaultSecretResourceTypeV2))
	},
	"ScopeCondition": func(v interface{}) interface{} { return NewNullableScopeCondition(v.(*ScopeCondition)) },
	"SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType": func(v interface{}) interface{} {
		return NewNullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType(v.(*SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType))
	},
}

func enumSample(t reflect.Type) (reflect.Value, bool) {
	v, ok := enumSamples[t]
	return v, ok
}
