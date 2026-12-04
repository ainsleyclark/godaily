// Copyright (c) 2026 godaily (Ainsley Clark) All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mcpserver

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// methodSubscriptionsListen is the SEP-2575 method that opens a long-lived
// notification stream. GoDaily has nothing to push, so it is refused.
const methodSubscriptionsListen = "subscriptions/listen"

// HTTPHandler serves s over the MCP Streamable HTTP transport.
//
// The handler is stateless and answers with plain JSON rather than an SSE
// stream. That suits Vercel's serverless runtime, where consecutive requests
// from one client may land on different instances and long-lived streams are
// cut off: every POST carries a complete JSON-RPC exchange, no session state
// is kept between requests, and GET/DELETE return 405. GoDaily's tools never
// call back into the client, so nothing is lost by running stateless.
//
// "subscriptions/listen" requests are rejected before they reach the SDK,
// which would otherwise hold them open as an SSE stream until the function
// hit maxDuration (see capabilities).
//
// Authentication is not handled here; callers wrap the handler (see
// plugs.MCPAuth in pkg/api/mux).
func HTTPHandler(s *mcp.Server) http.Handler {
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return s
	}, &mcp.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
		Logger:       slog.Default(),
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := listenRequest(r); ok {
			rejectListen(w, id)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// listenRequest reports whether r is a subscriptions/listen call and, if so,
// returns its JSON-RPC ID. The body is restored so the SDK can read it.
func listenRequest(r *http.Request) (json.RawMessage, bool) {
	if r.Method != http.MethodPost || r.Body == nil {
		return nil, false
	}
	body, err := io.ReadAll(r.Body)
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		return nil, false
	}

	type call struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
	}
	var calls []call
	if trimmed := bytes.TrimSpace(body); len(trimmed) > 0 && trimmed[0] == '[' {
		if json.Unmarshal(trimmed, &calls) != nil {
			return nil, false
		}
	} else {
		var c call
		if json.Unmarshal(trimmed, &c) != nil {
			return nil, false
		}
		calls = []call{c}
	}

	for _, c := range calls {
		if c.Method == methodSubscriptionsListen {
			return c.ID, true
		}
	}
	return nil, r.Header.Get("Mcp-Method") == methodSubscriptionsListen
}

// rejectListen answers a subscriptions/listen call immediately with a
// JSON-RPC "method not found" error.
func rejectListen(w http.ResponseWriter, id json.RawMessage) {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error": map[string]any{
			"code":    -32601,
			"message": "subscriptions/listen is not supported: GoDaily's tools never change",
		},
	})
}
