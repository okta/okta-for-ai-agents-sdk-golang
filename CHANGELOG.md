# Changelog
All notable changes to this project will be documented in this file.

## v1.0.0

- Initial release of the SDK for managing the Okta for AI Agents API. Thanks [@aditya-okta](https://github.com/aditya-okta).
- Proxy connections can use `http` or `https` (`Proxy.Scheme`, `WithProxyScheme`, `OKTA_CLIENT_PROXY_SCHEME`).
- Proxy credentials are never sent over an unencrypted `http` proxy connection, whether the proxy is configured explicitly or selected from `HTTP_PROXY` / `HTTPS_PROXY`, unless `Proxy.AllowInsecure` (`WithProxyAllowInsecure`, `OKTA_CLIENT_PROXY_ALLOW_INSECURE`) is set.
- The org URL must use `https`. `Okta.Testing.DisableHttpsCheck` bypasses this check for local testing.
