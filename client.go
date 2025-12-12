package acp

import (
	"context"
	"encoding/json"
	"fmt"
)

// Client represents a client endpoint (usually an editor) in the ACP protocol.
// It initiates connections and sends requests like 'initialize' and 'prompt' to an Agent.
type Client struct {
	transport *Transport
	handler   ClientHandler // Handles requests from the Agent (e.g. tool calls)
}

// NewClient creates a new Client instance with the given transport and handler.
// The handler is used to process incoming requests from the Agent (e.g., file reads).
func NewClient(transport *Transport, handler ClientHandler) *Client {
	c := &Client{
		transport: transport,
		handler:   handler,
	}
	transport.SetHandler(c.handleRequest)
	return c
}

// Start starts the client's transport loop in a new goroutine.
// This allows the client to begin processing incoming messages.
func (c *Client) Start() {
	go c.transport.Serve()
}

// Close closes the underlying transport connection.
func (c *Client) Close() error {
	return c.transport.Close()
}

// Outgoing Requests (Client -> Agent)

// Initialize sends the 'initialize' request to the Agent to handshake.
// It returns the Agent's initialization result or an error.
func (c *Client) Initialize(ctx context.Context, clientName string, clientVersion string) (*InitializeResult, error) {
	req := InitializeRequest{
		ClientInfo: ClientInfo{
			Name:    clientName,
			Version: clientVersion,
		},
	}
	resRaw, err := c.transport.SendRequest(MethodInitialize, req)
	if err != nil {
		return nil, err
	}
	var res InitializeResult
	if err := json.Unmarshal(resRaw, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// Prompt sends a 'prompt' request (chat message) to the Agent.
// It waits for the agent to acknowledge receipt (or finish processing, depending on agent implementation).
func (c *Client) Prompt(ctx context.Context, prompt string) error {
	req := PromptRequest{Prompt: prompt}
	_, err := c.transport.SendRequest(MethodPrompt, req)
	return err
}

// Incoming Requests (Agent -> Client)

func (c *Client) handleRequest(req *JsonRpcRequest) {
	ctx := context.Background()
	var result any
	var err error

	switch req.Method {
	case MethodReadTextFile:
		var params ReadTextFileRequest
		if json.Unmarshal(req.Params, &params) == nil {
			result, err = c.handler.HandleReadTextFile(ctx, &params)
		} else {
			err = fmt.Errorf("invalid params for %s", req.Method)
		}
	case MethodWriteTextFile:
		var params WriteTextFileRequest
		if json.Unmarshal(req.Params, &params) == nil {
			result, err = c.handler.HandleWriteTextFile(ctx, &params)
		} else {
			err = fmt.Errorf("invalid params for %s", req.Method)
		}
	default:
		// Unknown method
		if req.ID != nil {
			_ = c.transport.SendResponse(req.ID, nil, &JsonRpcError{Code: -32601, Message: "Method not found"})
		}
		return
	}

	if req.ID != nil {
		if err != nil {
			_ = c.transport.SendResponse(req.ID, nil, &JsonRpcError{Code: -32000, Message: err.Error()})
		} else {
			_ = c.transport.SendResponse(req.ID, result, nil)
		}
	}
}
