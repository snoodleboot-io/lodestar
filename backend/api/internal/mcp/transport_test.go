package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/storage"
)

// newTestServer builds a Server over the offline stub runtime + an empty memory
// store. That is enough to exercise the wire transport (envelope, routing, tool
// dispatch); retrieval quality is covered by the query/ingest tests.
func newTestServer() *Server {
	return &Server{RT: model.NewStub(), Store: storage.NewMemory()}
}

// drive feeds newline-delimited JSON-RPC requests through ServeStdio and returns
// the decoded responses in order.
func drive(t *testing.T, lines ...string) []rpcResponse {
	t.Helper()
	var out strings.Builder
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	if err := newTestServer().ServeStdio(context.Background(), "anonymous", in, &out); err != nil {
		t.Fatalf("ServeStdio: %v", err)
	}
	var resps []rpcResponse
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if l == "" {
			continue
		}
		var r rpcResponse
		if err := json.Unmarshal([]byte(l), &r); err != nil {
			t.Fatalf("decode response %q: %v", l, err)
		}
		resps = append(resps, r)
	}
	return resps
}

func TestInitializeHandshake(t *testing.T) {
	resps := drive(t, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	if len(resps) != 1 {
		t.Fatalf("want 1 response, got %d", len(resps))
	}
	res, _ := json.Marshal(resps[0].Result)
	if !strings.Contains(string(res), protocolVersion) {
		t.Errorf("initialize result missing protocolVersion: %s", res)
	}
	if !strings.Contains(string(res), `"name":"lodestar"`) {
		t.Errorf("initialize result missing serverInfo: %s", res)
	}
}

func TestNotificationGetsNoReply(t *testing.T) {
	// initialize (id=1) then an initialized notification (no id) => exactly 1 reply.
	resps := drive(t,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
	)
	if len(resps) != 1 {
		t.Fatalf("notification must not be answered; got %d replies", len(resps))
	}
}

func TestToolsListAdvertisesBothTools(t *testing.T) {
	resps := drive(t, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	body, _ := json.Marshal(resps[0].Result)
	for _, name := range []string{"search_docs", "ask_docs"} {
		if !strings.Contains(string(body), name) {
			t.Errorf("tools/list missing %q: %s", name, body)
		}
	}
	if !strings.Contains(string(body), "inputSchema") {
		t.Errorf("tools/list missing inputSchema: %s", body)
	}
}

func TestToolsCallReturnsContent(t *testing.T) {
	resps := drive(t,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_docs","arguments":{"query":"tokens","k":3}}}`)
	if resps[0].Error != nil {
		t.Fatalf("tools/call returned protocol error: %+v", resps[0].Error)
	}
	body, _ := json.Marshal(resps[0].Result)
	if !strings.Contains(string(body), `"content"`) {
		t.Errorf("tools/call result missing content array: %s", body)
	}
}

func TestUnknownToolIsErrorContent(t *testing.T) {
	// An unknown tool is a Dispatch error -> reported as isError content, not a
	// protocol error (the JSON-RPC call itself succeeds).
	resps := drive(t,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"nope","arguments":{}}}`)
	if resps[0].Error != nil {
		t.Fatalf("tool error should be content, not protocol error: %+v", resps[0].Error)
	}
	body, _ := json.Marshal(resps[0].Result)
	if !strings.Contains(string(body), `"isError":true`) {
		t.Errorf("unknown tool should yield isError content: %s", body)
	}
}

func TestUnknownMethodIsProtocolError(t *testing.T) {
	resps := drive(t, `{"jsonrpc":"2.0","id":5,"method":"does/not/exist"}`)
	if resps[0].Error == nil || resps[0].Error.Code != codeMethodMissing {
		t.Errorf("want method-not-found error, got %+v", resps[0])
	}
}

func TestMalformedLineYieldsParseError(t *testing.T) {
	resps := drive(t, `{not json`)
	if resps[0].Error == nil || resps[0].Error.Code != codeParseError {
		t.Errorf("want parse error, got %+v", resps[0])
	}
}
