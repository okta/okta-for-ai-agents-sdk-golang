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
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// eofTransport returns io.EOF for the first failures calls, then a 200.
type eofTransport struct {
	calls    atomic.Int32
	failures int32
}

func (e *eofTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	n := e.calls.Add(1)
	if e.failures < 0 || n <= e.failures {
		return nil, io.EOF
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok")), Header: http.Header{}, Request: req}, nil
}

func newEOFTestClient(transport http.RoundTripper, maxRetries int32) *APIClient {
	cfg := &Configuration{
		HTTPClient: &http.Client{Transport: transport},
		Host:       "example.okta.com",
		Scheme:     "https",
	}
	cfg.Okta.Client.RateLimit.MaxRetries = maxRetries
	cfg.Okta.Client.AuthorizationMode = "SSWS"
	return NewAPIClient(cfg)
}

func TestDoWithRetries_EOFIsBoundedByMaxRetries(t *testing.T) {
	transport := &eofTransport{failures: -1} // always EOF
	client := newEOFTestClient(transport, 2)

	req, err := http.NewRequest(http.MethodGet, "https://example.okta.com/test", nil)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = client.doWithRetries(ctx, req)

	require.ErrorIs(t, err, io.EOF)
	assert.Equal(t, int32(3), transport.calls.Load(), "1 attempt + 2 retries")
}

func TestDoWithRetries_EOFRecoversWithinMaxRetries(t *testing.T) {
	transport := &eofTransport{failures: 1}
	client := newEOFTestClient(transport, 2)

	req, err := http.NewRequest(http.MethodGet, "https://example.okta.com/test", nil)
	require.NoError(t, err)

	start := time.Now()
	resp, err := client.doWithRetries(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, int32(2), transport.calls.Load())
	assert.GreaterOrEqual(t, time.Since(start), networkErrorInitialBackoff, "should wait before retrying")
}

func TestDoWithRetries_EOFNoRetryWhenMaxRetriesZero(t *testing.T) {
	transport := &eofTransport{failures: -1}
	client := newEOFTestClient(transport, 0)

	req, err := http.NewRequest(http.MethodGet, "https://example.okta.com/test", nil)
	require.NoError(t, err)

	_, err = client.doWithRetries(context.Background(), req)

	require.ErrorIs(t, err, io.EOF)
	assert.Equal(t, int32(1), transport.calls.Load())
}

func TestNetworkErrorBackoff(t *testing.T) {
	assert.Equal(t, 300*time.Millisecond, networkErrorBackoff(0))
	assert.Equal(t, 600*time.Millisecond, networkErrorBackoff(1))
	assert.Equal(t, 1200*time.Millisecond, networkErrorBackoff(2))
	assert.Equal(t, 19200*time.Millisecond, networkErrorBackoff(6))
	assert.Equal(t, 20*time.Second, networkErrorBackoff(7))
	assert.Equal(t, 20*time.Second, networkErrorBackoff(40))
}

func TestNewConfiguration_DefaultMaxRetries(t *testing.T) {
	t.Setenv("OKTA_CLIENT_RATE_LIMIT_MAX_RETRIES", "")
	cfg, err := NewConfiguration(WithOrgUrl("https://example.okta.com"), WithToken("token"))
	require.NoError(t, err)
	assert.Equal(t, DefaultMaxRetries, cfg.Okta.Client.RateLimit.MaxRetries)
}
