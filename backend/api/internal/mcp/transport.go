// MCP stdio wire transport (LDS-26 follow-up). Binds the existing tool layer
// (Server.Dispatch) to a real JSON-RPC 2.0 stream so an MCP client (e.g. a coding
// agent) can drive search_docs / ask_docs over stdio.
//
// Framing is newline-delimited JSON per the MCP stdio transport. There is no new
// dependency: the wire boundary is Server.ServeStdio, so an official MCP SDK can
// later replace this file without touching Dispatch or the retrieval/ACL path.

package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
)

const (
	protocolVersion = "2024-11-05"
	jsonrpcVersion  = "2.0"
)

// JSON-RPC error codes (subset of the spec used here).
const (
	codeParseError    = -32700
	codeInvalidParams = -32602
	codeMethodMissing = -32601
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"` // absent => notification
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ServeStdio runs the MCP server over r/w as newline-delimited JSON-RPC 2.0,
// authenticating every tool call as identity (a stdio MCP server is launched per
// user, so identity is fixed for the session). It returns when r is exhausted.
func (s *Server) ServeStdio(ctx context.Context, identity string, r io.Reader, w io.Writer) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024) // allow large tool payloads
	enc := json.NewEncoder(w)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(errorResponse(nil, codeParseError, "parse error"))
			continue
		}
		resp, respond := s.handle(ctx, identity, req)
		if !respond {
			continue // notification: no reply
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return sc.Err()
}

// handle routes one request. The bool is false for notifications (no reply).
func (s *Server) handle(ctx context.Context, identity string, req rpcRequest) (rpcResponse, bool) {
	isNotification := len(req.ID) == 0
	switch req.Method {
	case "initialize":
		return ok(req.ID, map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "lodestar", "version": "0.0.1"},
		}), !isNotification
	case "notifications/initialized", "notifications/cancelled":
		return rpcResponse{}, false
	case "ping":
		return ok(req.ID, map[string]any{}), !isNotification
	case "tools/list":
		return ok(req.ID, map[string]any{"tools": s.toolSchemas()}), !isNotification
	case "tools/call":
		return s.callTool(ctx, identity, req), !isNotification
	default:
		if isNotification {
			return rpcResponse{}, false
		}
		return errorResponse(req.ID, codeMethodMissing, "method not found: "+req.Method), true
	}
}

// callTool routes tools/call to Dispatch. A tool error is reported as MCP
// isError content (not a protocol-level error), per the MCP tool contract.
func (s *Server) callTool(ctx context.Context, identity string, req rpcRequest) rpcResponse {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return errorResponse(req.ID, codeInvalidParams, "invalid params")
	}
	res, err := s.Dispatch(ctx, identity, p.Name, p.Arguments)
	if err != nil {
		return ok(req.ID, toolContent(err.Error(), true))
	}
	payload, _ := json.MarshalIndent(res, "", "  ")
	return ok(req.ID, toolContent(string(payload), false))
}

// toolSchemas advertises the tools with JSON-Schema input, derived from Tools()
// so names/descriptions have a single source of truth.
func (s *Server) toolSchemas() []map[string]any {
	schemas := map[string]map[string]any{
		"search_docs": {
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Search query"},
				"k":     map[string]any{"type": "integer", "description": "Max results (default 6)"},
			},
			"required": []string{"query"},
		},
		"ask_docs": {
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Question to answer"},
			},
			"required": []string{"query"},
		},
	}
	out := make([]map[string]any, 0, len(s.Tools()))
	for _, t := range s.Tools() {
		out = append(out, map[string]any{
			"name":        t.Name,
			"description": t.Description,
			"inputSchema": schemas[t.Name],
		})
	}
	return out
}

func toolContent(text string, isError bool) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": isError,
	}
}

func ok(id json.RawMessage, result any) rpcResponse {
	return rpcResponse{JSONRPC: jsonrpcVersion, ID: id, Result: result}
}

func errorResponse(id json.RawMessage, code int, msg string) rpcResponse {
	return rpcResponse{JSONRPC: jsonrpcVersion, ID: id, Error: &rpcError{Code: code, Message: msg}}
}
