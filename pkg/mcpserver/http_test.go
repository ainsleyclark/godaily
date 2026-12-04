// Copyright (c) 2026 godaily (Ainsley Clark) All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	mockdigest "github.com/ainsleyclark/godaily/pkg/mocks/digest"
	mockengagement "github.com/ainsleyclark/godaily/pkg/mocks/engagement"
	mocknews "github.com/ainsleyclark/godaily/pkg/mocks/news"
)

// newHTTPServer serves a GoDaily MCP server with no-op mock repositories
// over HTTPHandler.
func newHTTPServer(t *testing.T) *httptest.Server {
	t.Helper()

	ctrl := gomock.NewController(t)
	srv := httptest.NewServer(HTTPHandler(New(Deps{
		Issues:        mockdigest.NewMockIssueRepository(ctrl),
		Items:         mocknews.NewMockItemRepository(ctrl),
		Metrics:       mockengagement.NewMockMetricsRepository(ctrl),
		EmailEvents:   mockengagement.NewMockEmailEventRepository(ctrl),
		SocialMetrics: mockengagement.NewMockSocialMetricRepository(ctrl),
	})))
	t.Cleanup(srv.Close)
	return srv
}

// methodRecorder records the Mcp-Method header of every request it sends.
type methodRecorder struct {
	mu      sync.Mutex
	methods []string
}

func (m *methodRecorder) RoundTrip(r *http.Request) (*http.Response, error) {
	m.mu.Lock()
	m.methods = append(m.methods, r.Header.Get("Mcp-Method"))
	m.mu.Unlock()
	return http.DefaultTransport.RoundTrip(r)
}

func (m *methodRecorder) seen() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.methods...)
}

func TestHTTPHandler_ClientDoesNotOpenListenStream(t *testing.T) {
	t.Parallel()

	srv := newHTTPServer(t)
	rec := &methodRecorder{}

	// A client that wants tool-list updates opens subscriptions/listen
	// whenever the server advertises tools.listChanged.
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, &mcp.ClientOptions{
		ToolListChangedHandler: func(context.Context, *mcp.ToolListChangedRequest) {},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   srv.URL,
		HTTPClient: &http.Client{Transport: rec},
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	res, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	assert.Len(t, res.Tools, len(wantTools))
	assert.NotContains(t, rec.seen(), methodSubscriptionsListen)
}

func TestHTTPHandler_RejectsListen(t *testing.T) {
	t.Parallel()

	tt := map[string]struct {
		body   string
		header string
		wantID string
	}{
		"Single request": {
			body:   `{"jsonrpc":"2.0","id":7,"method":"subscriptions/listen","params":{"notifications":{"toolsListChanged":true}}}`,
			header: methodSubscriptionsListen,
			wantID: "7",
		},
		"No Mcp-Method header": {
			body:   `{"jsonrpc":"2.0","id":"abc","method":"subscriptions/listen","params":{}}`,
			wantID: `"abc"`,
		},
		"Batch": {
			body:   `[{"jsonrpc":"2.0","id":3,"method":"subscriptions/listen","params":{}}]`,
			wantID: "3",
		},
	}

	for name, test := range tt {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv := newHTTPServer(t)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL, bytes.NewBufferString(test.body))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			if test.header != "" {
				req.Header.Set("Mcp-Method", test.header)
			}

			// Before the fix this request was held open until the client gave
			// up, so the context deadline doubles as the regression check.
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

			var got struct {
				ID    json.RawMessage `json:"id"`
				Error struct {
					Code int `json:"code"`
				} `json:"error"`
			}
			b, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(b, &got))
			assert.JSONEq(t, test.wantID, string(got.ID))
			assert.Equal(t, -32601, got.Error.Code)
		})
	}
}
