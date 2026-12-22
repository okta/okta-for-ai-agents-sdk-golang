package okta4aa

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAPIs_OptionalParameters builds every request through its API service, calls every
// optional-parameter setter on the request builder with a sample value, and executes it
// against a test server. When the request is sent, it checks that each query parameter that was set reaches the
// server, which covers the setters and the query-building branches the CRUD tests leave out.
func TestAPIs_OptionalParameters(t *testing.T) {
	client, captured := newCapturingTestClient(t, http.StatusOK, `{}`)
	clientValue := reflect.ValueOf(client).Elem()
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()

	for i := 0; i < clientValue.NumField(); i++ {
		field := clientValue.Type().Field(i)
		if !field.IsExported() || !strings.HasSuffix(field.Name, "API") {
			continue
		}
		service := clientValue.Field(i)
		for m := 0; m < service.NumMethod(); m++ {
			method := service.Type().Method(m)
			mt := method.Type
			if strings.HasSuffix(method.Name, "Execute") || mt.NumIn() == 0 || mt.In(0) != ctxType || mt.NumOut() != 1 {
				continue
			}
			t.Run(field.Name+"/"+method.Name, func(t *testing.T) {
				args := []reflect.Value{reflect.ValueOf(context.Background())}
				for a := 1; a < mt.NumIn(); a++ {
					args = append(args, reflect.ValueOf("id-"+strings.ToLower(method.Name[:3])).Convert(mt.In(a)))
				}
				req := service.Method(m).Call(args)[0]

				wantQuery := map[string]bool{}
				for s := 0; s < req.NumMethod(); s++ {
					setter := req.Type().Method(s)
					// The bound method's type, without the receiver argument.
					st := req.Method(s).Type()
					if setter.Name == "Execute" || st.NumIn() != 1 || st.NumOut() != 1 || st.Out(0) != req.Type() {
						continue
					}
					req = req.Method(s).Call([]reflect.Value{sampleValue(st.In(0), 0)})[0]
					if k := st.In(0).Kind(); k != reflect.Struct && k != reflect.Ptr {
						// Setters for Go keywords get a trailing underscore, e.g. Type_ for "type".
						wantQuery[strings.TrimSuffix(setter.Name, "_")] = true
					}
				}

				*captured = capturedRequest{}
				// The server replies {}, which most response models reject as missing required
				// properties, so the returned error is ignored; only the outgoing request matters.
				req.MethodByName("Execute").Call(nil)
				if captured.Method == "" {
					// Client-side validation (e.g. a body the sample can't satisfy) stopped the call
					// before it was sent; the setters have still been exercised.
					return
				}
				for name := range wantQuery {
					found := false
					for k := range captured.Query {
						if strings.EqualFold(strings.ReplaceAll(k, "_", ""), name) {
							found = true
						}
					}
					require.True(t, found, "query parameter for %s not sent; got %v", name, captured.Query)
				}
			})
		}
	}
}

// forEachRequest builds every request through its API service, sets every optional parameter,
// and passes the request builder to fn.
func forEachRequest(t *testing.T, client *APIClient, ctx context.Context, fn func(t *testing.T, req reflect.Value)) {
	t.Helper()
	clientValue := reflect.ValueOf(client).Elem()
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	for i := 0; i < clientValue.NumField(); i++ {
		field := clientValue.Type().Field(i)
		if !field.IsExported() || !strings.HasSuffix(field.Name, "API") {
			continue
		}
		service := clientValue.Field(i)
		for m := 0; m < service.NumMethod(); m++ {
			method := service.Type().Method(m)
			mt := method.Type
			if strings.HasSuffix(method.Name, "Execute") || mt.NumIn() == 0 || mt.In(0) != ctxType || mt.NumOut() != 1 {
				continue
			}
			t.Run(field.Name+"/"+method.Name, func(t *testing.T) {
				args := []reflect.Value{reflect.ValueOf(ctx)}
				for a := 1; a < mt.NumIn(); a++ {
					args = append(args, reflect.ValueOf("id").Convert(mt.In(a)))
				}
				fn(t, service.Method(m).Call(args)[0])
			})
		}
	}
}

func executeRequest(req reflect.Value) error {
	out := req.MethodByName("Execute").Call(nil)
	if err := out[len(out)-1]; !err.IsNil() {
		return err.Interface().(error)
	}
	return nil
}

// TestAPIs_ExecuteFailurePaths drives the branches shared by every generated Execute method
// that the per-endpoint tests don't reach: request timeouts, an invalid server selection in
// the context, API-key auth from the context, a failing prepareRequest and a transport error.
func TestAPIs_ExecuteFailurePaths(t *testing.T) {
	t.Run("API key from context and request timeout", func(t *testing.T) {
		client, captured := newCapturingTestClient(t, http.StatusOK, `{}`)
		client.cfg.Okta.Client.RequestTimeout = 30
		ctx := context.WithValue(context.Background(), ContextAPIKeys, map[string]APIKey{
			"apiToken": {Key: "ctx-key", Prefix: "SSWS"},
		})
		forEachRequest(t, client, ctx, func(t *testing.T, req reflect.Value) {
			*captured = capturedRequest{}
			_ = executeRequest(req)
			if captured.Method != "" {
				require.Contains(t, captured.Header.Values("Authorization"), "SSWS ctx-key")
			}
		})
		// A key without a prefix is sent as-is.
		ctx = context.WithValue(context.Background(), ContextAPIKeys, map[string]APIKey{"apiToken": {Key: "bare"}})
		forEachRequest(t, client, ctx, func(t *testing.T, req reflect.Value) { _ = executeRequest(req) })
	})

	t.Run("invalid server index", func(t *testing.T) {
		client, captured := newCapturingTestClient(t, http.StatusOK, `{}`)
		ctx := context.WithValue(context.Background(), ContextServerIndex, 99)
		forEachRequest(t, client, ctx, func(t *testing.T, req reflect.Value) {
			*captured = capturedRequest{}
			err := executeRequest(req)
			if err == nil || !strings.Contains(err.Error(), "out of range") {
				// Client-side validation can fail first; either way nothing is sent.
				require.Error(t, err)
			}
			require.Empty(t, captured.Method)
		})
	})

	t.Run("prepareRequest fails", func(t *testing.T) {
		client, captured := newCapturingTestClient(t, http.StatusOK, `{}`)
		client.cfg.Okta.Client.AuthorizationMode = "Unknown"
		forEachRequest(t, client, context.Background(), func(t *testing.T, req reflect.Value) {
			*captured = capturedRequest{}
			require.Error(t, executeRequest(req))
			require.Empty(t, captured.Method)
		})
	})

	t.Run("transport error", func(t *testing.T) {
		client, _ := newCapturingTestClient(t, http.StatusOK, `{}`)
		client.cfg.Okta.Client.RateLimit.MaxRetries = 0
		client.cfg.HTTPClient = &http.Client{Transport: failingTransport{}}
		forEachRequest(t, client, context.Background(), func(t *testing.T, req reflect.Value) {
			require.Error(t, executeRequest(req))
		})
	})

	t.Run("response body read error", func(t *testing.T) {
		client, _ := newCapturingTestClient(t, http.StatusOK, `{}`)
		client.cfg.HTTPClient = &http.Client{Transport: unreadableBodyTransport{}}
		forEachRequest(t, client, context.Background(), func(t *testing.T, req reflect.Value) {
			require.Error(t, executeRequest(req))
		})
	})
}

// unreadableBodyTransport returns a 200 response whose body fails to read.
type unreadableBodyTransport struct{}

func (unreadableBodyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Header: http.Header{}, Body: io.NopCloser(errReader{}), Request: r}, nil
}

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errTransportDown
}

var errTransportDown = &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
