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
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedactDumpHeaders(t *testing.T) {
	dump := "GET /api/v1/x HTTP/1.1\r\n" +
		"Host: example.okta.com\r\n" +
		"Authorization: DPoP eyJ.access.token\r\n" +
		"Dpop: eyJ.proof.jwt\r\n" +
		"Cookie: sid=abc\r\n" +
		"Accept: application/json\r\n\r\n"

	out := redactDump([]byte(dump))

	assert.NotContains(t, out, "eyJ.access.token")
	assert.NotContains(t, out, "eyJ.proof.jwt")
	assert.NotContains(t, out, "sid=abc")
	assert.Contains(t, out, "Authorization: [REDACTED]")
	assert.Contains(t, out, "Dpop: [REDACTED]")
	assert.Contains(t, out, "Accept: application/json")
	assert.Contains(t, out, "GET /api/v1/x HTTP/1.1")
}

func TestRedactDumpBody(t *testing.T) {
	dump := "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\r\n" +
		`{"name":"agent","client_secret":"s3cr\"et","access_token" : "tok","count":2}`

	out := redactDump([]byte(dump))

	assert.NotContains(t, out, "s3cr")
	assert.NotContains(t, out, `"tok"`)
	assert.Contains(t, out, `"name":"agent"`)
	assert.Contains(t, out, `"client_secret":"[REDACTED]"`)
	assert.Contains(t, out, `"count":2`)
}

func TestCallAPIDebugDoesNotLogCredentials(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Set-Cookie", "sid=server-session")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"refresh_token":"rt-value","id":"1"}`))
	}))
	defer ts.Close()

	var buf bytes.Buffer
	orig := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(orig)

	cfg := &Configuration{Debug: true, HTTPClient: ts.Client()}
	c := &APIClient{cfg: cfg}

	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "SSWS live-api-token")
	req.Header.Set("Dpop", "proof-jwt")

	resp, err := c.callAPI(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	logged := buf.String()
	for _, secret := range []string{"live-api-token", "proof-jwt", "server-session", "rt-value"} {
		assert.False(t, strings.Contains(logged, secret), "debug log leaked %q", secret)
	}
	assert.Contains(t, logged, `"id":"1"`)
}
