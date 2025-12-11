package acp

import (
	"context"
	"io"
	"net"
	"testing"
	"time"
)

// Mock implementations

type MockClientHandler struct {
	ReadTextFileFunc func(ctx context.Context, req *ReadTextFileRequest) (*ReadTextFileResult, error)
}

func (m *MockClientHandler) HandleInitialize(ctx context.Context, req *InitializeRequest) (*InitializeResult, error) {
	// Client handler usually doesn't handle Initialize, Agent does.
	return nil, nil // Should not be called on Client side handler in this test setup where Client initiates
}

func (m *MockClientHandler) HandleReadTextFile(ctx context.Context, req *ReadTextFileRequest) (*ReadTextFileResult, error) {
	if m.ReadTextFileFunc != nil {
		return m.ReadTextFileFunc(ctx, req)
	}
	return &ReadTextFileResult{Content: "mock content"}, nil
}

func (m *MockClientHandler) HandleWriteTextFile(ctx context.Context, req *WriteTextFileRequest) (*WriteTextFileResult, error) {
	return &WriteTextFileResult{}, nil
}

type MockAgentHandler struct {
	InitializeFunc func(ctx context.Context, req *InitializeRequest) (*InitializeResult, error)
	PromptFunc     func(ctx context.Context, req *PromptRequest) (any, error)
}

func (m *MockAgentHandler) HandleInitialize(ctx context.Context, req *InitializeRequest) (*InitializeResult, error) {
	if m.InitializeFunc != nil {
		return m.InitializeFunc(ctx, req)
	}
	return &InitializeResult{
		AgentInfo: AgentInfo{Name: "MockAgent", Version: "1.0"},
	}, nil
}

func (m *MockAgentHandler) HandlePrompt(ctx context.Context, req *PromptRequest) (any, error) {
	if m.PromptFunc != nil {
		return m.PromptFunc(ctx, req)
	}
	return "ok", nil
}

func TestIntegration(t *testing.T) {
	// Use net.Pipe for full duplex communication testing
	clientConn, agentConn := net.Pipe()

	// Setup Agent
	agentHandler := &MockAgentHandler{}
	agentTrans := NewTransport(agentConn)
	agent := NewAgent(agentTrans, agentHandler)
	agent.Start()
	defer func() { _ = agent.Close() }()

	// Setup Client
	clientHandler := &MockClientHandler{}
	clientTrans := NewTransport(clientConn)
	client := NewClient(clientTrans, clientHandler)
	client.Start()
	defer func() { _ = client.Close() }()

	// 1. Test Initialize
	ctx := context.Background()
	initRes, err := client.Initialize(ctx, "TestClient", "0.1")
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if initRes.AgentInfo.Name != "MockAgent" {
		t.Errorf("Expected agent name MockAgent, got %s", initRes.AgentInfo.Name)
	}

	// 2. Test Prompt with Tool Call
	// We want the agent to call ReadTextFile when it receives a Prompt
	agentHandler.PromptFunc = func(ctx context.Context, req *PromptRequest) (any, error) {
		// Agent received prompt, now calls ReadTextFile on Client
		content, err := agent.ReadTextFile(ctx, "file:///test.txt")
		if err != nil {
			return nil, err
		}
		return "Valid content: " + content, nil
	}

	clientHandler.ReadTextFileFunc = func(ctx context.Context, req *ReadTextFileRequest) (*ReadTextFileResult, error) {
		if req.Uri != "file:///test.txt" {
			t.Errorf("Unexpected URI: %s", req.Uri)
		}
		return &ReadTextFileResult{Content: "Hello World"}, nil
	}

	// Send Prompt from Client
	// Note: Prompt in our client.go returns error only (fire and forget mostly, or void result)
	// But in protocol/test, we might care about the result if we changed Client.Prompt to return something.
	// For now Client.Prompt returns error.
	err = client.Prompt(ctx, "Do something")
	if err != nil {
		t.Fatalf("Prompt failed: %v", err)
	}

	// Give time for async round trip if Prompt doesn't wait for result (it usually waits for ACK, but logic is inside)
	// In our client.go implementation:
	// func (c *Client) Prompt(...) error { ... SendRequest ... }
	// SendRequest WAITS for response.
	// So if Prompt returned nil, the whole flow finished! which is great.
	
	// Wait a bit to ensure everything is flushed/closed properly at end
	time.Sleep(10 * time.Millisecond)
}

func TestTransport_Raw(t *testing.T) {
	r, w := io.Pipe()
	trans := NewTransport(&rwCloser{r, w})

	// Just partial test to insure struct exists
	if trans == nil {
		t.Fatal("Transport is nil")
	}
}

type rwCloser struct {
	io.Reader
	io.Writer
}

func (rw *rwCloser) Close() error {
	return nil
}
