/*
Copyright 2026 Okta, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package okta4aa

import (
	"context"
	"github.com/go-jose/go-jose/v4"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserAgent(t *testing.T) {
	configuration, err := NewConfiguration()
	require.NoError(t, err, "Creating a new config should not error")
	userAgent := "okta-for-ai-agents-sdk-golang/" + VERSION + " golang/" + runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH
	require.Equal(t, userAgent, configuration.UserAgent)
}

func TestUserAgentWithExtra(t *testing.T) {
	configuration, err := NewConfiguration(
		WithUserAgentExtra("extra/info"),
	)
	require.NoError(t, err, "Creating a new config should not error")
	userAgent := "okta-for-ai-agents-sdk-golang/" + VERSION + " golang/" + runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH + " extra/info"
	require.Equal(t, userAgent, configuration.UserAgent)
}

func TestConfigSetters(t *testing.T) {
	signer, err := createKeySigner(string(mustRSAPem(t)), "kid-1")
	require.NoError(t, err)
	cacheManager := NewNoOpCache()

	cfg, err := NewConfiguration(
		WithOrgUrl("https://example.okta.com"),
		WithToken("token"),
		WithCache(true),
		WithCacheManager(cacheManager),
		WithCacheTtl(11),
		WithCacheTti(12),
		WithRequestTimeout(13),
		WithRateLimitMaxRetries(4),
		WithRateLimitMaxBackOff(15),
		WithRateLimitPrevent(true),
		WithAuthorizationMode("PrivateKey"),
		WithClientId("client-id"),
		WithScopes([]string{"okta.users.read", "okta.apps.read"}),
		WithDebug(true),
		WithJWK(`{"keys":[]}`),
		WithEncryptionType("RSA"),
		WithPrivateKey("inline-key"),
		WithPrivateKeyId("kid-1"),
		WithPrivateKeySigner(signer),
		WithUserAgentExtra("extra/1.0"),
	)
	require.NoError(t, err)

	c := cfg.Okta.Client
	require.True(t, c.Cache.Enabled)
	require.Equal(t, cacheManager, cfg.CacheManager)
	require.Equal(t, int32(11), c.Cache.DefaultTtl)
	require.Equal(t, int32(12), c.Cache.DefaultTti)
	require.Equal(t, int64(13), c.RequestTimeout)
	require.Equal(t, int32(4), c.RateLimit.MaxRetries)
	require.Equal(t, int64(15), c.RateLimit.MaxBackoff)
	require.True(t, c.RateLimit.Enable)
	require.Equal(t, "PrivateKey", c.AuthorizationMode)
	require.Equal(t, "client-id", c.ClientId)
	require.Equal(t, []string{"okta.users.read", "okta.apps.read"}, c.Scopes)
	require.True(t, cfg.Debug)
	require.Equal(t, `{"keys":[]}`, c.JWK)
	require.Equal(t, "RSA", c.EncryptionType)
	require.Equal(t, "inline-key", c.PrivateKey)
	require.Equal(t, "kid-1", c.PrivateKeyId)
	require.Equal(t, jose.Signer(signer), cfg.PrivateKeySigner)
	require.Equal(t, "example.okta.com", cfg.Host)
	require.Equal(t, "https", cfg.Scheme)
	require.Contains(t, cfg.UserAgent, "extra/1.0")
	require.NotNil(t, cfg.Context.Value(ContextAPIKeys))
}

func TestWithPrivateKey_ReadsFromFile(t *testing.T) {
	keyPath := filepath.Join(t.TempDir(), "key.pem")
	require.NoError(t, os.WriteFile(keyPath, []byte("key-from-file"), 0o600))

	cfg := &Configuration{}
	WithPrivateKey(keyPath)(cfg)
	require.Equal(t, "key-from-file", cfg.Okta.Client.PrivateKey)

	// A directory is not a key file, so the value is used as the key itself.
	dir := t.TempDir()
	WithPrivateKey(dir)(cfg)
	require.Equal(t, dir, cfg.Okta.Client.PrivateKey)
}

func TestFileExists(t *testing.T) {
	f := filepath.Join(t.TempDir(), "f")
	require.NoError(t, os.WriteFile(f, nil, 0o600))
	require.True(t, fileExists(f))
	require.False(t, fileExists(filepath.Dir(f)))
	require.False(t, fileExists(filepath.Join(t.TempDir(), "missing")))
	require.False(t, fileExists(string(make([]byte, 5000))+"x"))
}

func TestReadConfigFromFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "okta.yaml")
	require.NoError(t, os.WriteFile(good, []byte("okta:\n  client:\n    orgUrl: https://file.okta.com\n    clientId: from-file\n"), 0o600))
	cfg, err := readConfigFromFile(good, Configuration{})
	require.NoError(t, err)
	require.Equal(t, "https://file.okta.com", cfg.Okta.Client.OrgUrl)
	require.Equal(t, "from-file", cfg.Okta.Client.ClientId)

	bad := filepath.Join(dir, "bad.yaml")
	require.NoError(t, os.WriteFile(bad, []byte("okta: [unclosed"), 0o600))
	_, err = readConfigFromFile(bad, Configuration{})
	require.Error(t, err)

	_, err = readConfigFromFile(filepath.Join(dir, "missing.yaml"), Configuration{})
	require.Error(t, err)
}

func TestReadConfigFromSystem_HomeFile(t *testing.T) {
	// user.Current() reads the account database, not $HOME, so the system file is only
	// exercised when the current home has no config; either way the result is non-nil.
	require.NotNil(t, readConfigFromSystem(Configuration{}))
}

func TestReadConfigFromEnvironment(t *testing.T) {
	t.Setenv("OKTA_CLIENT_CLIENTID", "from-env")
	cfg := readConfigFromEnvironment(Configuration{})
	require.Equal(t, "from-env", cfg.Okta.Client.ClientId)

	t.Setenv("OKTA_CLIENT_CACHE_DEFAULT_TTL", "not-a-number")
	require.NotNil(t, readConfigFromEnvironment(Configuration{}))
}

func TestNewConfiguration_InvalidOrgURL(t *testing.T) {
	_, err := NewConfiguration(WithOrgUrl("https://exa mple.com/%zz"), WithTestingDisableHttpsCheck(true))
	require.Error(t, err)
	_, err = NewConfiguration(WithOrgUrl("http://example.okta.com"))
	require.ErrorContains(t, err, "must use https")
}

func TestAddDefaultHeader(t *testing.T) {
	cfg := &Configuration{DefaultHeader: map[string]string{}}
	cfg.AddDefaultHeader("X-Test", "1")
	require.Equal(t, "1", cfg.DefaultHeader["X-Test"])
}

func testServers() ServerConfigurations {
	return ServerConfigurations{
		{
			URL: "https://{domain}/{region}",
			Variables: map[string]ServerVariable{
				"domain": {DefaultValue: "default.okta.com"},
				"region": {DefaultValue: "us", EnumValues: []string{"us", "eu"}},
			},
		},
		{URL: "https://second.okta.com"},
	}
}

func TestServerConfigurationsURL(t *testing.T) {
	sc := testServers()

	u, err := sc.URL(0, nil)
	require.NoError(t, err)
	require.Equal(t, "https://default.okta.com/us", u)

	u, err = sc.URL(0, map[string]string{"domain": "custom.okta.com", "region": "eu"})
	require.NoError(t, err)
	require.Equal(t, "https://custom.okta.com/eu", u)

	_, err = sc.URL(0, map[string]string{"region": "apac"})
	require.ErrorContains(t, err, "invalid value apac")

	_, err = sc.URL(5, nil)
	require.ErrorContains(t, err, "out of range")
	_, err = sc.URL(-1, nil)
	require.Error(t, err)

	cfg := &Configuration{Servers: sc}
	u, err = cfg.ServerURL(1, nil)
	require.NoError(t, err)
	require.Equal(t, "https://second.okta.com", u)
}

func TestServerURLWithContext(t *testing.T) {
	cfg := &Configuration{
		Servers:          testServers(),
		OperationServers: map[string]ServerConfigurations{"Op": {{URL: "https://op.okta.com"}}},
	}

	//nolint:staticcheck // a nil context is a documented input.
	u, err := cfg.ServerURLWithContext(nil, "Other")
	require.NoError(t, err)
	require.Equal(t, "https://default.okta.com/us", u)

	u, err = cfg.ServerURLWithContext(context.Background(), "Op")
	require.NoError(t, err)
	require.Equal(t, "https://op.okta.com", u)

	ctx := context.WithValue(context.Background(), ContextServerIndex, 1)
	u, err = cfg.ServerURLWithContext(ctx, "Other")
	require.NoError(t, err)
	require.Equal(t, "https://second.okta.com", u)

	ctx = context.WithValue(context.Background(), ContextOperationServerIndices, map[string]int{"Other": 1})
	u, err = cfg.ServerURLWithContext(ctx, "Other")
	require.NoError(t, err)
	require.Equal(t, "https://second.okta.com", u)

	// An operation missing from the index map falls back to the global index.
	ctx = context.WithValue(context.Background(), ContextOperationServerIndices, map[string]int{"Op": 0})
	u, err = cfg.ServerURLWithContext(ctx, "Other")
	require.NoError(t, err)
	require.Equal(t, "https://default.okta.com/us", u)

	ctx = context.WithValue(context.Background(), ContextServerVariables, map[string]string{"region": "eu"})
	u, err = cfg.ServerURLWithContext(ctx, "Other")
	require.NoError(t, err)
	require.Equal(t, "https://default.okta.com/eu", u)

	ctx = context.WithValue(context.Background(), ContextOperationServerVariables,
		map[string]map[string]string{"Other": {"domain": "op-vars.okta.com"}})
	u, err = cfg.ServerURLWithContext(ctx, "Other")
	require.NoError(t, err)
	require.Equal(t, "https://op-vars.okta.com/us", u)

	ctx = context.WithValue(context.Background(), ContextOperationServerVariables,
		map[string]map[string]string{"Op": {"domain": "x"}})
	u, err = cfg.ServerURLWithContext(ctx, "Other")
	require.NoError(t, err)
	require.Equal(t, "https://default.okta.com/us", u)

	for name, ctx := range map[string]context.Context{
		"server index":             context.WithValue(context.Background(), ContextServerIndex, "1"),
		"operation server indices": context.WithValue(context.Background(), ContextOperationServerIndices, map[string]string{}),
		"server variables":         context.WithValue(context.Background(), ContextServerVariables, map[string]int{}),
		"operation variables":      context.WithValue(context.Background(), ContextOperationServerVariables, map[string]string{}),
	} {
		_, err := cfg.ServerURLWithContext(ctx, "Other")
		require.Error(t, err, name)
	}
}

func TestContextKeyString(t *testing.T) {
	require.Equal(t, "auth token", ContextOAuth2.String())
	require.Equal(t, "auth serverIndex", ContextServerIndex.String())
}
