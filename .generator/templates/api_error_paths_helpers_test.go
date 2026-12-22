package okta4aa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Shared harness for the generated api_*_errors_test.go files.
//
// errorPathCase describes one operation: the error statuses its Execute declares (each one
// decodes an Error model into the returned *GenericOpenAPIError) and, when the operation returns
// a model, that a malformed 2xx body surfaces as a decode error rather than a zero value.

type errorPathCase struct {
	name        string
	codes       []int
	decodesBody bool
	call        func(ctx context.Context, c *APIClient) (*APIResponse, error)
}

const errorPathBody = `{"errorCode":"E0000001","errorSummary":"Api validation failed","errorLink":"E0000001","errorId":"oae123","errorCauses":[{"errorSummary":"field is invalid"}]}`

// newStatusTestClient returns a client whose every request gets status and body. Retries are
// disabled so a 429 surfaces immediately instead of being retried with backoff.
func newStatusTestClient(t *testing.T, status int, contentType, body string) *APIClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	cfg := &Configuration{
		HTTPClient:    &http.Client{Timeout: 10 * time.Second},
		Host:          strings.TrimPrefix(server.URL, "http://"),
		Scheme:        "http",
		DefaultHeader: map[string]string{},
		Servers:       ServerConfigurations{{URL: server.URL}},
	}
	cfg.Okta.Client.AuthorizationMode = "SSWS"
	cfg.Okta.Client.Token = "test-token"
	cfg.Okta.Client.RateLimit.MaxRetries = 0
	return NewAPIClient(cfg)
}

// newRateLimitedTestClient answers every request with a 429 carrying valid rate-limit headers, so
// the client's retry logic stops at once (MaxRetries 0) instead of failing on missing headers.
func newRateLimitedTestClient(t *testing.T) *APIClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		now := time.Now().UTC()
		w.Header().Set("Date", now.Format("Mon, 02 Jan 2006 15:04:05 GMT"))
		w.Header().Set("X-Rate-Limit-Reset", strconv.FormatInt(now.Unix(), 10))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(errorPathBody))
	}))
	t.Cleanup(server.Close)
	c := newStatusTestClient(t, http.StatusOK, "", "")
	c.cfg.Servers = ServerConfigurations{{URL: server.URL}}
	c.cfg.Host = strings.TrimPrefix(server.URL, "http://")
	c.cfg.Okta.Client.RateLimit.MaxBackoff = 1
	return c
}

func runErrorPathTests(t *testing.T, cases []errorPathCase) {
	t.Helper()
	ctx := context.Background()
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			for _, code := range tc.codes {
				code := code
				if code == http.StatusTooManyRequests {
					// The retry layer in client.do consumes 429s before Execute sees them, so the
					// "StatusCode == 429" branch Execute declares never runs: the caller gets the
					// retry error and a nil HTTP response instead of a decoded Error model.
					t.Run("429 surfaces the rate-limit retry error", func(t *testing.T) {
						res, err := tc.call(ctx, newRateLimitedTestClient(t))
						require.Error(t, err)
						require.ErrorContains(t, err, "too many requests")
						if res != nil {
							require.Nil(t, res.Response)
						}
					})
					continue
				}
				t.Run(fmt.Sprintf("%d decodes the error model", code), func(t *testing.T) {
					res, err := tc.call(ctx, newStatusTestClient(t, code, "application/json", errorPathBody))
					require.Error(t, err)
					require.NotNil(t, res)
					require.Equal(t, code, res.StatusCode)
					var apiErr *GenericOpenAPIError
					require.True(t, errors.As(err, &apiErr), "want *GenericOpenAPIError, got %T", err)
					require.JSONEq(t, errorPathBody, string(apiErr.Body()))
					model, ok := apiErr.Model().(Error)
					require.True(t, ok, "want Error model, got %T", apiErr.Model())
					require.Equal(t, "E0000001", model.GetErrorCode())
					require.Equal(t, "Api validation failed", model.GetErrorSummary())
				})
				t.Run(fmt.Sprintf("%d with an undecodable body", code), func(t *testing.T) {
					res, err := tc.call(ctx, newStatusTestClient(t, code, "application/json", `{not json`))
					require.Error(t, err)
					require.NotNil(t, res)
					var apiErr *GenericOpenAPIError
					require.True(t, errors.As(err, &apiErr), "want *GenericOpenAPIError, got %T", err)
					require.Nil(t, apiErr.Model())
				})
			}
			t.Run("undeclared status falls back to a generic error", func(t *testing.T) {
				res, err := tc.call(ctx, newStatusTestClient(t, http.StatusInternalServerError, "application/json", errorPathBody))
				require.Error(t, err)
				require.NotNil(t, res)
				require.Equal(t, http.StatusInternalServerError, res.StatusCode)
				var apiErr *GenericOpenAPIError
				require.True(t, errors.As(err, &apiErr), "want *GenericOpenAPIError, got %T", err)
				require.Nil(t, apiErr.Model())
			})
			// Each call here is built with a valid body, so it gets past client-side validation and
			// reaches the API-key-from-context branch that the optional-parameter sweep can't.
			for name, key := range map[string]APIKey{
				"API key with a prefix from the context":    {Key: "ctx-key", Prefix: "SSWS"},
				"API key without a prefix from the context": {Key: "bare-key"},
			} {
				key := key
				t.Run(name, func(t *testing.T) {
					client, captured := newCapturingTestClient(t, http.StatusInternalServerError, `{}`)
					keyCtx := context.WithValue(ctx, ContextAPIKeys, map[string]APIKey{"apiToken": key})
					_, err := tc.call(keyCtx, client)
					require.Error(t, err)
					want := key.Key
					if key.Prefix != "" {
						want = key.Prefix + " " + key.Key
					}
					require.Contains(t, captured.Header.Values("Authorization"), want)
				})
			}
			if tc.decodesBody {
				t.Run("malformed success body", func(t *testing.T) {
					_, err := tc.call(ctx, newStatusTestClient(t, http.StatusOK, "application/json", `{not json`))
					require.Error(t, err)
				})
			}
		})
	}
}

// mustDecode builds a request value of type T from JSON. The union request types (oneOf) have no
// usable zero value, so their error-path calls start from a valid spec example instead.
func mustDecode[T any](raw string) T {
	var v T
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		panic(fmt.Sprintf("decode %T: %v", v, err))
	}
	return v
}

// validResourceConnectionBody is a minimal create-connection body built with setters. The spec
// reuses the response schema (which requires id/orn/status) as this request body, so it can't be
// decoded from a request example.
func validResourceConnectionBody() ResourceConnectionV2 {
	body := NewResourceConnectionV2WithDefaults()
	body.SetActor(*NewResourceConnectionActorV2("wlp1"))
	body.SetProtocol(ResourceConnectionIdentityAssertionProtocolV2AsResourceConnectionProtocolV2(
		NewResourceConnectionIdentityAssertionProtocolV2(RESOURCECONNECTIONIDENTITYASSERTIONPROTOCOLTYPEV2_IDENTITY_ASSERTION)))
	return *body
}
