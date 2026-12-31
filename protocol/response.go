package mcp

type ResultMap map[string]any

type ErrorMap struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    map[any]any `json:"data,omitempty"`
}

type MCPResponse struct {
	JsonRPC string    `json:"jsonrpc"`
	Id      any    `json:"id"`
	Result  ResultMap `json:"result,omitzero"`
	Error   *ErrorMap  `json:"error,omitzero"`
}

var InitResponse = ResultMap{
	"protocolVersion": "2025-11-25",
	"capabilities":    map[string]any{"tools": map[string]any{}},
	"serverInfo":      map[string]any{"name": "my-server", "version": "0.1.0"},
}

func NewMCPResponse(id any) *MCPResponse{
	return &MCPResponse{
		JsonRPC:JsonRPCVersion, 
		Id: id, 
		Result:nil,
		Error: nil}
}

