package mcp

const (
	//Result type
	// ResultComplete = "complete"
	// InputRequired =  "input_required"

	//Error codes
	// HeaderMismatch = -32020
	// MissingRequiredClientCapability = -32021
	// UnsupportedProtocolVersion = -32022
	ParseError     = -32700 // body isn't valid JSON
	InvalidRequest = -32600 // valid JSON, but not a proper request
	MethodNotFound = -32601 // unknown method
	InvalidParams  = -32602 // bad params or unknown tool name
	InternalError  = -32603 // something broke in the server

	//Version
	JsonRPCVersion = "2.0"
	ProtocolVersion = "2025-11-25"

	//Method
	Initialize  = "initialize"
	Initialized = "notifications/initialized"
	ToolList    = "tools/list"
	ToolCall    = "tools/call"
)
