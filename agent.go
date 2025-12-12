package acp

import (
	"context"
	"encoding/json"
	"fmt"
)

// Agent represents an agent endpoint (AI service) in the ACP protocol.
// It responds to Client requests and can invoke tools on the Client side.
type Agent struct {
	transport *Transport
	handler   AgentHandler // Handles requests from the Connection Initiator (Client) e.g. initialize, prompt
}

// NewAgent creates a new Agent instance with the given transport and handler.
// The handler is used to process incoming requests from the Client.
func NewAgent(transport *Transport, handler AgentHandler) *Agent {
	a := &Agent{
		transport: transport,
		handler:   handler,
	}
	transport.SetHandler(a.handleRequest)
	return a
}

// Start starts the agent's transport loop in a new goroutine.
func (a *Agent) Start() {
	go a.transport.Serve()
}

// Close closes the underlying transport connection.
func (a *Agent) Close() error {
	return a.transport.Close()
}

// Outgoing Requests (Agent -> Client)

// ReadTextFile sends a tool call to the Client to read the content of a text file.
// It returns the file content or an error if the read fails.
func (a *Agent) ReadTextFile(ctx context.Context, uri string) (string, error) {
	req := ReadTextFileRequest{Uri: uri}
	resRaw, err := a.transport.SendRequest(MethodReadTextFile, req)
	if err != nil {
		return "", err
	}
	var res ReadTextFileResult
	if err := json.Unmarshal(resRaw, &res); err != nil {
		return "", err
	}
	return res.Content, nil
}

// Incoming Requests (Client -> Agent)

func (a *Agent) handleRequest(req *JsonRpcRequest) {
	ctx := context.Background()
	var result any
	var err error

	switch req.Method {
	case MethodInitialize:
		var params InitializeRequest
		if json.Unmarshal(req.Params, &params) == nil {
			result, err = a.handler.HandleInitialize(ctx, &params)
		} else {
			err = fmt.Errorf("invalid params for %s", req.Method)
		}
	case MethodPrompt:
		var params PromptRequest
		if json.Unmarshal(req.Params, &params) == nil {
			result, err = a.handler.HandlePrompt(ctx, &params)
		} else {
			err = fmt.Errorf("invalid params for %s", req.Method)
		}
	default:
		// Unknown method
		if req.ID != nil {
			_ = a.transport.SendResponse(req.ID, nil, &JsonRpcError{Code: -32601, Message: "Method not found"})
		}
		return
	}

	if req.ID != nil {
		if err != nil {
			_ = a.transport.SendResponse(req.ID, nil, &JsonRpcError{Code: -32000, Message: err.Error()})
		} else {
			_ = a.transport.SendResponse(req.ID, result, nil)
		}
	}
}
