package acp

import (
	"context"
	"encoding/json"
	"fmt"
)

// Client represents a client endpoint (usually an editor) in the ACP.
type Client struct {
	transport *Transport
	handler   ClientHandler // Handles requests from the Agent (e.g. tool calls)
}

// NewClient creates a new Client instance.
func NewClient(transport *Transport, handler ClientHandler) *Client {
	c := &Client{
		transport: transport,
		handler:   handler,
	}
	transport.SetHandler(c.handleRequest)
	return c
}

// Start starts the client's transport loop in a goroutine.
func (c *Client) Start() {
	go c.transport.Serve()
}

// Close closes the client connection.
func (c *Client) Close() error {
	return c.transport.Close()
}

// Outgoing Requests (Client -> Agent)

// Initialize sends the 'initialize' request to the Agent.
func (c *Client) Initialize(ctx context.Context, debugName string, version string) (*InitializeResult, error) {
	req := InitializeRequest{
		ClientInfo: ClientInfo{
			Name:    debugName,
			Version: version,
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
func (c *Client) Prompt(ctx context.Context, prompt string) error {
	// Prompt often expects a response, but for now let's say it just sends. 
	// Or maybe it does return something. Rust docs implied it's a request.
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
