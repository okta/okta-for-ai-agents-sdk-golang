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
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Config_Proxy(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("This is proxy server end point"))
	})
	proxyServer := httptest.NewServer(mux)
	defer proxyServer.Close()
	configuration, err := NewConfiguration()
	require.NoError(t, err, "Creating a new config should not error")
	configuration.Debug = false
	proxyURL, err := url.Parse(proxyServer.URL)
	require.NoError(t, err, "Parse url should not error")
	password, _ := proxyURL.User.Password()
	hp := strings.Split(proxyURL.Host, ":")
	require.Equal(t, 2, len(hp), "Host should only host and port")
	intVar, err := strconv.Atoi(hp[1])
	require.NoError(t, err, "Convert string to int should not error")
	configuration.Okta.Client.Proxy.Host = hp[0]
	configuration.Okta.Client.Proxy.Port = int32(intVar)
	configuration.Okta.Client.Proxy.Username = proxyURL.User.Username()
	configuration.Okta.Client.Proxy.Password = password
	proxyClient := NewAPIClient(configuration)
	req, err := http.NewRequest(http.MethodGet, "http://example.com", nil)
	require.NoError(t, err, "Create new http request should not error")
	resp, err := proxyClient.callAPI(req)
	require.NoError(t, err, "Make http request should not error")
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "Read http response should not error")
	assert.Equal(t, "This is proxy server end point", string(b))
}

// proxyConfig returns a configuration that does not depend on okta.yaml or OKTA_* env vars.
func proxyConfig(t *testing.T, setters ...ConfigSetter) (*Configuration, error) {
	t.Helper()
	base := []ConfigSetter{
		WithOrgUrl("https://example.okta.com"), WithToken("token"),
		WithProxyHost(""), WithProxyPort(0),
		WithProxyUsername(""), WithProxyPassword(""),
		WithProxyScheme(""), WithProxyAllowInsecure(false),
		WithTestingDisableHttpsCheck(false),
	}
	return NewConfiguration(append(base, setters...)...)
}

func Test_Config_Proxy_DefaultSchemeIsHTTP(t *testing.T) {
	cfg, err := proxyConfig(t, WithProxyHost("proxy.local"), WithProxyPort(3128))
	require.NoError(t, err)
	assert.Equal(t, "http", cfg.Okta.Client.Proxy.Scheme)
}

func Test_Config_Proxy_InvalidScheme(t *testing.T) {
	_, err := proxyConfig(t, WithProxyHost("proxy.local"), WithProxyPort(3128), WithProxyScheme("ftp"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported proxy scheme")
}

func Test_Config_Proxy_CredentialsOverHTTPRejected(t *testing.T) {
	_, err := proxyConfig(t,
		WithProxyHost("proxy.local"), WithProxyPort(3128),
		WithProxyUsername("user"), WithProxyPassword("pass"),
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "proxy credentials would be sent unencrypted")
}

func Test_Config_Proxy_CredentialsOverHTTPAllowInsecure(t *testing.T) {
	_, err := proxyConfig(t,
		WithProxyHost("proxy.local"), WithProxyPort(3128),
		WithProxyUsername("user"), WithProxyPassword("pass"),
		WithProxyAllowInsecure(true),
	)
	require.NoError(t, err)
}

func Test_Config_Proxy_CredentialsOverHTTPS(t *testing.T) {
	_, err := proxyConfig(t,
		WithProxyHost("proxy.local"), WithProxyPort(3128), WithProxyScheme("HTTPS"),
		WithProxyUsername("user"), WithProxyPassword("pass"),
	)
	require.NoError(t, err)
}

func Test_Config_OrgURLRequiresHTTPS(t *testing.T) {
	_, err := NewConfiguration(WithOrgUrl("http://example.okta.com"), WithToken("token"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "must use https")

	_, err = NewConfiguration(WithOrgUrl("http://localhost:8080"), WithToken("token"), WithTestingDisableHttpsCheck(true))
	require.NoError(t, err)
}

func Test_Client_Proxy_HTTPSProxyWithCredentials(t *testing.T) {
	var gotAuth string
	proxyServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Proxy-Authorization")
		w.Write([]byte("via https proxy"))
	}))
	defer proxyServer.Close()
	proxyURL, err := url.Parse(proxyServer.URL)
	require.NoError(t, err)
	port, err := strconv.Atoi(proxyURL.Port())
	require.NoError(t, err)

	cfg, err := proxyConfig(t,
		WithProxyScheme("https"), WithProxyHost(proxyURL.Hostname()), WithProxyPort(int32(port)),
		WithProxyUsername("user"), WithProxyPassword("pass"),
		WithHttpClientPtr(proxyServer.Client()),
	)
	require.NoError(t, err)
	client := NewAPIClient(cfg)

	req, err := http.NewRequest(http.MethodGet, "http://example.com", nil)
	require.NoError(t, err)
	resp, err := client.callAPI(req)
	require.NoError(t, err)
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Equal(t, "via https proxy", string(b))
	assert.Equal(t, "Basic dXNlcjpwYXNz", gotAuth, "credentials should reach the proxy over TLS")
}

func Test_Client_Proxy_PreservesClientSettings(t *testing.T) {
	userClient := &http.Client{Timeout: 42 * time.Second, Transport: &http.Transport{MaxIdleConns: 7}}
	cfg, err := proxyConfig(t, WithProxyHost("proxy.local"), WithProxyPort(3128), WithHttpClientPtr(userClient))
	require.NoError(t, err)
	client := NewAPIClient(cfg)

	got := client.GetConfig().HTTPClient
	assert.Equal(t, 42*time.Second, got.Timeout)
	transport, ok := got.Transport.(*http.Transport)
	require.True(t, ok)
	assert.Equal(t, 7, transport.MaxIdleConns)
	require.NotNil(t, transport.Proxy)
	assert.Nil(t, userClient.Transport.(*http.Transport).Proxy, "caller's transport must not be mutated")
}

type wrappedTransport struct{ next http.RoundTripper }

func (w wrappedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return w.next.RoundTrip(r)
}

func Test_Client_Proxy_LeavesCustomTransportUntouched(t *testing.T) {
	custom := wrappedTransport{next: http.DefaultTransport}
	userClient := &http.Client{Transport: custom}
	cfg, err := proxyConfig(t, WithProxyHost("proxy.local"), WithProxyPort(3128), WithHttpClientPtr(userClient))
	require.NoError(t, err)
	client := NewAPIClient(cfg)
	// The client may be copied (e.g. to apply ConnectionTimeout), but the custom
	// transport must be passed through unchanged.
	assert.Equal(t, custom, client.GetConfig().HTTPClient.Transport)
}

// perHostProxy mimics environment-based proxy selection: requests to bypassHost go
// direct (like NO_PROXY), everything else uses proxyURL.
func perHostProxy(proxyURL, bypassHost string) func(*http.Request) (*url.URL, error) {
	u, _ := url.Parse(proxyURL)
	return func(r *http.Request) (*url.URL, error) {
		if r.URL.Hostname() == bypassHost {
			return nil, nil
		}
		return u, nil
	}
}

func Test_Client_Proxy_SelectedCredentialsOverHTTPRejected(t *testing.T) {
	var hits int
	proxyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer proxyServer.Close()
	selected := strings.Replace(proxyServer.URL, "http://", "http://user:pass@", 1)

	userClient := &http.Client{Transport: &http.Transport{Proxy: perHostProxy(selected, "")}}
	cfg, err := proxyConfig(t, WithHttpClientPtr(userClient))
	require.NoError(t, err, "no explicit proxy, so configuration is accepted")
	client := NewAPIClient(cfg)

	req, err := http.NewRequest(http.MethodGet, "https://example.okta.com/api/v1/users", nil)
	require.NoError(t, err)
	_, err = client.callAPI(req)
	require.Error(t, err)
	assert.ErrorIs(t, err, errInsecureProxyCredentials)
	assert.Equal(t, 0, hits, "nothing may be sent to the proxy")
}

func Test_Client_Proxy_SelectedCredentialsAllowInsecure(t *testing.T) {
	proxyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("via proxy"))
	}))
	defer proxyServer.Close()
	selected := strings.Replace(proxyServer.URL, "http://", "http://user:pass@", 1)

	userClient := &http.Client{Transport: &http.Transport{Proxy: perHostProxy(selected, "")}}
	cfg, err := proxyConfig(t, WithHttpClientPtr(userClient), WithProxyAllowInsecure(true))
	require.NoError(t, err)
	client := NewAPIClient(cfg)

	req, err := http.NewRequest(http.MethodGet, "http://example.com", nil)
	require.NoError(t, err)
	resp, err := client.callAPI(req)
	require.NoError(t, err)
	b, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "via proxy", string(b))
}

func Test_Client_Proxy_BypassedHostIsNotRejected(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("direct"))
	}))
	defer target.Close()
	targetURL, _ := url.Parse(target.URL)

	// Credentials on an http proxy, but this host is bypassed (NO_PROXY), so no
	// credentials are sent and the request must succeed.
	userClient := &http.Client{Transport: &http.Transport{Proxy: perHostProxy("http://user:pass@proxy.invalid:3128", targetURL.Hostname())}}
	cfg, err := proxyConfig(t, WithHttpClientPtr(userClient))
	require.NoError(t, err)
	client := NewAPIClient(cfg)

	req, err := http.NewRequest(http.MethodGet, target.URL, nil)
	require.NoError(t, err)
	resp, err := client.callAPI(req)
	require.NoError(t, err)
	b, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "direct", string(b))
}

func Test_Client_Proxy_SelectedProxyWithoutCredentialsAllowed(t *testing.T) {
	proxyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("via proxy"))
	}))
	defer proxyServer.Close()

	userClient := &http.Client{Transport: &http.Transport{Proxy: perHostProxy(proxyServer.URL, "")}}
	cfg, err := proxyConfig(t, WithHttpClientPtr(userClient))
	require.NoError(t, err)
	client := NewAPIClient(cfg)

	req, err := http.NewRequest(http.MethodGet, "http://example.com", nil)
	require.NoError(t, err)
	_, err = client.callAPI(req)
	require.NoError(t, err)
}

// Test_Client_Proxy_EnvironmentCredentials runs the real HTTPS_PROXY / NO_PROXY path in
// a subprocess, because net/http caches the proxy environment on first use.
func Test_Client_Proxy_EnvironmentCredentials(t *testing.T) {
	if os.Getenv("OKTA4AA_PROXY_ENV_CHILD") == "1" {
		cfg, err := proxyConfig(t)
		require.NoError(t, err)
		client := NewAPIClient(cfg)

		req, err := http.NewRequest(http.MethodGet, "https://example.okta.com/api/v1/users", nil)
		require.NoError(t, err)
		_, err = client.callAPI(req)
		assert.ErrorIs(t, err, errInsecureProxyCredentials, "HTTPS_PROXY credentials over http must be rejected")

		req, err = http.NewRequest(http.MethodGet, os.Getenv("OKTA4AA_DIRECT_URL"), nil)
		require.NoError(t, err)
		resp, err := client.callAPI(req)
		require.NoError(t, err, "NO_PROXY host must go direct")
		b, _ := io.ReadAll(resp.Body)
		assert.Equal(t, "direct", string(b))
		return
	}

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("direct"))
	}))
	defer target.Close()

	cmd := exec.Command(os.Args[0], "-test.run=^Test_Client_Proxy_EnvironmentCredentials$", "-test.count=1")
	cmd.Env = append(os.Environ(),
		"OKTA4AA_PROXY_ENV_CHILD=1",
		"OKTA4AA_DIRECT_URL="+target.URL,
		"HTTPS_PROXY=http://user:pass@proxy.invalid:3128",
		"HTTP_PROXY=http://user:pass@proxy.invalid:3128",
		"NO_PROXY=127.0.0.1,localhost",
	)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

// Test_Client_Proxy_UnvalidatedConfiguration covers configurations that never went
// through NewConfiguration validation: built directly, or modified afterwards.
func Test_Client_Proxy_UnvalidatedConfiguration(t *testing.T) {
	var hits int
	var gotAuth string
	proxyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		gotAuth = r.Header.Get("Proxy-Authorization")
	}))
	defer proxyServer.Close()
	proxyURL, err := url.Parse(proxyServer.URL)
	require.NoError(t, err)
	port, err := strconv.Atoi(proxyURL.Port())
	require.NoError(t, err)

	setProxy := func(c *Configuration, scheme string) {
		c.Okta.Client.Proxy.Host = proxyURL.Hostname()
		c.Okta.Client.Proxy.Port = int32(port)
		c.Okta.Client.Proxy.Scheme = scheme
		c.Okta.Client.Proxy.Username = "user"
		c.Okta.Client.Proxy.Password = "pass"
	}

	tests := map[string]func() *Configuration{
		"constructed directly": func() *Configuration {
			c := &Configuration{HTTPClient: &http.Client{}}
			setProxy(c, "")
			return c
		},
		"modified after NewConfiguration": func() *Configuration {
			c, err := proxyConfig(t)
			require.NoError(t, err)
			setProxy(c, "http")
			return c
		},
		"uppercase HTTPS scheme": func() *Configuration {
			c := &Configuration{HTTPClient: &http.Client{}}
			setProxy(c, "HTTPS")
			return c
		},
		"unsupported scheme": func() *Configuration {
			c := &Configuration{HTTPClient: &http.Client{}}
			setProxy(c, "socks5")
			return c
		},
	}
	for name, newConfig := range tests {
		t.Run(name, func(t *testing.T) {
			hits, gotAuth = 0, ""
			client := NewAPIClient(newConfig())
			req, err := http.NewRequest(http.MethodGet, "http://example.com", nil)
			require.NoError(t, err)
			_, err = client.callAPI(req)
			if name == "uppercase HTTPS scheme" {
				// Treated as https: the TLS handshake with this plaintext server fails,
				// so the credentials are never sent in the clear.
				require.Error(t, err)
			} else {
				assert.ErrorIs(t, err, errInsecureProxyCredentials)
			}
			assert.Empty(t, gotAuth, "credentials must not reach the proxy in cleartext")
			assert.Equal(t, 0, hits)
		})
	}
}

func Test_Client_Proxy_CustomDefaultTransport(t *testing.T) {
	original := http.DefaultTransport
	custom := wrappedTransport{next: original}
	http.DefaultTransport = custom
	defer func() { http.DefaultTransport = original }()

	for name, setters := range map[string][]ConfigSetter{
		"no proxy":       nil,
		"explicit proxy": {WithProxyHost("proxy.local"), WithProxyPort(3128)},
	} {
		t.Run(name, func(t *testing.T) {
			userClient := &http.Client{Timeout: 5 * time.Second}
			cfg, err := proxyConfig(t, append(setters, WithHttpClientPtr(userClient))...)
			require.NoError(t, err)

			var client *APIClient
			require.NotPanics(t, func() { client = NewAPIClient(cfg) })
			assert.Same(t, userClient, client.GetConfig().HTTPClient, "client with a custom default transport must be left unchanged")
			assert.Nil(t, userClient.Transport)
		})
	}
}
