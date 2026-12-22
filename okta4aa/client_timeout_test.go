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
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewConfiguration_DefaultConnectionTimeout(t *testing.T) {
	t.Setenv("OKTA_CLIENT_CONNECTION_TIMEOUT", "")
	cfg, err := NewConfiguration(WithOrgUrl("https://example.okta.com"), WithToken("token"))
	require.NoError(t, err)
	assert.Equal(t, DefaultConnectionTimeout, cfg.Okta.Client.ConnectionTimeout)
}

func TestNewAPIClient_AppliesConnectionTimeout(t *testing.T) {
	cfg, err := NewConfiguration(WithOrgUrl("https://example.okta.com"), WithToken("token"), WithConnectionTimeout(7))
	require.NoError(t, err)

	NewAPIClient(cfg)

	assert.Equal(t, 7*time.Second, cfg.HTTPClient.Timeout)
	assert.Zero(t, http.DefaultClient.Timeout, "http.DefaultClient must not be modified")
}

func TestNewAPIClient_KeepsCallerTimeout(t *testing.T) {
	userClient := &http.Client{Timeout: 42 * time.Second}
	cfg, err := NewConfiguration(WithOrgUrl("https://example.okta.com"), WithToken("token"), WithHttpClientPtr(userClient), WithConnectionTimeout(7))
	require.NoError(t, err)

	NewAPIClient(cfg)

	assert.Equal(t, 42*time.Second, cfg.HTTPClient.Timeout)
}

func TestNewAPIClient_ZeroConnectionTimeoutDisablesDefault(t *testing.T) {
	userClient := &http.Client{}
	cfg, err := NewConfiguration(WithOrgUrl("https://example.okta.com"), WithToken("token"), WithHttpClientPtr(userClient), WithConnectionTimeout(0))
	require.NoError(t, err)

	NewAPIClient(cfg)

	assert.Zero(t, cfg.HTTPClient.Timeout)
	assert.Zero(t, userClient.Timeout, "caller's client must not be modified")
}

func TestDoWithRetries_StalledServerTimesOut(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	defer close(release)

	cfg := &Configuration{HTTPClient: &http.Client{}, Scheme: "http"}
	cfg.Okta.Client.AuthorizationMode = "SSWS"
	cfg.Okta.Client.ConnectionTimeout = 1
	client := NewAPIClient(cfg)

	req, err := http.NewRequest(http.MethodGet, server.URL+"/test", nil)
	require.NoError(t, err)

	start := time.Now()
	_, err = client.doWithRetries(context.Background(), req)

	require.Error(t, err)
	var netErr net.Error
	require.True(t, errors.As(err, &netErr) && netErr.Timeout(), "expected a timeout error, got %v", err)
	assert.Less(t, time.Since(start), 5*time.Second)
}
