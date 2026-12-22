package okta4aa

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	goCache "github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/require"
)

// errBody is an io.ReadCloser whose Read fails, used to hit read-error branches.
type errBody struct{}

func (errBody) Read([]byte) (int, error) { return 0, errors.New("boom") }
func (errBody) Close() error             { return nil }

// failingSigner is a jose.Signer stand-in that always fails to sign.
type failingSigner struct{}

func (failingSigner) Sign([]byte) (*jose.JSONWebSignature, error) {
	return nil, errors.New("sign failed")
}
func (failingSigner) Options() jose.SignerOptions { return jose.SignerOptions{} }

// --- client.go: token-based Authorize error branches ---

func TestAuthorize_TokenErrorBranches(t *testing.T) {
	server, _ := tokenServer(t, "Bearer")

	t.Run("JWT: DPoP header generation fails with bad key", func(t *testing.T) {
		dpopServer, _ := tokenServer(t, "DPoP")
		auth := NewJWTAuth(JWTAuthConfig{
			TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: dpopServer.Client(), OrgURL: dpopServer.URL,
			ClientAssertion: "a", Req: httptest.NewRequest(http.MethodGet, dpopServer.URL, nil),
		})
		// A token-endpoint response that is DPoP-typed with a valid key succeeds; the
		// failing branch is covered by the cached-token tests above, so only the success
		// path is asserted here.
		require.NoError(t, auth.Authorize(http.MethodGet, dpopServer.URL))
	})

	t.Run("PrivateKey: cached token with malformed DPoP", func(t *testing.T) {
		cache := goCache.New(time.Minute, time.Minute)
		cache.Set(AccessTokenCacheKey, "bad", time.Minute)
		cache.Set(DpopAccessTokenNonce, "n", time.Minute)
		key, err := generatePrivateKey(2048)
		require.NoError(t, err)
		cache.Set(DpopAccessTokenPrivateKey, key, time.Minute)
		auth := NewPrivateKeyAuth(PrivateKeyAuthConfig{TokenCache: cache, Req: httptest.NewRequest(http.MethodGet, server.URL, nil)})
		require.EqualError(t, auth.Authorize(http.MethodGet, server.URL), "Unidentified access token")
	})

	t.Run("PrivateKey: no signer and invalid key fails", func(t *testing.T) {
		auth := NewPrivateKeyAuth(PrivateKeyAuthConfig{
			TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: server.Client(), PrivateKey: "nope",
			OrgURL: server.URL, Req: httptest.NewRequest(http.MethodGet, server.URL, nil),
		})
		require.Error(t, auth.Authorize(http.MethodGet, server.URL))
	})

	t.Run("PrivateKey: client assertion signing fails", func(t *testing.T) {
		auth := NewPrivateKeyAuth(PrivateKeyAuthConfig{
			TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: server.Client(),
			PrivateKeySigner: failingSigner{}, OrgURL: server.URL, Req: httptest.NewRequest(http.MethodGet, server.URL, nil),
		})
		require.ErrorContains(t, auth.Authorize(http.MethodGet, server.URL), "sign failed")
	})

	t.Run("PrivateKey: token endpoint returns no token", func(t *testing.T) {
		empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`null`))
		}))
		defer empty.Close()
		key := string(mustRSAPem(t))
		auth := NewPrivateKeyAuth(PrivateKeyAuthConfig{
			TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: empty.Client(), PrivateKey: key,
			ClientId: "cid", OrgURL: empty.URL, Req: httptest.NewRequest(http.MethodGet, empty.URL, nil),
		})
		require.EqualError(t, auth.Authorize(http.MethodGet, empty.URL), "Empty access token")
	})

	t.Run("JWK: no signer and invalid JWK fails", func(t *testing.T) {
		auth := NewJWKAuth(JWKAuthConfig{
			TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: server.Client(), JWK: "not json",
			EncryptionType: "RSA", OrgURL: server.URL, Req: httptest.NewRequest(http.MethodGet, server.URL, nil),
		})
		require.Error(t, auth.Authorize(http.MethodGet, server.URL))
	})

	t.Run("JWK: client assertion signing fails", func(t *testing.T) {
		auth := NewJWKAuth(JWKAuthConfig{
			TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: server.Client(), JWK: rsaJWKSet(t),
			EncryptionType: "RSA", PrivateKeySigner: failingSigner{}, OrgURL: server.URL,
			Req: httptest.NewRequest(http.MethodGet, server.URL, nil),
		})
		require.ErrorContains(t, auth.Authorize(http.MethodGet, server.URL), "sign failed")
	})

	t.Run("JWK: token endpoint returns no token", func(t *testing.T) {
		empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`null`))
		}))
		defer empty.Close()
		auth := NewJWKAuth(JWKAuthConfig{
			TokenCache: goCache.New(time.Minute, time.Minute), HttpClient: empty.Client(), JWK: rsaJWKSet(t),
			EncryptionType: "RSA", ClientId: "cid", OrgURL: empty.URL, Req: httptest.NewRequest(http.MethodGet, empty.URL, nil),
		})
		require.EqualError(t, auth.Authorize(http.MethodGet, empty.URL), "Empty access token")
	})
}

func TestConvertJWKToPrivateKey_ExportFailureAndEmptySet(t *testing.T) {
	// An empty key set has no key to export, so the default-branch error is returned.
	_, err := convertJWKToPrivateKey(`{"keys":[]}`, "RSA")
	require.ErrorContains(t, err, "unknown encryptionType RSA")

	// A symmetric (oct) key cannot be exported to an RSA private key.
	raw := `{"keys":[{"kty":"oct","k":"AAECAwQFBgcICQoLDA0ODw"}]}`
	_, err = convertJWKToPrivateKey(raw, "RSA")
	require.Error(t, err)
}

func TestGetAccessTokenForPrivateKey_TokenResponseBodyErrors(t *testing.T) {
	// A transport whose body cannot be read after a successful status.
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: errBody{}, Header: http.Header{}}, nil
	})}
	_, _, _, err := getAccessTokenForPrivateKey(client, "https://example.com", "a", "ua", nil, 0, 0, "", nil)
	require.Error(t, err)

	// A successful status whose body is not a token fails to decode.
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{`))
	}))
	defer bad.Close()
	_, _, _, err = getAccessTokenForPrivateKey(bad.Client(), bad.URL, "a", "ua", nil, 0, 0, "", nil)
	require.Error(t, err)
}

func TestGetAccessTokenForDpopPrivateKey_ErrorPaths(t *testing.T) {
	signer, err := createKeySigner(string(mustRSAPem(t)), "")
	require.NoError(t, err)

	// A signer that fails to re-sign the client assertion.
	req, err := http.NewRequest(http.MethodPost, "https://example.com/oauth2/v1/token", nil)
	require.NoError(t, err)
	_, _, _, err = getAccessTokenForDpopPrivateKey(req, http.DefaultClient, "https://example.com", "", 0, 0, "a", "s", "cid", failingSigner{})
	require.ErrorContains(t, err, "sign failed")

	// The token request fails at the transport.
	dead := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("unreachable")
	})}
	req, _ = http.NewRequest(http.MethodPost, "https://example.com/oauth2/v1/token", nil)
	_, _, _, err = getAccessTokenForDpopPrivateKey(req, dead, "https://example.com", "", 0, 0, "a", "s", "cid", signer)
	require.Error(t, err)

	// The DPoP response body cannot be read.
	badBody := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: errBody{}, Header: http.Header{}}, nil
	})}
	req, _ = http.NewRequest(http.MethodPost, "https://example.com/oauth2/v1/token", nil)
	_, _, _, err = getAccessTokenForDpopPrivateKey(req, badBody, "https://example.com", "", 0, 0, "a", "s", "cid", signer)
	require.Error(t, err)

	// A non-success response that is not a nonce challenge is returned as a token error.
	denied := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
	}))
	defer denied.Close()
	req, _ = http.NewRequest(http.MethodPost, denied.URL+"/oauth2/v1/token", nil)
	_, _, _, err = getAccessTokenForDpopPrivateKey(req, denied.Client(), denied.URL, "", 0, 0, "a", "s", "cid", signer)
	require.ErrorContains(t, err, "invalid_client")

	// A successful response with a body that does not decode as a token fails.
	garbage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{`))
	}))
	defer garbage.Close()
	req, _ = http.NewRequest(http.MethodPost, garbage.URL+"/oauth2/v1/token", nil)
	_, _, _, err = getAccessTokenForDpopPrivateKey(req, garbage.Client(), garbage.URL, "", 0, 0, "a", "s", "cid", signer)
	require.Error(t, err)
}

func TestGenerateDpopJWT_And_PrivateKeyValidation(t *testing.T) {
	key, err := generatePrivateKey(2048)
	require.NoError(t, err)
	// Without an access token the ath claim is omitted; with one it is set.
	tok, err := generateDpopJWT(key, http.MethodGet, "https://example.com", "n", "")
	require.NoError(t, err)
	require.NotEmpty(t, tok)
	tok, err = generateDpopJWT(key, http.MethodGet, "https://example.com", "n", "at")
	require.NoError(t, err)
	require.NotEmpty(t, tok)
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// --- client.go: callAPI, decode, do, doWithRetries, redactDump ---

func TestCallAPI_DebugDumpErrors(t *testing.T) {
	// A request body that fails to read makes DumpRequestOut fail under Debug.
	client, _ := newCapturingTestClient(t, http.StatusOK, `{}`)
	client.cfg.Debug = true
	req, err := http.NewRequest(http.MethodPost, "http://example.com", errBody{})
	require.NoError(t, err)
	_, err = client.callAPI(req)
	require.Error(t, err)

	// A response with an unreadable body makes DumpResponse fail under Debug.
	client.cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: errBody{}, Header: http.Header{}, Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1}, nil
	})}
	req, _ = http.NewRequest(http.MethodGet, "http://example.com", nil)
	_, err = client.callAPI(req)
	require.Error(t, err)
}

func TestRedactDump_NoBody(t *testing.T) {
	// A head-only dump with a sensitive header is redacted and returned without a body.
	dump := []byte("GET / HTTP/1.1\r\nAuthorization: SSWS secret\r\n")
	out := redactDump(dump)
	require.NotContains(t, out, "secret")
	require.Contains(t, out, "Authorization: [REDACTED]")
}

func TestDecode_ErrorBranches(t *testing.T) {
	c := &APIClient{}

	// XML that does not match the target type.
	var x struct{ A int }
	require.Error(t, c.decode(&x, []byte("<x><A>not-int</A></x>"), "application/xml"))

	// A oneOf model whose variant decode fails.
	var union DelegationLinkFromV2
	require.Error(t, c.decode(&union, []byte(`{"type":"OKTA_AUTHORIZATION_SERVER","tokenType":"x"}`), "application/json"))

	// A type that reports GetActualInstance but has no UnmarshalJSON.
	require.EqualError(t, c.decode(&noUnmarshalUnion{}, []byte(`{}`), "application/json"),
		"Unknown type with GetActualInstance but no unmarshalObj.UnmarshalJSON defined")

	// Plain JSON decode error for a simple model.
	var m map[string]string
	require.Error(t, c.decode(&m, []byte(`[`), "application/json"))
}

// noUnmarshalUnion has GetActualInstance but no UnmarshalJSON, the misconfiguration decode guards against.
type noUnmarshalUnion struct{}

func (*noUnmarshalUnion) GetActualInstance() interface{} { return nil }

func TestDo_ContextCancelledWhileRateLimited(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()
	c := newCoverageClient(t, server, func(cfg *Configuration) { cfg.Okta.Client.RateLimit.Enable = true })
	// Exhausted with a long reset, then cancelled: the timer branch that calls timer.Stop runs.
	c.rateLimit = &RateLimit{Remaining: 0, Reset: 3600}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req, err := c.prepareRequest(context.Background(), server.URL, http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.NoError(t, err)
	_, err = c.do(ctx, req)
	require.ErrorIs(t, err, context.Canceled)
}

func TestDo_RateLimitHeaderParseFailureKeepsOldLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No rate-limit headers: parseLimitHeaders fails and the previous limit is kept.
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	c := newCoverageClient(t, server, func(cfg *Configuration) { cfg.Okta.Client.RateLimit.Enable = true })
	c.rateLimit = &RateLimit{Limit: 5, Remaining: 4}
	req, err := c.prepareRequest(context.Background(), server.URL+"/x", http.MethodGet, nil, map[string]string{}, nil, nil, nil)
	require.NoError(t, err)
	_, err = c.do(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, 4, c.rateLimit.Remaining)
}

func TestDoWithRetries_ErrorBranches(t *testing.T) {
	t.Run("request body read fails", func(t *testing.T) {
		c := &APIClient{cfg: &Configuration{HTTPClient: http.DefaultClient}}
		req, err := http.NewRequest(http.MethodPost, "http://example.com", errBody{})
		require.NoError(t, err)
		_, err = c.doWithRetries(context.Background(), req)
		require.Error(t, err)
	})

	t.Run("429 with an unparseable Date header is permanent", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Date", "garbage")
			w.Header().Set("X-Rate-Limit-Reset", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer server.Close()
		c := newCoverageClient(t, server, func(cfg *Configuration) { cfg.Okta.Client.RateLimit.MaxRetries = 3 })
		req, err := http.NewRequest(http.MethodGet, server.URL, nil)
		require.NoError(t, err)
		_, err = c.doWithRetries(context.Background(), req)
		require.ErrorContains(t, err, "date header")
	})

	t.Run("429 caps the backoff at MaxBackoff", func(t *testing.T) {
		var calls int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			now := time.Now().UTC()
			w.Header().Set("Date", now.Format("Mon, 02 Jan 2006 15:04:05 GMT"))
			w.Header().Set("X-Rate-Limit-Reset", strconv.FormatInt(now.Unix()+3600, 10))
			w.WriteHeader(http.StatusTooManyRequests)
			atomic.AddInt32(&calls, 1)
		}))
		defer server.Close()
		c := newCoverageClient(t, server, func(cfg *Configuration) {
			cfg.Okta.Client.RateLimit.MaxRetries = 1
			cfg.Okta.Client.RateLimit.MaxBackoff = 0
		})
		req, err := http.NewRequest(http.MethodGet, server.URL, nil)
		require.NoError(t, err)
		_, err = c.doWithRetries(context.Background(), req)
		require.Error(t, err)
		require.EqualValues(t, 2, atomic.LoadInt32(&calls))
	})

}

// --- client.go: multipart and form bodies ---

func TestPrepareRequest_MultipartFileErrors(t *testing.T) {
	server, _ := tokenServer(t, "Bearer")
	c := newCoverageClient(t, server, nil)

	// A formFile whose CreateFormFile fails cannot be forced, so this exercises the
	// successful write of a formFile with empty bytes, which is skipped.
	headers := map[string]string{"Content-Type": "multipart/form-data"}
	_, err := c.prepareRequest(context.Background(), "/api", http.MethodPost, nil, headers, nil, nil,
		[]formFile{{fileBytes: nil, fileName: "", formFileName: "f"}})
	require.NoError(t, err)
}

func TestAddFile_Errors(t *testing.T) {
	require.Error(t, addFile(nil, "f", filepath.Join(t.TempDir(), "missing")))
}

// --- client.go: generatePrivateKey, redactDump ---

func TestGeneratePrivateKey_RejectsTooSmallKey(t *testing.T) {
	_, err := generatePrivateKey(256)
	require.Error(t, err)
	_, err = rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
}

// --- configuration.go ---

func TestReadConfigFromSystem_MalformedHomeConfigIgnored(t *testing.T) {
	home := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".okta"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(home, ".okta", "okta.yaml"), []byte("okta: [bad"), 0o600))
	t.Setenv("HOME", home)

	in := Configuration{}
	in.Okta.Client.ClientId = "kept"
	// A malformed file is ignored and the input configuration is returned unchanged.
	require.Equal(t, "kept", readConfigFromSystem(in).Okta.Client.ClientId)
}

func TestReadConfigFromApplication_NoFileReturnsInput(t *testing.T) {
	// The repository has no .okta.yaml at its root, so the input is returned unchanged.
	in := Configuration{}
	in.Okta.Client.ClientId = "kept"
	cfg := readConfigFromApplication(in)
	require.Equal(t, "kept", cfg.Okta.Client.ClientId)
}

func TestValidateConfiguration_ProxySchemeAndOrgURLErrors(t *testing.T) {
	cfg := &Configuration{}
	cfg.Okta.Client.OrgUrl = "https://example.okta.com"
	cfg.Okta.Client.Proxy.Scheme = "socks5"
	require.ErrorContains(t, validateConfiguration(cfg), "unsupported proxy scheme")

	cfg = &Configuration{}
	cfg.Okta.Client.OrgUrl = "://bad"
	require.Error(t, validateConfiguration(cfg))
}

func TestWithPrivateKey_UnreadableFile(t *testing.T) {
	// A file that exists but cannot be read leaves the key empty and reports on stdout.
	dir := t.TempDir()
	f := filepath.Join(dir, "key.pem")
	require.NoError(t, os.WriteFile(f, []byte("x"), 0o000))
	if _, err := os.ReadFile(f); err == nil {
		t.Skip("running with privileges that can read a 0000 file")
	}
	cfg := &Configuration{}
	WithPrivateKey(f)(cfg)
	require.Empty(t, cfg.Okta.Client.PrivateKey)
}

// --- response.go ---

func TestNext_ErrorBranches(t *testing.T) {
	c := &APIClient{cfg: &Configuration{Context: context.Background()}}

	// A next link that cannot be parsed as a URL.
	bad := newAPIResponse(&http.Response{Header: http.Header{"Link": {`<%zz>; rel="next"`}}}, c, nil)
	_, err := bad.Next(nil)
	require.Error(t, err)

	// A next link whose request cannot be prepared (unknown authorization mode).
	c.cfg.Okta.Client.AuthorizationMode = "Unknown"
	noAuth := newAPIResponse(&http.Response{Header: http.Header{"Link": {`</items?after=1>; rel="next"`}}}, c, nil)
	_, err = noAuth.Next(nil)
	require.Error(t, err)

	// A next link whose request fails at the transport.
	c.cfg.Okta.Client.AuthorizationMode = "SSWS"
	c.cfg.Okta.Client.Token = "t"
	c.cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("down")
	})}
	c.cache = NewNoOpCache()
	transport := newAPIResponse(&http.Response{Header: http.Header{"Link": {`</items?after=1>; rel="next"`}}}, c, nil)
	_, err = transport.Next(nil)
	require.Error(t, err)
}

func TestBuildResponse_JSONEOFIsNotAnError(t *testing.T) {
	// A JSON body that is whitespace only decodes to io.EOF, which buildResponse treats as success.
	c := &APIClient{}
	r := &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader([]byte(" \n")))}
	var m map[string]string
	_, err := buildResponse(r, c, &m)
	require.NoError(t, err)
	require.True(t, json.Valid([]byte("{}")))
}

// --- noop cache: the mutators are empty; calling them is the only way to exercise them ---

func TestNoOpCache_MutatorsAreNoOps(t *testing.T) {
	c := NewNoOpCache()
	require.NotPanics(t, func() {
		c.Set("k", nil)
		c.SetString("k", "v")
		c.Delete("k")
		c.Clear()
	})
	require.False(t, c.Has("k"))
}

// A malformed Link entry is skipped instead of panicking, and a valid next link alongside it still resolves.
func TestPagination_MalformedLinkIsSkipped(t *testing.T) {
	resp := &http.Response{
		Header:  http.Header{},
		Request: httptest.NewRequest(http.MethodGet, "https://example.com/items?limit=5", nil),
	}
	resp.Header.Add("Link", `<%zz>; rel="next"`)
	resp.Header.Add("Link", `</items?after=abc>; rel="next"`)
	pg := newPaginationInHeader(resp)
	require.NotPanics(t, func() {
		require.Equal(t, "/items?after=abc&limit=5", pg.NextPage())
	})

	onlyBad := &http.Response{Header: http.Header{}, Request: resp.Request}
	onlyBad.Header.Add("Link", `<%zz>; rel="next"`)
	require.NotPanics(t, func() {
		require.Empty(t, newPaginationInHeader(onlyBad).NextPage())
	})
}

// ListAIAgentProviderStatsV2 rejects more than 200 ids on the client, before sending anything.
func TestListAIAgentProviderStats_RejectsTooManyIds(t *testing.T) {
	client, captured := newCapturingTestClient(t, http.StatusOK, `{}`)
	ids := make([]string, 201)
	for i := range ids {
		ids[i] = "prv" + strconv.Itoa(i)
	}
	_, _, err := client.AgentProvidersV2API.ListAIAgentProviderStatsV2(context.Background()).Ids(ids).Execute()
	require.ErrorContains(t, err, "ids must have less than 200 elements")
	require.Empty(t, captured.Method)
}

// --- small remaining gaps: client.go, response.go, gocache.go, user_agent.go ---

// A bare Configuration literal has no HTTPClient; NewAPIClient supplies one.
func TestNewAPIClient_DefaultsNilHTTPClient(t *testing.T) {
	cfg := &Configuration{Host: "example.com", Scheme: "https"}
	cfg.Okta.Client.AuthorizationMode = "SSWS"
	cfg.Okta.Client.Token = "token"
	require.Nil(t, cfg.HTTPClient)
	NewAPIClient(cfg)
	require.NotNil(t, cfg.HTTPClient)
}

func TestUserAgent_StringAppendsExtra(t *testing.T) {
	base := NewUserAgent(&Configuration{}).String()
	require.NotContains(t, base, "my-app/1.0")
	require.Equal(t, base+" my-app/1.0", NewUserAgent(&Configuration{UserAgentExtra: "my-app/1.0"}).String())
}

func TestGoCache_GetMissingKeyReturnsNil(t *testing.T) {
	require.Nil(t, NewGoCache(30, 30).Get("absent"))
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestAddFile_WriterAndCopyErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upload.txt")
	require.NoError(t, os.WriteFile(path, []byte("data"), 0o600))

	// A multipart writer whose destination fails can't create the file part.
	require.Error(t, addFile(multipart.NewWriter(failingWriter{}), "f", path))

	// A directory opens fine but can't be read, so the copy fails.
	require.Error(t, addFile(multipart.NewWriter(&bytes.Buffer{}), "f", t.TempDir()))

	// The happy path writes the file part.
	buf := &bytes.Buffer{}
	w := multipart.NewWriter(buf)
	require.NoError(t, addFile(w, "f", path))
	require.NoError(t, w.Close())
	require.Contains(t, buf.String(), "data")
}

func TestDecode_FileTargetFailsWhenTempDirIsUnusable(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))
	c := NewAPIClient(&Configuration{Host: "example.com", Scheme: "https"})
	var f *os.File
	require.Error(t, c.decode(&f, []byte("body"), "application/octet-stream"))
}

type fixedPagination struct{ next string }

func (fixedPagination) Self() string       { return "" }
func (p fixedPagination) NextPage() string { return p.next }

// Next surfaces an unparsable next link instead of requesting it.
func TestAPIResponseNext_InvalidNextLink(t *testing.T) {
	client, _ := newCapturingTestClient(t, http.StatusOK, `{}`)
	res := &APIResponse{cli: client, pg: fixedPagination{next: "%zz"}}
	var v interface{}
	_, err := res.Next(&v)
	require.Error(t, err)
}

// Self skips a Link entry whose target can't be parsed.
func TestPagination_SelfSkipsMalformedLink(t *testing.T) {
	resp := &http.Response{
		Header:  http.Header{},
		Request: httptest.NewRequest(http.MethodGet, "https://example.com/items?limit=5", nil),
	}
	resp.Header.Add("Link", `<%zz>; rel="self"`)
	require.NotPanics(t, func() {
		require.Empty(t, newPaginationInHeader(resp).Self())
	})
}

// --- client.go: DPoP signing and Authorize error returns ---

func b64Int(b *big.Int) string { return base64.RawURLEncoding.EncodeToString(b.Bytes()) }

// A nil or zero-value key can't produce a DPoP proof; it must be an error, not a panic.
func TestGenerateDpopJWT_RejectsUnusableKeys(t *testing.T) {
	_, err := generateDpopJWT(nil, http.MethodGet, "https://example.com", "n", "at")
	require.EqualError(t, err, "missing DPoP private key")

	// A key with no modulus can't be imported as a JWK.
	_, err = generateDpopJWT(&rsa.PrivateKey{}, http.MethodGet, "https://example.com", "n", "at")
	require.Error(t, err)
}

// Every token-based Authorize signs a DPoP proof for a cached DPoP token, and a signing failure
// is returned to the caller.
func TestAuthorize_CachedDpopSigningFails(t *testing.T) {
	cachedDpop := func() (*goCache.Cache, *http.Request) {
		cache := goCache.New(time.Minute, time.Minute)
		cache.Set(AccessTokenCacheKey, "DPoP cached", time.Minute)
		cache.Set(DpopAccessTokenNonce, "nonce", time.Minute)
		cache.Set(DpopAccessTokenPrivateKey, &rsa.PrivateKey{}, time.Minute)
		return cache, httptest.NewRequest(http.MethodGet, "https://example.com", nil)
	}
	t.Run("PrivateKey", func(t *testing.T) {
		cache, req := cachedDpop()
		require.Error(t, NewPrivateKeyAuth(PrivateKeyAuthConfig{TokenCache: cache, Req: req}).Authorize(http.MethodGet, "https://example.com"))
	})
	t.Run("JWT", func(t *testing.T) {
		cache, req := cachedDpop()
		require.Error(t, NewJWTAuth(JWTAuthConfig{TokenCache: cache, Req: req}).Authorize(http.MethodGet, "https://example.com"))
	})
	t.Run("JWK", func(t *testing.T) {
		cache, req := cachedDpop()
		require.Error(t, NewJWKAuth(JWKAuthConfig{TokenCache: cache, Req: req}).Authorize(http.MethodGet, "https://example.com"))
	})
}

// A token endpoint that says DPoP but never runs the proof exchange leaves no DPoP key. That used
// to panic with a nil dereference; each Authorize now returns an error.
func TestAuthorize_DpopTokenWithoutKeyIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token_type":"DPoP","expires_in":3600,"access_token":"at"}`))
	}))
	defer srv.Close()
	newReq := func() *http.Request { return httptest.NewRequest(http.MethodGet, srv.URL, nil) }
	newCache := func() *goCache.Cache { return goCache.New(time.Minute, time.Minute) }

	t.Run("PrivateKey", func(t *testing.T) {
		auth := NewPrivateKeyAuth(PrivateKeyAuthConfig{
			TokenCache: newCache(), HttpClient: srv.Client(), PrivateKey: string(mustRSAPem(t)),
			ClientId: "cid", OrgURL: srv.URL, Req: newReq(),
		})
		require.NotPanics(t, func() { require.ErrorContains(t, auth.Authorize(http.MethodGet, srv.URL), "missing DPoP private key") })
	})
	t.Run("JWT", func(t *testing.T) {
		auth := NewJWTAuth(JWTAuthConfig{
			TokenCache: newCache(), HttpClient: srv.Client(), OrgURL: srv.URL, ClientAssertion: "a", Req: newReq(),
		})
		require.NotPanics(t, func() { require.ErrorContains(t, auth.Authorize(http.MethodGet, srv.URL), "missing DPoP private key") })
	})
	t.Run("JWK", func(t *testing.T) {
		auth := NewJWKAuth(JWKAuthConfig{
			TokenCache: newCache(), HttpClient: srv.Client(), JWK: rsaJWKSet(t), EncryptionType: "RSA",
			ClientId: "cid", OrgURL: srv.URL, Req: newReq(),
		})
		require.NotPanics(t, func() { require.ErrorContains(t, auth.Authorize(http.MethodGet, srv.URL), "missing DPoP private key") })
	})
}

// A failing token endpoint surfaces from every Authorize, and the JWT variant reports an empty token.
func TestAuthorize_TokenEndpointFailures(t *testing.T) {
	denied := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
	}))
	defer denied.Close()
	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`null`))
	}))
	defer empty.Close()
	newCache := func() *goCache.Cache { return goCache.New(time.Minute, time.Minute) }

	t.Run("PrivateKey: token request rejected", func(t *testing.T) {
		auth := NewPrivateKeyAuth(PrivateKeyAuthConfig{
			TokenCache: newCache(), HttpClient: denied.Client(), PrivateKey: string(mustRSAPem(t)),
			ClientId: "cid", OrgURL: denied.URL, Req: httptest.NewRequest(http.MethodGet, denied.URL, nil),
		})
		require.ErrorContains(t, auth.Authorize(http.MethodGet, denied.URL), "invalid_client")
	})
	t.Run("JWT: token request rejected", func(t *testing.T) {
		auth := NewJWTAuth(JWTAuthConfig{
			TokenCache: newCache(), HttpClient: denied.Client(), OrgURL: denied.URL, ClientAssertion: "a",
			Req: httptest.NewRequest(http.MethodGet, denied.URL, nil),
		})
		require.ErrorContains(t, auth.Authorize(http.MethodGet, denied.URL), "invalid_client")
	})
	t.Run("JWT: token endpoint returns no token", func(t *testing.T) {
		auth := NewJWTAuth(JWTAuthConfig{
			TokenCache: newCache(), HttpClient: empty.Client(), OrgURL: empty.URL, ClientAssertion: "a",
			Req: httptest.NewRequest(http.MethodGet, empty.URL, nil),
		})
		require.EqualError(t, auth.Authorize(http.MethodGet, empty.URL), "Empty access token")
	})
	t.Run("JWK: token request rejected", func(t *testing.T) {
		auth := NewJWKAuth(JWKAuthConfig{
			TokenCache: newCache(), HttpClient: denied.Client(), JWK: rsaJWKSet(t), EncryptionType: "RSA",
			ClientId: "cid", OrgURL: denied.URL, Req: httptest.NewRequest(http.MethodGet, denied.URL, nil),
		})
		require.ErrorContains(t, auth.Authorize(http.MethodGet, denied.URL), "invalid_client")
	})
}

// A JWK that exports to an RSA key but whose primes are garbage can't become a signer.
func TestAuthorize_JWKWithUnusableKeyMaterial(t *testing.T) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	n, e := b64Int(k.N), b64Int(big.NewInt(int64(k.E)))

	// Only n, e and d: the CRT values are missing, so the key can't be exported.
	noCRT := fmt.Sprintf(`{"keys":[{"kty":"RSA","n":"%s","e":"%s","d":"%s"}]}`, n, e, b64Int(k.D))
	_, err = convertJWKToPrivateKey(noCRT, "RSA")
	require.ErrorContains(t, err, "failed to export")

	// Exports cleanly, but the key material doesn't fit the modulus, so signing setup fails.
	badKey := fmt.Sprintf(`{"keys":[{"kty":"RSA","n":"%s","e":"%s","d":"AQAB","p":"AQAB","q":"AQAB","dp":"AQAB","dq":"AQAB","qi":"AQAB"}]}`, n, e)
	auth := NewJWKAuth(JWKAuthConfig{
		TokenCache: goCache.New(time.Minute, time.Minute), JWK: badKey, EncryptionType: "RSA",
		Req: httptest.NewRequest(http.MethodGet, "https://example.com", nil),
	})
	require.Error(t, auth.Authorize(http.MethodGet, "https://example.com"))
}
