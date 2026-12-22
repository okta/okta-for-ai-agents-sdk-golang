package okta4aa

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwk"
	goCache "github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

func mustRSAPem(t *testing.T) []byte {
	t.Helper()
	b, err := generatePrivateKeyPem()
	require.NoError(t, err)
	return b
}

func mustPKCS8Pem(t *testing.T, key interface{}) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

// newCoverageClient returns a client pointed at server, with no retries and the given auth mode.
func newCoverageClient(t *testing.T, server *httptest.Server, setup func(cfg *Configuration)) *APIClient {
	t.Helper()
	cfg := &Configuration{
		HTTPClient:    server.Client(),
		Host:          strings.TrimPrefix(server.URL, "http://"),
		Scheme:        "http",
		DefaultHeader: map[string]string{},
		Servers:       ServerConfigurations{{URL: server.URL}},
	}
	cfg.Okta.Client.OrgUrl = server.URL
	cfg.Okta.Client.Token = "token"
	cfg.Okta.Client.AuthorizationMode = "SSWS"
	if setup != nil {
		setup(cfg)
	}
	return NewAPIClient(cfg)
}

// tokenServer serves /oauth2/v1/token with a Bearer token and echoes everything else.
func tokenServer(t *testing.T, tokenType string) (*httptest.Server, *int32) {
	t.Helper()
	var tokenCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/oauth2/v1/token" {
			atomic.AddInt32(&tokenCalls, 1)
			if tokenType == "DPoP" && r.Header.Get("DPoP") == "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"invalid_dpop_proof"}`))
				return
			}
			_, _ = w.Write([]byte(`{"token_type":"` + tokenType + `","expires_in":3600,"access_token":"at-123"}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)
	return server, &tokenCalls
}

func TestBearerAndSSWSAuth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "https://example.com", nil)
	require.NoError(t, NewBearerAuth("tok", req).Authorize(http.MethodGet, "https://example.com"))
	require.Equal(t, "Bearer tok", req.Header.Get("Authorization"))

	req = httptest.NewRequest(http.MethodGet, "https://example.com", nil)
	require.NoError(t, NewSSWSAuth("tok", req).Authorize(http.MethodGet, "https://example.com"))
	require.Equal(t, "SSWS tok", req.Header.Get("Authorization"))
}

func TestCreateKeySigner(t *testing.T) {
	_, err := createKeySigner(string(mustRSAPem(t)), "")
	require.NoError(t, err)

	// Escaped newlines, as found in environment variables, are accepted.
	escaped := strings.ReplaceAll(string(mustRSAPem(t)), "\n", `\n`)
	_, err = createKeySigner(escaped, "kid")
	require.NoError(t, err)

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	_, err = createKeySigner(mustPKCS8Pem(t, rsaKey), "kid")
	require.NoError(t, err)

	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	_, err = createKeySigner(mustPKCS8Pem(t, ecKey), "")
	require.NoError(t, err)

	_, edKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	_, err = createKeySigner(mustPKCS8Pem(t, edKey), "")
	require.ErrorContains(t, err, "unknown pkcs#8")

	_, err = createKeySigner("not a pem", "")
	require.EqualError(t, err, "invalid private key")

	_, err = createKeySigner(string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: []byte("junk")})), "")
	require.Error(t, err)
	_, err = createKeySigner(string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("junk")})), "")
	require.Error(t, err)
	_, err = createKeySigner(string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: []byte("junk")})), "")
	require.ErrorContains(t, err, "not pkcs#1 or pkcs#8")
}

func rsaJWKSet(t *testing.T) string {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	key, err := jwk.Import(priv)
	require.NoError(t, err)
	set := jwk.NewSet()
	require.NoError(t, set.AddKey(key))
	raw, err := json.Marshal(set)
	require.NoError(t, err)
	return string(raw)
}

func TestConvertJWKToPrivateKey(t *testing.T) {
	set := rsaJWKSet(t)
	pemKey, err := convertJWKToPrivateKey(set, "RSA")
	require.NoError(t, err)
	require.Contains(t, pemKey, "RSA PRIVATE KEY")

	_, err = convertJWKToPrivateKey(set, "EC")
	require.ErrorContains(t, err, "unknown encryptionType EC")

	_, err = convertJWKToPrivateKey(`{"keys":[]}`, "RSA")
	require.ErrorContains(t, err, "unknown encryptionType")

	_, err = convertJWKToPrivateKey("not json", "RSA")
	require.Error(t, err)

	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	k, err := jwk.Import(ecKey)
	require.NoError(t, err)
	ecSet := jwk.NewSet()
	require.NoError(t, ecSet.AddKey(k))
	raw, err := json.Marshal(ecSet)
	require.NoError(t, err)
	_, err = convertJWKToPrivateKey(string(raw), "RSA")
	require.ErrorContains(t, err, "expected rsa key")
}

func TestPrivateKeyAuth_Authorize(t *testing.T) {
	server, calls := tokenServer(t, "Bearer")
	newAuth := func(cache *goCache.Cache, key string) *PrivateKeyAuth {
		return NewPrivateKeyAuth(PrivateKeyAuthConfig{
			TokenCache: cache, HttpClient: server.Client(), PrivateKey: key, PrivateKeyId: "kid",
			ClientId: "cid", OrgURL: server.URL, UserAgent: "ua", Scopes: []string{"okta.users.read"},
			Req: httptest.NewRequest(http.MethodGet, server.URL+"/api", nil),
		})
	}

	cache := goCache.New(time.Minute, time.Minute)
	auth := newAuth(cache, string(mustRSAPem(t)))
	require.NoError(t, auth.Authorize(http.MethodGet, server.URL+"/api"))
	require.Equal(t, "Bearer at-123", auth.req.Header.Get("Authorization"))
	require.EqualValues(t, 1, atomic.LoadInt32(calls))

	// A second request reuses the cached token.
	auth2 := newAuth(cache, "")
	require.NoError(t, auth2.Authorize(http.MethodGet, server.URL+"/api"))
	require.Equal(t, "Bearer at-123", auth2.req.Header.Get("Authorization"))
	require.EqualValues(t, 1, atomic.LoadInt32(calls))

	require.EqualError(t, newAuth(goCache.New(time.Minute, time.Minute), "bad").Authorize(http.MethodGet, server.URL), "invalid private key")
}

func TestPrivateKeyAuth_DPoP(t *testing.T) {
	server, _ := tokenServer(t, "DPoP")
	cache := goCache.New(time.Minute, time.Minute)
	auth := NewPrivateKeyAuth(PrivateKeyAuthConfig{
		TokenCache: cache, HttpClient: server.Client(), PrivateKey: string(mustRSAPem(t)),
		ClientId: "cid", OrgURL: server.URL, Req: httptest.NewRequest(http.MethodGet, server.URL+"/api", nil),
	})
	require.NoError(t, auth.Authorize(http.MethodGet, server.URL+"/api"))
	require.Equal(t, "DPoP at-123", auth.req.Header.Get("Authorization"))
	require.NotEmpty(t, auth.req.Header.Get("Dpop"))
	require.Equal(t, "isDPoP:true", auth.req.Header.Get("x-okta-user-agent-extended"))
}

// cachedTokenCases covers the cached-token branch shared by every token-based Authorize.
func cachedTokenCases(t *testing.T, authorize func(cache *goCache.Cache, req *http.Request) error) {
	t.Helper()
	dpopKey, err := generatePrivateKey(2048)
	require.NoError(t, err)

	t.Run("cached bearer token", func(t *testing.T) {
		cache := goCache.New(time.Minute, time.Minute)
		cache.Set(AccessTokenCacheKey, "Bearer cached", time.Minute)
		req := httptest.NewRequest(http.MethodGet, "https://example.com", nil)
		require.NoError(t, authorize(cache, req))
		require.Equal(t, "Bearer cached", req.Header.Get("Authorization"))
		require.Empty(t, req.Header.Get("Dpop"))
	})
	t.Run("cached DPoP token", func(t *testing.T) {
		cache := goCache.New(time.Minute, time.Minute)
		cache.Set(AccessTokenCacheKey, "DPoP cached", time.Minute)
		cache.Set(DpopAccessTokenNonce, "nonce", time.Minute)
		cache.Set(DpopAccessTokenPrivateKey, dpopKey, time.Minute)
		req := httptest.NewRequest(http.MethodGet, "https://example.com", nil)
		require.NoError(t, authorize(cache, req))
		require.NotEmpty(t, req.Header.Get("Dpop"))
	})
	t.Run("cached DPoP token without key", func(t *testing.T) {
		cache := goCache.New(time.Minute, time.Minute)
		cache.Set(AccessTokenCacheKey, "DPoP cached", time.Minute)
		cache.Set(DpopAccessTokenNonce, "nonce", time.Minute)
		require.EqualError(t, authorize(cache, httptest.NewRequest(http.MethodGet, "https://example.com", nil)), "Using Dpop but signing key not found")
	})
	t.Run("malformed cached DPoP token", func(t *testing.T) {
		cache := goCache.New(time.Minute, time.Minute)
		cache.Set(AccessTokenCacheKey, "malformed", time.Minute)
		cache.Set(DpopAccessTokenNonce, "nonce", time.Minute)
		cache.Set(DpopAccessTokenPrivateKey, dpopKey, time.Minute)
		require.EqualError(t, authorize(cache, httptest.NewRequest(http.MethodGet, "https://example.com", nil)), "Unidentified access token")
	})
}

func TestAuthorize_CachedTokens(t *testing.T) {
	t.Run("PrivateKey", func(t *testing.T) {
		cachedTokenCases(t, func(cache *goCache.Cache, req *http.Request) error {
			return NewPrivateKeyAuth(PrivateKeyAuthConfig{TokenCache: cache, Req: req}).Authorize(http.MethodGet, "https://example.com")
		})
	})
	t.Run("JWT", func(t *testing.T) {
		cachedTokenCases(t, func(cache *goCache.Cache, req *http.Request) error {
			return NewJWTAuth(JWTAuthConfig{TokenCache: cache, Req: req}).Authorize(http.MethodGet, "https://example.com")
		})
	})
	t.Run("JWK", func(t *testing.T) {
		cachedTokenCases(t, func(cache *goCache.Cache, req *http.Request) error {
			return NewJWKAuth(JWKAuthConfig{TokenCache: cache, Req: req}).Authorize(http.MethodGet, "https://example.com")
		})
	})
}

func TestJWTAuth_DPoPToken(t *testing.T) {
	server, _ := tokenServer(t, "DPoP")
	auth := NewJWTAuth(JWTAuthConfig{
		TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: server.Client(), OrgURL: server.URL,
		ClientAssertion: "assertion", Req: httptest.NewRequest(http.MethodGet, server.URL+"/api", nil),
	})
	require.NoError(t, auth.Authorize(http.MethodGet, server.URL+"/api"))
	require.Equal(t, "DPoP at-123", auth.req.Header.Get("Authorization"))
	require.NotEmpty(t, auth.req.Header.Get("Dpop"))
}

func TestJWKAuth_Authorize(t *testing.T) {
	server, _ := tokenServer(t, "Bearer")
	newAuth := func(jwks, etype string) *JWKAuth {
		return NewJWKAuth(JWKAuthConfig{
			TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: server.Client(), JWK: jwks,
			EncryptionType: etype, PrivateKeyId: "kid", ClientId: "cid", OrgURL: server.URL,
			Req: httptest.NewRequest(http.MethodGet, server.URL+"/api", nil),
		})
	}
	auth := newAuth(rsaJWKSet(t), "RSA")
	require.NoError(t, auth.Authorize(http.MethodGet, server.URL+"/api"))
	require.Equal(t, "Bearer at-123", auth.req.Header.Get("Authorization"))

	require.Error(t, newAuth("not json", "RSA").Authorize(http.MethodGet, server.URL))

	dpopServer, _ := tokenServer(t, "DPoP")
	dpop := NewJWKAuth(JWKAuthConfig{
		TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: dpopServer.Client(), JWK: rsaJWKSet(t),
		EncryptionType: "RSA", ClientId: "cid", OrgURL: dpopServer.URL,
		Req: httptest.NewRequest(http.MethodGet, dpopServer.URL+"/api", nil),
	})
	require.NoError(t, dpop.Authorize(http.MethodGet, dpopServer.URL+"/api"))
	require.NotEmpty(t, dpop.req.Header.Get("Dpop"))
}

func TestGetAccessTokenForDpopPrivateKey_UsesNonce(t *testing.T) {
	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if atomic.AddInt32(&attempts, 1) == 1 {
			w.Header().Set("Dpop-Nonce", "server-nonce")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"use_dpop_nonce"}`))
			return
		}
		_, _ = w.Write([]byte(`{"token_type":"DPoP","expires_in":60,"access_token":"at"}`))
	}))
	defer server.Close()

	signer, err := createKeySigner(string(mustRSAPem(t)), "")
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, server.URL+"/oauth2/v1/token", nil)
	require.NoError(t, err)
	tok, nonce, key, err := getAccessTokenForDpopPrivateKey(req, server.Client(), server.URL, "", 0, 0, "a", "s", "cid", signer)
	require.NoError(t, err)
	require.Equal(t, "at", tok.AccessToken)
	require.Equal(t, "server-nonce", nonce)
	require.NotNil(t, key)
}

func TestGetAccessTokenForPrivateKey_TransportError(t *testing.T) {
	_, _, _, err := getAccessTokenForPrivateKey(&http.Client{}, "http://127.0.0.1:1", "a", "ua", nil, 0, 0, "", nil)
	require.Error(t, err)
	_, _, _, err = getAccessTokenForPrivateKey(&http.Client{}, "http://bad host", "a", "ua", nil, 0, 0, "", nil)
	require.Error(t, err)
}

func TestPrepareRequest_AuthorizationModes(t *testing.T) {
	server, _ := tokenServer(t, "Bearer")
	for _, tc := range []struct {
		mode   string
		setup  func(cfg *Configuration)
		header string
	}{
		{mode: "SSWS", header: "SSWS token"},
		{mode: "Bearer", header: "Bearer token"},
		{mode: "PrivateKey", header: "Bearer at-123", setup: func(cfg *Configuration) {
			cfg.Okta.Client.PrivateKey = string(mustRSAPem(t))
			cfg.Okta.Client.ClientId = "cid"
		}},
		{mode: "JWT", header: "Bearer at-123", setup: func(cfg *Configuration) { cfg.Okta.Client.ClientAssertion = "a" }},
		{mode: "JWK", header: "Bearer at-123", setup: func(cfg *Configuration) {
			cfg.Okta.Client.JWK = rsaJWKSet(t)
			cfg.Okta.Client.EncryptionType = "RSA"
		}},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			c := newCoverageClient(t, server, func(cfg *Configuration) {
				cfg.Okta.Client.AuthorizationMode = tc.mode
				cfg.DefaultHeader["X-Default"] = "d"
				if tc.setup != nil {
					tc.setup(cfg)
				}
			})
			req, err := c.prepareRequest(context.Background(), server.URL+"/api", http.MethodGet, nil, map[string]string{}, url.Values{"q": {"1"}}, nil, nil)
			require.NoError(t, err)
			require.Equal(t, tc.header, req.Header.Get("Authorization"))
			require.Equal(t, "d", req.Header.Get("X-Default"))
			require.Equal(t, "1", req.URL.Query().Get("q"))
		})
	}

	c := newCoverageClient(t, server, func(cfg *Configuration) { cfg.Okta.Client.AuthorizationMode = "Unknown" })
	_, err := c.prepareRequest(context.Background(), "/api", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.ErrorContains(t, err, "unknown authorization mode Unknown")

	c = newCoverageClient(t, server, func(cfg *Configuration) {
		cfg.Okta.Client.AuthorizationMode = "PrivateKey"
		cfg.Okta.Client.PrivateKey = "bad"
	})
	_, err = c.prepareRequest(context.Background(), "/api", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.Error(t, err)
}

type staticTokenSource struct {
	tok *oauth2.Token
	err error
}

func (s staticTokenSource) Token() (*oauth2.Token, error) { return s.tok, s.err }

func TestPrepareRequest_ContextAuthAndBodies(t *testing.T) {
	server, _ := tokenServer(t, "Bearer")
	// Bearer mode adds its own Authorization header after the context values, so the
	// context-supplied credentials appear first.
	c := newCoverageClient(t, server, func(cfg *Configuration) { cfg.Okta.Client.AuthorizationMode = "Bearer" })

	ctx := context.WithValue(context.Background(), ContextOAuth2, oauth2.TokenSource(staticTokenSource{tok: &oauth2.Token{AccessToken: "oauth", TokenType: "Bearer"}}))
	req, err := c.prepareRequest(ctx, "/api", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.NoError(t, err)
	require.Equal(t, "Bearer oauth", req.Header.Values("Authorization")[0])

	ctx = context.WithValue(context.Background(), ContextOAuth2, oauth2.TokenSource(staticTokenSource{err: errors.New("no token")}))
	_, err = c.prepareRequest(ctx, "/api", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.EqualError(t, err, "no token")

	ctx = context.WithValue(context.Background(), ContextBasicAuth, BasicAuth{UserName: "u", Password: "p"})
	req, err = c.prepareRequest(ctx, "/api", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(req.Header.Values("Authorization")[0], "Basic "))

	ctx = context.WithValue(context.Background(), ContextAccessToken, "ctx-token")
	req, err = c.prepareRequest(ctx, "/api", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.NoError(t, err)
	require.Equal(t, "Bearer ctx-token", req.Header.Values("Authorization")[0])

	// A body without a Content-Type header has it detected.
	headers := map[string]string{}
	req, err = c.prepareRequest(context.Background(), "/api", http.MethodPost, map[string]string{"a": "b"}, headers, nil, nil, nil)
	require.NoError(t, err)
	require.Equal(t, "application/json; charset=utf-8", headers["Content-Type"])
	body, _ := io.ReadAll(req.Body)
	require.JSONEq(t, `{"a":"b"}`, string(body))

	_, err = c.prepareRequest(context.Background(), "/api", http.MethodPost, 42, map[string]string{"Content-Type": "application/octet-stream"}, nil, nil, nil)
	require.ErrorContains(t, err, "Invalid body type")

	// Multipart form with a value, a file path and a formFile.
	filePath := filepath.Join(t.TempDir(), "upload.txt")
	require.NoError(t, os.WriteFile(filePath, []byte("file-content"), 0o600))
	headers = map[string]string{"Content-Type": "multipart/form-data"}
	req, err = c.prepareRequest(context.Background(), "/api", http.MethodPost, nil, headers,
		nil, url.Values{"field": {"v"}, "@file": {filePath}}, []formFile{{fileBytes: []byte("bytes"), fileName: "f.bin", formFileName: "blob"}})
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(headers["Content-Type"], "multipart/form-data; boundary="))
	raw, _ := io.ReadAll(req.Body)
	require.Contains(t, string(raw), "file-content")
	require.Contains(t, string(raw), "bytes")

	_, err = c.prepareRequest(context.Background(), "/api", http.MethodPost, nil, map[string]string{"Content-Type": "multipart/form-data"},
		nil, url.Values{"@file": {filepath.Join(t.TempDir(), "missing")}}, nil)
	require.Error(t, err)

	_, err = c.prepareRequest(context.Background(), "/api", http.MethodPost, "body", map[string]string{"Content-Type": "multipart/form-data"},
		nil, url.Values{"a": {"b"}}, nil)
	require.ErrorContains(t, err, "Cannot specify postBody and multipart form")

	headers = map[string]string{"Content-Type": "application/x-www-form-urlencoded"}
	req, err = c.prepareRequest(context.Background(), "/api", http.MethodPost, nil, headers, nil, url.Values{"a": {"b"}}, nil)
	require.NoError(t, err)
	raw, _ = io.ReadAll(req.Body)
	require.Equal(t, "a=b", string(raw))

	_, err = c.prepareRequest(context.Background(), "/api", http.MethodPost, "body", map[string]string{"Content-Type": "application/x-www-form-urlencoded"},
		nil, url.Values{"a": {"b"}}, nil)
	require.ErrorContains(t, err, "x-www-form-urlencoded")

	_, err = c.prepareRequest(context.Background(), "://bad", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.Error(t, err)
	_, err = c.prepareRequest(context.Background(), "/api", "BAD METHOD", nil, map[string]string{}, nil, nil, nil)
	require.Error(t, err)

	//nolint:staticcheck // a nil context skips the context-based auth.
	req, err = c.prepareRequest(nil, "/api", http.MethodGet, nil, nil, nil, nil, nil)
	require.NoError(t, err)
	require.Equal(t, "Bearer token", req.Header.Get("Authorization"))
}

func TestSetBodyAndDetectContentType(t *testing.T) {
	s := "str"
	f, err := os.CreateTemp(t.TempDir(), "body")
	require.NoError(t, err)
	_, _ = f.WriteString("from-file")
	_, _ = f.Seek(0, io.SeekStart)

	for name, tc := range map[string]struct {
		body        interface{}
		contentType string
		want        string
	}{
		"reader":  {strings.NewReader("reader"), "text/plain", "reader"},
		"file":    {&f, "text/plain", "from-file"},
		"bytes":   {[]byte("bytes"), "text/plain", "bytes"},
		"string":  {"string", "text/plain", "string"},
		"*string": {&s, "text/plain", "str"},
		"json":    {map[string]int{"a": 1}, "application/json", "{\"a\":1}\n"},
		"xml":     {struct{ A string }{"x"}, "application/xml", "<struct { A string }><A>x</A></struct { A string }>"},
	} {
		t.Run(name, func(t *testing.T) {
			buf, err := setBody(tc.body, tc.contentType)
			if name == "xml" {
				// encoding/xml can't name an anonymous struct; the error path is what matters.
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, buf.String())
		})
	}
	_, err = setBody(1, "text/plain")
	require.ErrorContains(t, err, "Invalid body type")

	type x struct{ A string }
	buf, err := setBody(x{"v"}, "application/xml")
	require.NoError(t, err)
	require.Equal(t, "<x><A>v</A></x>", buf.String())

	require.Equal(t, "application/json; charset=utf-8", detectContentType(struct{}{}))
	require.Equal(t, "application/json; charset=utf-8", detectContentType(map[string]int{}))
	require.Equal(t, "application/json; charset=utf-8", detectContentType(&s))
	require.Equal(t, "text/plain; charset=utf-8", detectContentType("s"))
	require.Equal(t, "application/json; charset=utf-8", detectContentType([]int{1}))
	require.Equal(t, "text/plain; charset=utf-8", detectContentType([]byte("hello")))
	require.Equal(t, "text/plain; charset=utf-8", detectContentType(1))
}

func TestDecode(t *testing.T) {
	c := &APIClient{}

	require.NoError(t, c.decode(nil, nil, "application/json"))

	var s string
	require.NoError(t, c.decode(&s, []byte("raw"), "text/plain"))
	require.Equal(t, "raw", s)

	var f *os.File
	require.NoError(t, c.decode(&f, []byte("file-bytes"), "application/octet-stream"))
	got, _ := io.ReadAll(f)
	require.Equal(t, "file-bytes", string(got))
	f.Close()
	os.Remove(f.Name())

	var x struct {
		A string `xml:"A"`
	}
	require.NoError(t, c.decode(&x, []byte("<x><A>v</A></x>"), "application/xml"))
	require.Equal(t, "v", x.A)
	require.Error(t, c.decode(&x, []byte("<x"), "application/xml"))

	var m map[string]string
	require.NoError(t, c.decode(&m, []byte(`{"a":"b"}`), "application/json"))
	require.Equal(t, "b", m["a"])
	require.Error(t, c.decode(&m, []byte(`{`), "application/json"))

	var union DelegationLinkFromV2
	require.NoError(t, c.decode(&union, []byte(`{"type":"SAML_APPLICATION","appInstanceOrn":"orn","tokenType":"SAML_ASSERTION"}`), "application/json"))
	require.NotNil(t, union.SamlApplicationDelegationLinkFromV2)
	require.Error(t, c.decode(&union, []byte(`{`), "application/json"))

	require.EqualError(t, c.decode(&m, []byte("x"), "text/csv"), "undefined response type")
}

func TestHeaderAndParameterHelpers(t *testing.T) {
	require.Equal(t, "", selectHeaderAccept(nil))
	require.Equal(t, "application/json,text/plain", selectHeaderAccept([]string{"application/json", "text/plain"}))
	require.Equal(t, "", selectHeaderContentType(nil))
	require.Equal(t, "application/json", selectHeaderContentType([]string{"text/plain", "APPLICATION/JSON"}))
	require.Equal(t, "text/plain", selectHeaderContentType([]string{"text/plain"}))

	require.Equal(t, "a,b", parameterToString([]string{"a", "b"}, "csv"))
	require.Equal(t, "a|b", parameterToString([]string{"a", "b"}, "pipes"))
	require.Equal(t, "a b", parameterToString([]string{"a", "b"}, "ssv"))
	require.Equal(t, "a\tb", parameterToString([]string{"a", "b"}, "tsv"))
	require.Equal(t, "2025-01-02T03:04:05Z", parameterToString(time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC), ""))
	require.Equal(t, "7", parameterToString(7, ""))

	require.Equal(t, 3, strlen("héé"))
	require.Equal(t, []byte("abc"), StringToAsciiBytes("abc"))
}

func TestCacheControlAndExpiry(t *testing.T) {
	h := http.Header{}
	h.Set("Cache-Control", "max-age=60, no-cache, , private")
	cc := parseCacheControl(h)
	require.Equal(t, "60", cc["max-age"])
	_, ok := cc["no-cache"]
	require.True(t, ok)

	date := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	resp := &http.Response{Header: http.Header{}}
	resp.Header.Set("Date", date.Format(time.RFC1123))
	resp.Header.Set("Cache-Control", "max-age=60")
	require.Equal(t, date.Add(time.Minute), CacheExpires(resp))

	resp.Header.Set("Cache-Control", "max-age=bad")
	require.Equal(t, date, CacheExpires(resp))

	resp.Header.Del("Cache-Control")
	resp.Header.Set("Expires", date.Add(time.Hour).Format(time.RFC1123))
	require.Equal(t, date.Add(time.Hour), CacheExpires(resp))

	resp.Header.Set("Expires", "garbage")
	require.Equal(t, date, CacheExpires(resp))

	resp.Header.Set("Date", "garbage")
	require.WithinDuration(t, time.Now(), CacheExpires(resp), time.Minute)
}

func TestBackoffHelpers(t *testing.T) {
	b := &oktaBackoff{ctx: context.Background()}
	b.Reset()
	require.Equal(t, context.Background(), b.Context())

	now := time.Now().UTC()
	resp := &http.Response{Header: http.Header{}}
	resp.Header.Set("Date", now.Format("Mon, 02 Jan 2006 15:04:05 GMT"))
	resp.Header.Set("X-Rate-Limit-Reset", strconv.FormatInt(now.Unix()+10, 10))
	wait, err := Get429BackoffTime(resp)
	require.NoError(t, err)
	require.Equal(t, int64(11), wait)

	resp.Header.Set("X-Rate-Limit-Reset", "soon")
	_, err = Get429BackoffTime(resp)
	require.ErrorContains(t, err, "X-Rate-Limit-Reset")
	resp.Header.Del("Date")
	_, err = Get429BackoffTime(resp)
	require.ErrorContains(t, err, "date header")
}

func TestParseLimitHeaders(t *testing.T) {
	c := &APIClient{}
	now := time.Now().UTC()
	resp := &http.Response{Header: http.Header{}}
	_, err := c.parseLimitHeaders(resp)
	require.Error(t, err)

	resp.Header.Set("X-Rate-Limit-Limit", "100")
	_, err = c.parseLimitHeaders(resp)
	require.Error(t, err)

	resp.Header.Set("X-Rate-Limit-Remaining", "5")
	_, err = c.parseLimitHeaders(resp)
	require.Error(t, err)

	resp.Header.Set("Date", now.Format("Mon, 02 Jan 2006 15:04:05 GMT"))
	resp.Header.Set("X-Rate-Limit-Reset", strconv.FormatInt(now.Unix()+3, 10))
	limit, err := c.parseLimitHeaders(resp)
	require.NoError(t, err)
	require.Equal(t, &RateLimit{Limit: 100, Remaining: 5, Reset: 4}, limit)
}

func TestPrivateKeyToBytes(t *testing.T) {
	key, err := generatePrivateKey(2048)
	require.NoError(t, err)
	block, _ := pem.Decode(privateKeyToBytes(key))
	require.Equal(t, "RSA PRIVATE KEY", block.Type)
	_, err = generatePrivateKey(10)
	require.Error(t, err)
}

func TestDo_CacheAndRateLimit(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		now := time.Now().UTC()
		w.Header().Set("Date", now.Format("Mon, 02 Jan 2006 15:04:05 GMT"))
		w.Header().Set("X-Rate-Limit-Limit", "10")
		w.Header().Set("X-Rate-Limit-Remaining", "9")
		w.Header().Set("X-Rate-Limit-Reset", strconv.FormatInt(now.Unix(), 10))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	c := newCoverageClient(t, server, func(cfg *Configuration) {
		cfg.Okta.Client.Cache.Enabled = true
		cfg.Okta.Client.RateLimit.Enable = true
	})
	get := func() *http.Response {
		req, err := c.prepareRequest(context.Background(), server.URL+"/cached", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
		require.NoError(t, err)
		resp, err := c.do(context.Background(), req)
		require.NoError(t, err)
		return resp
	}

	get()
	require.NotNil(t, c.rateLimit)
	require.Equal(t, 9, c.rateLimit.Remaining)
	get()
	require.EqualValues(t, 1, atomic.LoadInt32(&hits), "second GET is served from the cache")

	c.RefreshNext()
	get()
	require.EqualValues(t, 2, atomic.LoadInt32(&hits), "RefreshNext bypasses the cache")

	// Exhausted rate limit with a cancelled context returns the context error before sending.
	c.RefreshNext()
	c.rateLimit = &RateLimit{Remaining: 0, Reset: 60}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req, err := c.prepareRequest(context.Background(), server.URL+"/limited", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.NoError(t, err)
	_, err = c.do(ctx, req)
	require.ErrorIs(t, err, context.Canceled)

	// A zero reset waits for the timer and then proceeds.
	c.rateLimit = &RateLimit{Remaining: 0, Reset: 0}
	_, err = c.do(context.Background(), req)
	require.NoError(t, err)

	// A configured CacheManager is used as-is.
	manager := NewGoCache(1, 1)
	c2 := newCoverageClient(t, server, func(cfg *Configuration) {
		cfg.Okta.Client.Cache.Enabled = true
		cfg.CacheManager = manager
	})
	require.Equal(t, Cache(manager), c2.cache)
}

func TestNoOpCacheAndCopyResponse(t *testing.T) {
	c := NewNoOpCache()
	c.Set("k", &http.Response{})
	c.SetString("k", "v")
	require.Nil(t, c.Get("k"))
	require.Empty(t, c.GetString("k"))
	require.False(t, c.Has("k"))
	c.Delete("k")
	c.Clear()

	g := NewGoCache(1, 1)
	g.SetString("s", "v")
	require.Equal(t, "v", g.GetString("s"))
	require.Empty(t, g.GetString("missing"))

	resp := &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("body"))}
	cp := CopyResponse(resp)
	b, _ := io.ReadAll(cp.Body)
	require.Equal(t, "body", string(b))
	require.Equal(t, 200, cp.StatusCode)

	failing := &http.Response{Body: io.NopCloser(errReader{})}
	require.Same(t, failing, CopyResponse(failing))
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestBuildResponse(t *testing.T) {
	c := &APIClient{}
	newResp := func(status int, ct, body string) *http.Response {
		r := &http.Response{StatusCode: status, Status: strconv.Itoa(status), Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
		if ct != "" {
			r.Header.Set("Content-Type", ct)
		}
		return r
	}

	var m map[string]string
	_, err := buildResponse(newResp(200, "application/json", `{"a":"b"}`), c, &m)
	require.NoError(t, err)
	require.Equal(t, "b", m["a"])

	var x struct {
		A string `xml:"A"`
	}
	_, err = buildResponse(newResp(200, "application/xml", `<x><A>v</A></x>`), c, &x)
	require.NoError(t, err)
	require.Equal(t, "v", x.A)

	_, err = buildResponse(newResp(200, "application/octet-stream", "bin"), c, nil)
	require.NoError(t, err)
	_, err = buildResponse(newResp(204, "application/json", ""), c, &m)
	require.NoError(t, err)
	_, err = buildResponse(newResp(200, "text/csv", "a,b"), c, &m)
	require.ErrorContains(t, err, "could not build a response")

	for _, status := range []int{403, 404, 429} {
		_, err = buildResponse(newResp(status, "application/json", `{"errorCode":"E1","errorSummary":"nope"}`), c, &m)
		var apiErr *GenericOpenAPIError
		require.ErrorAs(t, err, &apiErr)
		require.Equal(t, "E1", *apiErr.Model().(Error).ErrorCode)

		_, err = buildResponse(newResp(status, "text/csv", `x`), c, &m)
		require.EqualError(t, err, "undefined response type")
	}
}

func TestPaginationAndNext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"page":"` + r.URL.Query().Get("after") + `"}`))
	}))
	defer server.Close()
	c := newCoverageClient(t, server, func(cfg *Configuration) { cfg.Context = context.Background() })

	origReq := httptest.NewRequest(http.MethodGet, server.URL+"/items?limit=5", nil)
	resp := &http.Response{
		Header:  http.Header{},
		Request: origReq,
		Body:    io.NopCloser(bytes.NewReader(nil)),
	}
	resp.Header.Add("Link", `<`+server.URL+`/items?after=abc>; rel="next"`)
	resp.Header.Add("Link", `<`+server.URL+`/items>; rel="self"`)
	resp.Header.Add("Link", `malformed`)
	res := newAPIResponse(resp, c, nil)

	require.Equal(t, "/items?limit=5", res.Self())
	require.Equal(t, "/items?after=abc&limit=5", res.NextPage())
	require.True(t, res.HasNextPage())

	var page map[string]string
	_, err := res.Next(&page)
	require.NoError(t, err)
	require.Equal(t, "abc", page["page"])

	_, err = (&APIResponse{}).Next(&page)
	require.EqualError(t, err, "no initial response provided from previous request")

	noReq := newAPIResponse(&http.Response{Header: http.Header{"Link": {`</x?a=1>; rel="self"`}}}, c, nil)
	require.Equal(t, "/x?a=1", noReq.Self())
	require.False(t, noReq.HasNextPage())
}

func TestCallAPI_DebugAndTransportError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()
	c := newCoverageClient(t, server, func(cfg *Configuration) { cfg.Debug = true })
	req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	resp, err := c.callAPI(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	c.cfg.Debug = false
	bad, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:1", nil)
	_, err = c.callAPI(bad)
	require.Error(t, err)
}

func TestDoWithRetries_ReauthorizesTokenModes(t *testing.T) {
	var apiCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/oauth2/v1/token" {
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"at"}`))
			return
		}
		if atomic.AddInt32(&apiCalls, 1) == 1 {
			now := time.Now().UTC()
			w.Header().Set("Date", now.Format("Mon, 02 Jan 2006 15:04:05 GMT"))
			w.Header().Set("X-Rate-Limit-Reset", strconv.FormatInt(now.Unix(), 10))
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	c := newCoverageClient(t, server, func(cfg *Configuration) {
		cfg.Okta.Client.AuthorizationMode = "JWT"
		cfg.Okta.Client.ClientAssertion = "a"
		cfg.Okta.Client.RateLimit.MaxRetries = 1
		cfg.Okta.Client.RateLimit.MaxBackoff = 0
	})
	req, err := c.prepareRequest(context.Background(), server.URL+"/api", http.MethodPost, map[string]string{"a": "b"}, map[string]string{}, nil, nil, nil)
	require.NoError(t, err)
	resp, err := c.doWithRetries(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	require.EqualValues(t, 2, atomic.LoadInt32(&apiCalls))
	require.Equal(t, "Bearer at", req.Header.Get("Authorization"))
}

func TestPrepareRequest_MultipartWriterDetails(t *testing.T) {
	// Sanity check that the multipart body is parseable with the boundary that was set.
	server, _ := tokenServer(t, "Bearer")
	c := newCoverageClient(t, server, nil)
	headers := map[string]string{"Content-Type": "multipart/form-data"}
	req, err := c.prepareRequest(context.Background(), "/api", http.MethodPost, nil, headers, nil, url.Values{"k": {"v"}}, nil)
	require.NoError(t, err)
	_, params, _ := strings.Cut(headers["Content-Type"], "boundary=")
	r := multipart.NewReader(req.Body, params)
	part, err := r.NextPart()
	require.NoError(t, err)
	require.Equal(t, "k", part.FormName())
}
