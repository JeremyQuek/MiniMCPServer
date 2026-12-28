package mcp

import "encoding/json"

type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type InitializeParams struct {
	ProtocolVersion string         `json:"protocolVersion"`
	Capabilities    map[string]any `json:"capabilities"`
	ClientInfo      ClientInfo     `json:"clientInfo"`
}

type MCPToolCall struct {
	Name string         `json:"name"`
	Args map[string]any `json:"arguments"`
}

type MCPRequest struct {
	JsonRPC string      `json:"jsonrpc"`
	Id      any          `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  json.RawMessage `json:"params"`
}
