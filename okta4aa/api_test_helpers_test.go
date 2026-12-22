package okta4aa

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Shared fixtures and harnesses for the api_*_test.go unit tests in this package.
//
// newCapturingTestClient records a single request against a canned response.
// runListEndpointTests drives a table of listCase entries against a server that
// serves two cursor-paginated pages, and checks item decoding, cursor
// propagation via `after`, Link-header based Next() traversal, error model
// decoding, and required-property validation.

const (
	apiTestTimestamp = "2025-01-01T00:00:00.000Z"
	apiTestSelfLink  = `{"self":"https://example.okta.com/self","next":"https://example.okta.com/next"}`
)

type capturedRequest struct {
	Method string
	Path   string
	Query  url.Values
	Body   []byte
	Header http.Header
}

// newCapturingTestClient returns a client wired to a test server that records the
// incoming request and replies with the given status and JSON body.
func newCapturingTestClient(t *testing.T, status int, respBody string) (*APIClient, *capturedRequest) {
	t.Helper()
	captured := &capturedRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		captured.Method = r.Method
		captured.Path = r.URL.Path
		captured.Query = r.URL.Query()
		captured.Body = body
		captured.Header = r.Header.Clone()
		if respBody != "" {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(status)
		if respBody != "" {
			_, _ = w.Write([]byte(respBody))
		}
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
	return NewAPIClient(cfg), captured
}

func requireJSONBody(t *testing.T, captured *capturedRequest, contentType, expected string) {
	t.Helper()
	require.Equal(t, contentType, captured.Header.Get("Content-Type"))
	require.JSONEq(t, expected, string(captured.Body))
}

func listBody(items ...string) string {
	return `{"data":[` + strings.Join(items, ",") + `],"_links":` + apiTestSelfLink + `}`
}

const authServerLinkJSON = `{"created":"` + apiTestTimestamp + `","lastUpdated":"` + apiTestTimestamp + `","authorizationServer":{"id":"aus1","created":"` + apiTestTimestamp + `","lastUpdated":"` + apiTestTimestamp + `","issuer":"https://example.okta.com/oauth2/aus1","orn":"orn:aus1","status":"ACTIVE","type":"OKTA"}}`

const (
	listTestParent = "parent1"
	listTestCursor = "cursor2"
)

type listLinkStyle int

const (
	// {"self": "...", "next": "..."}
	linksFlat listLinkStyle = iota
	// {"self": {"href": "..."}, "next": {"href": "..."}}
	linksHref
	// {"self": "..."} only, no cursor pagination
	linksSelfOnly
	// no _links in the payload
	linksNone
)

type listCall func(ctx context.Context, c *APIClient, after string) (ids []string, next string, res *APIResponse, err error)

type listCase struct {
	name string
	path string
	// item is a JSON object template; %ID% is replaced with the item identifier.
	item         string
	links        listLinkStyle
	paginated    bool
	dataRequired bool
	call         listCall
}

const listAuthServerLinkItem = `{"created":"` + apiTestTimestamp + `","lastUpdated":"` + apiTestTimestamp + `","authorizationServer":{"id":"%ID%","created":"` + apiTestTimestamp + `","lastUpdated":"` + apiTestTimestamp + `","issuer":"https://example.okta.com/oauth2/%ID%","orn":"orn:%ID%","status":"ACTIVE","type":"OKTA"}}`

const listEmbeddedCounts = `"_embedded":{"counts":{"authorizationServers":1,"clientAuthSettings":0}}`

// pagedListServer serves page 1 (item "<name>-1") without an `after` cursor
// and page 2 (item "<name>-2", no next link) for after=cursor2. Page 1 also
// advertises the next page through an RFC 8288 Link header.
type pagedListServer struct {
	mu       sync.Mutex
	requests []*http.Request
}

func (s *pagedListServer) recorded() []*http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*http.Request(nil), s.requests...)
}

func listPageBody(tc listCase, baseURL, id string, withNext bool) string {
	item := strings.ReplaceAll(tc.item, "%ID%", id)
	self := baseURL + tc.path
	next := baseURL + tc.path + "?after=" + listTestCursor
	var links string
	switch tc.links {
	case linksFlat:
		if withNext {
			links = `,"_links":{"self":"` + self + `","next":"` + next + `"}`
		} else {
			links = `,"_links":{"self":"` + self + `"}`
		}
	case linksHref:
		if withNext {
			links = `,"_links":{"self":{"href":"` + self + `"},"next":{"href":"` + next + `"}}`
		} else {
			links = `,"_links":{"self":{"href":"` + self + `"}}`
		}
	case linksSelfOnly:
		links = `,"_links":{"self":"` + self + `"}`
	}
	return `{"data":[` + item + `]` + links + `}`
}

func newPagedListClient(t *testing.T, tc listCase) (*APIClient, *pagedListServer) {
	t.Helper()
	state := &pagedListServer{}
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state.mu.Lock()
		state.requests = append(state.requests, r.Clone(context.Background()))
		state.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != tc.path {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errorCode":"E0000022","errorSummary":"unexpected path ` + r.URL.Path + `"}`))
			return
		}
		switch after := r.URL.Query().Get("after"); {
		case after == "":
			if tc.paginated {
				w.Header().Set("Link", `<`+server.URL+tc.path+`?after=`+listTestCursor+`>; rel="next"`)
			}
			_, _ = w.Write([]byte(listPageBody(tc, server.URL, tc.name+"-1", tc.paginated)))
		case after == listTestCursor && tc.paginated:
			_, _ = w.Write([]byte(listPageBody(tc, server.URL, tc.name+"-2", false)))
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errorCode":"E0000001","errorSummary":"bad cursor"}`))
		}
	}))
	t.Cleanup(server.Close)
	return newListTestClient(server), state
}

func newStaticListClient(t *testing.T, status int, body string) *APIClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return newListTestClient(server)
}

func newListTestClient(server *httptest.Server) *APIClient {
	cfg := &Configuration{
		HTTPClient:    &http.Client{Timeout: 10 * time.Second},
		Host:          strings.TrimPrefix(server.URL, "http://"),
		Scheme:        "http",
		DefaultHeader: map[string]string{},
		Servers:       ServerConfigurations{{URL: server.URL}},
		Context:       context.Background(),
	}
	cfg.Okta.Client.AuthorizationMode = "SSWS"
	cfg.Okta.Client.Token = "test-token"
	return NewAPIClient(cfg)
}

func cursorFrom(t *testing.T, next string) string {
	t.Helper()
	u, err := url.Parse(next)
	require.NoError(t, err)
	return u.Query().Get("after")
}

func runListEndpointTests(t *testing.T, cases []listCase) {
	ctx := context.Background()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("decodes first page and sends a GET with JSON accept", func(t *testing.T) {
				client, state := newPagedListClient(t, tc)
				ids, next, res, err := tc.call(ctx, client, "")
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, res.StatusCode)
				require.Equal(t, []string{tc.name + "-1"}, ids)

				reqs := state.recorded()
				require.Len(t, reqs, 1)
				require.Equal(t, http.MethodGet, reqs[0].Method)
				require.Equal(t, tc.path, reqs[0].URL.Path)
				require.Contains(t, reqs[0].Header.Get("Accept"), "application/json")
				require.Equal(t, "SSWS test-token", reqs[0].Header.Get("Authorization"))
				require.Empty(t, reqs[0].URL.Query().Get("after"))

				if tc.paginated {
					require.Equal(t, listTestCursor, cursorFrom(t, next))
				} else {
					require.Empty(t, next)
				}
			})

			if tc.paginated {
				t.Run("follows the _links.next cursor via After()", func(t *testing.T) {
					client, state := newPagedListClient(t, tc)
					var all []string
					cursor := ""
					for page := 0; page < 5; page++ {
						ids, next, _, err := tc.call(ctx, client, cursor)
						require.NoError(t, err)
						all = append(all, ids...)
						if next == "" {
							break
						}
						cursor = cursorFrom(t, next)
					}
					require.Equal(t, []string{tc.name + "-1", tc.name + "-2"}, all)

					reqs := state.recorded()
					require.Len(t, reqs, 2)
					require.Equal(t, listTestCursor, reqs[1].URL.Query().Get("after"))
				})

				t.Run("follows the Link header via APIResponse.Next()", func(t *testing.T) {
					client, state := newPagedListClient(t, tc)
					_, _, res, err := tc.call(ctx, client, "")
					require.NoError(t, err)
					require.True(t, res.HasNextPage())

					var page2 map[string]interface{}
					res2, err := res.Next(&page2)
					require.NoError(t, err)
					require.Equal(t, http.StatusOK, res2.StatusCode)
					require.False(t, res2.HasNextPage())

					data, ok := page2["data"].([]interface{})
					require.True(t, ok)
					require.Len(t, data, 1)
					require.Contains(t, mustJSON(t, data[0]), tc.name+"-2")

					reqs := state.recorded()
					require.Len(t, reqs, 2)
					require.Equal(t, tc.path, reqs[1].URL.Path)
					require.Equal(t, listTestCursor, reqs[1].URL.Query().Get("after"))
				})
			} else {
				t.Run("reports no next page", func(t *testing.T) {
					client, _ := newPagedListClient(t, tc)
					_, _, res, err := tc.call(ctx, client, "")
					require.NoError(t, err)
					require.False(t, res.HasNextPage())
				})
			}

			t.Run("decodes an empty page", func(t *testing.T) {
				body := `{"data":[]}`
				switch tc.links {
				case linksFlat, linksSelfOnly:
					body = `{"data":[],"_links":{"self":"https://example.okta.com` + tc.path + `"}}`
				case linksHref:
					body = `{"data":[],"_links":{"self":{"href":"https://example.okta.com` + tc.path + `"}}}`
				}
				ids, next, _, err := tc.call(ctx, newStaticListClient(t, http.StatusOK, body), "")
				require.NoError(t, err)
				require.Empty(t, ids)
				require.Empty(t, next)
			})

			t.Run("decodes the Error model for 403", func(t *testing.T) {
				client := newStaticListClient(t, http.StatusForbidden, `{"errorCode":"E0000006","errorSummary":"You do not have permission","errorId":"oae123","errorCauses":[]}`)
				ids, _, res, err := tc.call(ctx, client, "")
				require.Error(t, err)
				require.Nil(t, ids)
				require.NotNil(t, res)
				require.Equal(t, http.StatusForbidden, res.StatusCode)

				var apiErr *GenericOpenAPIError
				require.True(t, errors.As(err, &apiErr), "expected *GenericOpenAPIError, got %T", err)
				model, ok := apiErr.Model().(Error)
				require.True(t, ok, "expected Error model, got %T", apiErr.Model())
				require.Equal(t, "E0000006", model.GetErrorCode())
				require.Equal(t, "oae123", model.GetErrorId())
				require.Contains(t, string(apiErr.Body()), "You do not have permission")
			})

			t.Run("surfaces 404 with the raw error body", func(t *testing.T) {
				client := newStaticListClient(t, http.StatusNotFound, `{"errorCode":"E0000007","errorSummary":"Not found"}`)
				_, _, res, err := tc.call(ctx, client, "")
				require.Error(t, err)
				require.Equal(t, http.StatusNotFound, res.StatusCode)

				var apiErr *GenericOpenAPIError
				require.True(t, errors.As(err, &apiErr), "expected *GenericOpenAPIError, got %T", err)
				require.Contains(t, string(apiErr.Body()), "E0000007")
			})

			t.Run("surfaces 5xx as an error", func(t *testing.T) {
				client := newStaticListClient(t, http.StatusInternalServerError, `{"errorCode":"E0000009","errorSummary":"Internal Server Error"}`)
				_, _, res, err := tc.call(ctx, client, "")
				require.Error(t, err)
				require.Equal(t, http.StatusInternalServerError, res.StatusCode)
			})

			if tc.dataRequired {
				t.Run("rejects a payload missing the required data property", func(t *testing.T) {
					client := newStaticListClient(t, http.StatusOK, `{"_links":{"self":"https://example.okta.com"}}`)
					_, _, _, err := tc.call(ctx, client, "")
					require.Error(t, err)
					require.Contains(t, err.Error(), "data")
				})
			}

			t.Run("rejects malformed JSON", func(t *testing.T) {
				client := newStaticListClient(t, http.StatusOK, `{"data":[`)
				_, _, _, err := tc.call(ctx, client, "")
				require.Error(t, err)
			})
		})
	}
}

func mustJSON(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

// requireJSONEquivalent checks that got re-encodes to the same JSON as want: every field the
// response example sends survives decoding into the SDK model and encoding back. RFC 3339
// timestamps are compared as instants, because time.Time drops a zero fraction (".000Z" -> "Z").
func requireJSONEquivalent(t *testing.T, want string, got interface{}) {
	t.Helper()
	var w, g interface{}
	require.NoError(t, json.Unmarshal([]byte(want), &w))
	require.NoError(t, json.Unmarshal([]byte(mustJSON(t, got)), &g))
	require.Equal(t, normalizeTimestamps(w), normalizeTimestamps(g))
}

func normalizeTimestamps(v interface{}) interface{} {
	switch x := v.(type) {
	case map[string]interface{}:
		for k, e := range x {
			x[k] = normalizeTimestamps(e)
		}
	case []interface{}:
		for i, e := range x {
			x[i] = normalizeTimestamps(e)
		}
	case string:
		if ts, err := time.Parse(time.RFC3339Nano, x); err == nil {
			return ts.UTC().Format(time.RFC3339Nano)
		}
	}
	return v
}
