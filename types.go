package acp

import "encoding/json"

// JSON-RPC 2.0 Types

// JsonRpcRequest represents a JSON-RPC 2.0 request or notification.
type JsonRpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"` // null for notifications
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// JsonRpcResponse represents a JSON-RPC 2.0 response.
type JsonRpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JsonRpcError   `json:"error,omitempty"`
}

// JsonRpcError represents a JSON-RPC 2.0 error object.
type JsonRpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// ACP Types

// InitializeRequest Sent by Client to Agent
// InitializeRequest is the parameters for the 'initialize' method sent by the Client.
type InitializeRequest struct {
	ClientInfo ClientInfo `json:"clientInfo"`
}

// ClientInfo contains metadata about the client.
type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// InitializeResult is the result returned by the Agent for the 'initialize' method.
type InitializeResult struct {
	AgentInfo    AgentInfo    `json:"agentInfo"`
	Capabilities Capabilities `json:"capabilities"`
}

// AgentInfo contains metadata about the agent.
type AgentInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Capabilities defines the capabilities supported by the agent or client.
type Capabilities struct {
	// Add specific capabilities as needed
}

// Client Requests (Client -> Agent)

// PromptRequest is the parameters for the 'prompt' method sent by the Client.
type PromptRequest struct {
	Prompt string `json:"prompt"`
}

// Agent Requests (Agent -> Client)

// ReadTextFileRequest is the parameters for the 'readTextFile' tool call.
type ReadTextFileRequest struct {
	Uri string `json:"uri"`
}

// ReadTextFileResult is the return value for the 'readTextFile' tool call.
type ReadTextFileResult struct {
	Content string `json:"content"`
}

// WriteTextFileRequest is the parameters for the 'writeTextFile' tool call.
type WriteTextFileRequest struct {
	Uri     string `json:"uri"`
	Content string `json:"content"`
}

// WriteTextFileResult is the return value for the 'writeTextFile' tool call.
type WriteTextFileResult struct {
	// Empty result usually
}

// Result Wrappers for decoding

// Result is a generic result wrapper.
type Result struct {
	// Generic result holder if needed
}
