package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
)

const (
	protocolVersion = "2024-11-05"
	jsonRPCVersion  = "2.0"
)

// ToolDefinition describes an MCP tool exposed to LLM clients.
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// ToolHandler executes one MCP tool call and returns a JSON-serializable payload.
type ToolHandler func(ctx context.Context, args json.RawMessage) (any, error)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Server implements a minimal JSON-RPC 2.0 MCP server over stdio.
type Server struct {
	name     string
	version  string
	defs     []ToolDefinition
	handlers map[string]ToolHandler
}

// NewServer creates an MCP server with the given server identity.
func NewServer(name, version string) *Server {
	return &Server{
		name:     name,
		version:  version,
		handlers: make(map[string]ToolHandler),
	}
}

// Register adds a tool definition and its handler to the server.
func (s *Server) Register(def ToolDefinition, handler ToolHandler) {
	s.defs = append(s.defs, def)
	s.handlers[def.Name] = handler
}

// Definitions returns all registered MCP tool definitions.
func (s *Server) Definitions() []ToolDefinition {
	out := make([]ToolDefinition, len(s.defs))
	copy(out, s.defs)
	return out
}

// Serve reads line-delimited JSON-RPC messages from r and writes responses to w.
func (s *Server) Serve(ctx context.Context, r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(w)

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		resp, shouldReply := s.handleRawLine(ctx, line)
		if !shouldReply {
			continue
		}
		if err := enc.Encode(resp); err != nil {
			return fmt.Errorf("ecriture reponse MCP: %w", err)
		}
	}
	return scanner.Err()
}

func (s *Server) handleRawLine(ctx context.Context, line []byte) (rpcResponse, bool) {
	var req rpcRequest
	if err := json.Unmarshal(line, &req); err != nil {
		return errorResp(nil, -32700, "JSON invalide"), true
	}
	if req.ID == nil && req.Method == "notifications/initialized" {
		return rpcResponse{}, false
	}
	return s.dispatch(ctx, req), req.ID != nil
}

func (s *Server) dispatch(ctx context.Context, req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return okResp(req.ID, map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]string{"name": s.name, "version": s.version},
		})
	case "ping":
		return okResp(req.ID, map[string]any{})
	case "tools/list":
		return okResp(req.ID, map[string]any{"tools": s.defs})
	case "tools/call":
		return s.handleToolCall(ctx, req.ID, req.Params)
	default:
		return errorResp(req.ID, -32601, fmt.Sprintf("methode inconnue: %s", req.Method))
	}
}

func (s *Server) handleToolCall(ctx context.Context, id any, params json.RawMessage) rpcResponse {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil {
		return errorResp(id, -32602, "parametres tools/call invalides")
	}
	handler, ok := s.handlers[call.Name]
	if !ok {
		return errorResp(id, -32602, fmt.Sprintf("outil inconnu: %s", call.Name))
	}
	result, err := handler(ctx, call.Arguments)
	if err != nil {
		return okResp(id, toolErrorResult(err.Error()))
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return okResp(id, toolErrorResult(err.Error()))
	}
	return okResp(id, map[string]any{
		"content": []map[string]string{{"type": "text", "text": string(encoded)}},
	})
}

func okResp(id, result any) rpcResponse {
	return rpcResponse{JSONRPC: jsonRPCVersion, ID: id, Result: result}
}

func errorResp(id any, code int, msg string) rpcResponse {
	return rpcResponse{JSONRPC: jsonRPCVersion, ID: id, Error: &rpcError{Code: code, Message: msg}}
}

func toolErrorResult(msg string) map[string]any {
	return map[string]any{
		"isError": true,
		"content": []map[string]string{{"type": "text", "text": msg}},
	}
}
