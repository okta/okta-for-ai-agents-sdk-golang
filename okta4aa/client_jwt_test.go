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
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	goCache "github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newJWTAuthForTest(orgURL, clientAssertion string) *JWTAuth {
	return NewJWTAuth(JWTAuthConfig{
		TokenCache:      goCache.New(5*time.Minute, 10*time.Minute),
		HttpClient:      http.DefaultClient,
		OrgURL:          orgURL,
		UserAgent:       "test",
		Scopes:          []string{"okta.users.read"},
		ClientAssertion: clientAssertion,
		Req:             httptest.NewRequest(http.MethodGet, orgURL+"/api/v1/users", nil),
	})
}

func TestJWTAuth_Authorize_UsesSuppliedAssertion(t *testing.T) {
	var form url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		form = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"test-token"}`))
	}))
	defer server.Close()

	auth := newJWTAuthForTest(server.URL, "caller-signed-assertion")
	require.NotPanics(t, func() {
		require.NoError(t, auth.Authorize(http.MethodGet, server.URL+"/api/v1/users"))
	})

	assert.Equal(t, "caller-signed-assertion", form.Get("client_assertion"))
	assert.Equal(t, "Bearer test-token", auth.req.Header.Get("Authorization"))
}

func TestJWTAuth_Authorize_DpopRetryReusesSuppliedAssertion(t *testing.T) {
	var assertions []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		assertions = append(assertions, r.PostForm.Get("client_assertion"))
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("DPoP") == "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid_dpop_proof"}`))
			return
		}
		w.Write([]byte(`{"token_type":"DPoP","expires_in":3600,"access_token":"dpop-token"}`))
	}))
	defer server.Close()

	auth := newJWTAuthForTest(server.URL, "caller-signed-assertion")
	require.NotPanics(t, func() {
		require.NoError(t, auth.Authorize(http.MethodGet, server.URL+"/api/v1/users"))
	})

	assert.Equal(t, []string{"caller-signed-assertion", "caller-signed-assertion"}, assertions)
	assert.Equal(t, "DPoP dpop-token", auth.req.Header.Get("Authorization"))
	assert.NotEmpty(t, auth.req.Header.Get("Dpop"))
}

func TestCreateClientAssertion_NilSignerReturnsError(t *testing.T) {
	var err error
	require.NotPanics(t, func() {
		_, err = createClientAssertion("https://example.okta.com", "client-id", nil)
	})
	assert.EqualError(t, err, "cannot create client assertion: signer is nil")
}

func TestTokenRequest_ErrorResponseIsReturned(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid_client","error_description":"The client_assertion token has an expiration too far into the future."}`))
	}))
	defer server.Close()

	auth := newJWTAuthForTest(server.URL, "caller-signed-assertion")
	err := auth.Authorize(http.MethodGet, server.URL+"/api/v1/users")

	require.Error(t, err)
	assert.Equal(t, "token request failed: 401 Unauthorized: invalid_client: The client_assertion token has an expiration too far into the future.", err.Error())
	assert.NotContains(t, err.Error(), "caller-signed-assertion")
	var apiErr *GenericOpenAPIError
	require.ErrorAs(t, err, &apiErr)
	assert.Contains(t, string(apiErr.Body()), "invalid_client")
	assert.Empty(t, auth.req.Header.Get("Authorization"))
}

func TestTokenRequest_DpopRetryErrorIsReturned(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		if r.Header.Get("DPoP") == "" {
			w.Write([]byte(`{"error":"invalid_dpop_proof"}`))
			return
		}
		w.Write([]byte(`{"error":"invalid_scope","error_description":"The requested scope is invalid."}`))
	}))
	defer server.Close()

	auth := newJWTAuthForTest(server.URL, "caller-signed-assertion")
	err := auth.Authorize(http.MethodGet, server.URL+"/api/v1/users")

	require.Error(t, err)
	assert.Equal(t, "token request failed: 400 Bad Request: invalid_scope: The requested scope is invalid.", err.Error())
}

func TestNewTokenRequestError_NonJSONBody(t *testing.T) {
	err := newTokenRequestError(http.StatusBadGateway, []byte("<html>bad gateway</html>"))
	assert.Equal(t, "token request failed: 502 Bad Gateway", err.Error())
}
