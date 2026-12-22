[<img src="https://cdn.brandfolder.io/2VK5Y09C/at/bb3mqsj5ssrgxtc5fbvtx/Logo-H_Developer-blue.svg" align="right" width="384px"/>](https://developer.okta.com/)
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Support](https://img.shields.io/badge/support-Developer%20Forum-blue.svg)][devforum]
[![API Reference](https://img.shields.io/badge/docs-reference-lightgrey.svg)][sdkapiref]

# Okta for AI Agents SDK for Go

* [Release status](#release-status)
* [Need help?](#need-help)
* [Getting started](#getting-started)
* [Usage guide](#usage-guide)
* [Configuration reference](#configuration-reference)
* [Building the SDK](#building-the-sdk)
* [Contributing](#contributing)
* [License](#license)

This repository contains the Okta for AI Agents SDK for Go. You can use this
SDK in your server-side code to register, manage, and secure AI agents and
their connections to resources in your Okta org, including:

* Register and manage AI agents, their credentials, owners, and schemas
* Manage AI agent providers and delegation links
* Register MCP, A2A, and API servers as resource servers
* Manage agent gateways, resource connections, and resource server client authentication settings

## Release status

This library uses semantic versioning and follows Okta's [library version
policy](https://developer.okta.com/code/library-versions/).

| Version | Status                     |
| ------- | -------------------------- |
| 1.x     | :heavy_check_mark: Release |

The latest release can always be found on the [releases page][github-releases].
See the [CHANGELOG](CHANGELOG.md) for the changes in each release.

## Need help?

If you run into problems using the SDK, you can:

* Ask questions on the [Okta Developer Forums][devforum]
* Post [issues][github-issues] here on GitHub (for code errors)

To report a security vulnerability, see [SECURITY.md](.github/SECURITY.md).

## Getting started

The SDK is compatible with Go 1.24 and later, and must be installed with
[Go Modules](https://go.dev/blog/using-go-modules).

### Install current release

To install the SDK in your project:

- Create a module file by running `go mod init`. You can skip this step if you already use Go Modules.
- Run `go get github.com/okta/okta-for-ai-agents-sdk-golang@latest`. This adds the SDK to your `go.mod` file.
- Import the package in your project:

```go
import "github.com/okta/okta-for-ai-agents-sdk-golang/okta4aa"
```

### You'll also need

* An Okta account, called an _organization_ (sign up for a free [developer
  organization](https://developer.okta.com/signup) if you need one)
* An [API token](https://developer.okta.com/docs/guides/create-an-api-token/main/),
  or an OAuth 2.0 service application granted the `okta.aiAgents.*` and
  `okta.resourceServers.*` scopes your code needs

### Initialize a client

Construct a client by passing it your Okta domain and API token:

```go
package main

import (
	"fmt"

	"github.com/okta/okta-for-ai-agents-sdk-golang/okta4aa"
)

func main() {
	config, err := okta4aa.NewConfiguration(
		okta4aa.WithOrgUrl("https://{yourOktaDomain}"),
		okta4aa.WithToken("{apiToken}"),
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	client := okta4aa.NewAPIClient(config)
	_ = client
}
```

Hard-coding the Okta domain and API token works for quick tests, but for real
projects use a more secure way of storing these values (such as environment
variables). The SDK supports several configuration sources, covered in the
[configuration reference](#configuration-reference).

#### OAuth 2.0

To use OAuth 2.0 with a service application and a private key instead of an
API token:

```go
config, err := okta4aa.NewConfiguration(
	okta4aa.WithOrgUrl("https://{yourOktaDomain}"),
	okta4aa.WithAuthorizationMode("PrivateKey"),
	okta4aa.WithClientId("{clientId}"),
	okta4aa.WithScopes([]string{"okta.aiAgents.read", "okta.aiAgents.manage"}),
	okta4aa.WithPrivateKey("{PEM-encoded private key}"),
	okta4aa.WithPrivateKeyId("{kid}"), // needed if the app has more than one JWK registered
)
```

Supported authorization modes are `SSWS` (API token, the default), `Bearer`,
`PrivateKey`, `JWT`, and `JWK`.

## Usage guide

Once you initialize a `client`, you can call methods to make requests to the
Okta for AI Agents API. Methods are grouped by API on the client:

| Client field | API |
|---|---|
| `client.AgentRegistrationV2API` | AI agents |
| `client.AgentPublicKeyV2API` | AI agent public keys |
| `client.AgentSchemaV2API` | AI agent schemas |
| `client.AgentProvidersV2API` | AI agent providers |
| `client.DelegationLinksV2API` | Delegation links |
| `client.AgentGatewayRegistrationV2API` | Agent gateways |
| `client.AgentGatewayServerResourceAPI` | Agent gateway server resources |
| `client.MCPServerRegistrationV2API` | MCP servers |
| `client.A2AServerRegistrationV2API` | A2A servers |
| `client.ApiServerRegistrationV2API` | API servers |
| `client.ResourceConnectionsV2API` | Resource connections |
| `client.ResourceServerClientAuthSettingsV2API` | Resource server client authentication settings |
| `client.ResourceServerOperationsAPI` | Resource server operations |

Each operation returns a request builder. Set optional parameters on the
builder, then call `Execute()`. For the full list of operations and models,
see the [API reference](okta4aa/README.md).

### List AI agents

```go
ctx := context.Background()
agents, _, err := client.AgentRegistrationV2API.ListAIAgentsV2(ctx).Limit(20).Execute()
if err != nil {
	fmt.Printf("Error: %v\n", err)
	return
}
for _, agent := range agents.GetData() {
	profile := agent.GetProfile()
	fmt.Println(agent.GetId(), profile.GetName(), agent.GetStatus())
}
```

### Get an AI agent

```go
agent, _, err := client.AgentRegistrationV2API.GetAIAgentV2(ctx, "{agentId}").Execute()
```

### Activate or deactivate an AI agent

```go
_, err := client.AgentRegistrationV2API.ActivateAIAgentV2(ctx, "{agentId}").Execute()
_, err = client.AgentRegistrationV2API.DeactivateAIAgentV2(ctx, "{agentId}").Execute()
```

### Delete an AI agent

```go
_, err := client.AgentRegistrationV2API.DeleteAIAgentV2(ctx, "{agentId}").Execute()
```

### Pointer helpers

Model fields are pointers. The package provides helpers to get pointers to
basic values: `PtrBool`, `PtrInt`, `PtrInt32`, `PtrInt64`, `PtrFloat32`,
`PtrFloat64`, `PtrString`, and `PtrTime`.

## Configuration reference

The SDK looks for configuration in the following sources:

1. An `okta.yaml` file in a `.okta` folder in the current user's home directory
   (`~/.okta/okta.yaml` or `%userprofile%\.okta\okta.yaml`)
2. A `.okta.yaml` file in the application or project's root directory
3. Environment variables
4. Configuration passed to `NewConfiguration` (see
   [Getting started](#getting-started))

Higher numbers win. Configuration passed to `NewConfiguration` overrides
environment variables, which override `okta.yaml`, and so on.

### YAML configuration

With an API token:

```yaml
okta:
  client:
    orgUrl: "https://{yourOktaDomain}"
    token: "{apiToken}"
    connectionTimeout: 30 # seconds
    requestTimeout: 0 # seconds
    rateLimit:
      maxRetries: 2
    proxy:
      scheme: "https"
      host: null
      port: null
      username: null
      password: null
```

With OAuth 2.0:

```yaml
okta:
  client:
    orgUrl: "https://{yourOktaDomain}"
    authorizationMode: "PrivateKey"
    clientId: "{yourClientId}"
    scopes:
      - okta.aiAgents.read
      - okta.aiAgents.manage
    privateKey: |
        -----BEGIN PRIVATE KEY-----
        ...
        -----END PRIVATE KEY-----
    privateKeyId: "{kid}"
```

### Environment variables

| Environment variable | Setting |
|---|---|
| `OKTA_CLIENT_ORGURL` | Okta org URL |
| `OKTA_CLIENT_TOKEN` | API token |
| `OKTA_CLIENT_AUTHORIZATIONMODE` | `SSWS`, `Bearer`, `PrivateKey`, `JWT`, or `JWK` |
| `OKTA_CLIENT_CLIENTID` | OAuth 2.0 client ID |
| `OKTA_CLIENT_SCOPES` | OAuth 2.0 scopes |
| `OKTA_CLIENT_PRIVATEKEY` | Private key |
| `OKTA_CLIENT_PRIVATEKEYID` | Private key ID (`kid`) |
| `OKTA_CLIENT_JWK` | JWK |
| `OKTA_CLIENT_ENCRYPTION_TYPE` | JWK encryption type |
| `OKTA_CLIENT_CONNECTION_TIMEOUT` | HTTP connection timeout, in seconds |
| `OKTA_CLIENT_REQUEST_TIMEOUT` | HTTP request timeout, in seconds |
| `OKTA_CLIENT_RATE_LIMIT_MAX_RETRIES` | Maximum retries when rate limited |
| `OKTA_CLIENT_RATE_LIMIT_MAX_BACKOFF` | Maximum backoff, in seconds |
| `OKTA_CLIENT_RATE_LIMIT_ENABLE` | Proactively wait to avoid rate limits |
| `OKTA_CLIENT_CACHE_ENABLED` | Enable the in-memory request cache |
| `OKTA_CLIENT_CACHE_DEFAULT_TTL` | Cache time to live, in seconds |
| `OKTA_CLIENT_CACHE_DEFAULT_TTI` | Cache cleanup interval, in seconds |
| `OKTA_CLIENT_PROXY_SCHEME` | Proxy protocol: `http` (default) or `https` |
| `OKTA_CLIENT_PROXY_HOST` | Proxy host |
| `OKTA_CLIENT_PROXY_PORT` | Proxy port |
| `OKTA_CLIENT_PROXY_USERNAME` | Proxy username |
| `OKTA_CLIENT_PROXY_PASSWORD` | Proxy password |
| `OKTA_CLIENT_PROXY_ALLOW_INSECURE` | Allow proxy credentials over an unencrypted `http` proxy connection |
| `OKTA_TESTING_DISABLE_HTTPS_CHECK` | Allow a non-`https` org URL (local testing only) |

### Configuration setters

| Function | Description |
|---|---|
| `WithOrgUrl(url string)` | Okta org URL. Must use `https`. |
| `WithToken(token string)` | Okta API token |
| `WithAuthorizationMode(mode string)` | `SSWS`, `Bearer`, `PrivateKey`, `JWT`, or `JWK` |
| `WithClientId(clientId string)` | OAuth 2.0 client ID |
| `WithScopes(scopes []string)` | OAuth 2.0 scopes |
| `WithPrivateKey(privateKey string)` | Private key value |
| `WithPrivateKeyId(privateKeyId string)` | Private key ID (`kid`) |
| `WithPrivateKeySigner(signer jose.Signer)` | Custom signer implementing `jose.Signer` |
| `WithJWK(jwk string)` | JWK value |
| `WithEncryptionType(etype string)` | JWK encryption type |
| `WithConnectionTimeout(i int64)` | HTTP connection timeout, in seconds |
| `WithRequestTimeout(i int64)` | HTTP request timeout, in seconds |
| `WithRateLimitMaxRetries(i int32)` | Number of retries when rate limited |
| `WithRateLimitMaxBackOff(i int64)` | Maximum time to wait between retries, in seconds |
| `WithRateLimitPrevent(enable bool)` | Proactively wait to avoid rate limits |
| `WithCache(cache bool)` | Use the in-memory request cache |
| `WithCacheManager(cacheManager Cache)` | Custom cache implementing the `Cache` interface |
| `WithCacheTtl(i int32)` | Cache time to live, in seconds |
| `WithCacheTti(i int32)` | Cache cleanup interval, in seconds |
| `WithProxyScheme(scheme string)` | Proxy protocol: `http` (default) or `https` |
| `WithProxyHost(host string)` | Proxy host |
| `WithProxyPort(i int32)` | Proxy port |
| `WithProxyUsername(username string)` | Proxy username |
| `WithProxyPassword(pass string)` | Proxy password |
| `WithProxyAllowInsecure(allow bool)` | Allow proxy credentials over an unencrypted `http` proxy connection |
| `WithHttpClientPtr(httpClient *http.Client)` | Custom `net/http` client |
| `WithUserAgentExtra(userAgent string)` | Append information to the HTTP `User-Agent` |
| `WithDebug(debug bool)` | Log requests and responses, with credentials redacted |
| `WithTestingDisableHttpsCheck(disable bool)` | Allow a non-`https` org URL (local testing only) |

### Proxy

To use a proxy, set the `HTTP_PROXY` / `HTTPS_PROXY` environment variables or
configure it explicitly. If both are set, the explicit configuration wins.

```go
config, err := okta4aa.NewConfiguration(
	okta4aa.WithOrgUrl("https://{yourOktaDomain}"),
	okta4aa.WithToken("{apiToken}"),
	okta4aa.WithProxyScheme("https"),
	okta4aa.WithProxyHost("proxy.example.com"),
	okta4aa.WithProxyPort(3128),
	okta4aa.WithProxyUsername("user"),
	okta4aa.WithProxyPassword("pass"),
)
```

* The SDK rejects proxy credentials over an `http` proxy connection unless
  `WithProxyAllowInsecure(true)` is set. Use `WithProxyScheme("https")` to
  protect them in transit. The same rule applies to a proxy selected from
  `HTTP_PROXY` / `HTTPS_PROXY`. Hosts matched by `NO_PROXY` are not affected.
* The proxy is applied by cloning the `*http.Transport` of the configured HTTP
  client, so its TLS, timeout, and pooling settings are preserved. If you supply
  a custom `RoundTripper`, the SDK leaves it unchanged and you must configure
  the proxy on your own transport.

### Default configuration

| Setting | Default |
|---|---|
| Authorization mode | `SSWS` |
| Connection timeout | 30 seconds |
| Rate limit max retries | 2 |
| Proxy scheme | `http` |
| HTTPS check on org URL | Enabled |

## Building the SDK

Most of the SDK in `okta4aa/` is generated from the OpenAPI spec in
`.generator/okta-for-ai-agents-spec.yaml` using [OpenAPI
Generator](https://openapi-generator.tech) and the templates in
`.generator/templates/`. Don't edit generated files directly; change the
templates or the spec and regenerate.

```sh
make generate   # regenerate the SDK from the spec
make test       # run the tests
```

Run `make help` for the full list of targets.

## Contributing

We're happy to accept contributions and PRs! Please see the [contribution
guide](CONTRIBUTING.md) to understand how to structure a contribution. External
contributors must sign the [Okta Contributor License
Agreement](https://developer.okta.com/cla/) before their contribution can be
merged. All participants are expected to follow our [Code of
Conduct](CODE_OF_CONDUCT.md).

## License

Copyright 2026 Okta, Inc.

Licensed under the [Apache License, Version 2.0](LICENSE). See
[NOTICE](NOTICE.md) for third-party dependency notices.

[devforum]: https://devforum.okta.com/
[sdkapiref]: https://pkg.go.dev/github.com/okta/okta-for-ai-agents-sdk-golang/okta4aa
[github-issues]: https://github.com/okta/okta-for-ai-agents-sdk-golang/issues
[github-releases]: https://github.com/okta/okta-for-ai-agents-sdk-golang/releases
