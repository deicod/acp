package acp

import "context"

// Method Names (ACP uses JSON-RPC)

const (
	// Client Methods (Client -> Agent)

	// MethodInitialize is the method name for initializing the connection.
	MethodInitialize     = "initialize"
	// MethodAuthenticate is the method name for authenticating.
	MethodAuthenticate   = "authenticate"
	// MethodNewSession is the method name for creating a new session.
	MethodNewSession     = "newSession"
	// MethodLoadSession is the method name for loading a session.
	MethodLoadSession    = "loadSession"
	// MethodSetSessionMode is the method name for setting session mode.
	MethodSetSessionMode = "setSessionMode"
	// MethodPrompt is the method name for sending a user prompt.
	MethodPrompt         = "prompt"

	// Agent Methods (Agent -> Client)

	// MethodReadTextFile is the tool call to read a text file.
	MethodReadTextFile        = "readTextFile"
	// MethodWriteTextFile is the tool call to write a text file.
	MethodWriteTextFile       = "writeTextFile"
	// MethodRequestPermission is the tool call to request permission.
	MethodRequestPermission   = "requestPermission"
	// MethodCreateTerminal is the tool call to create a terminal.
	MethodCreateTerminal      = "createTerminal"
	// MethodTerminalOutput is the notification/method for terminal IO.
	MethodTerminalOutput      = "terminalOutput"
	// MethodReleaseTerminal is the tool call to release a terminal.
	MethodReleaseTerminal     = "releaseTerminal"
	// MethodWaitForTerminalExit is the tool call to wait for terminal exit.
	MethodWaitForTerminalExit = "waitForTerminalExit"
	// MethodKillTerminalCommand is the tool call to kill a command.
	MethodKillTerminalCommand = "killTerminalCommand"

)

// Interfaces

// ClientHandler defines the interface for handling requests sent FROM an Agent TO the Client.
// Implementing this interface allows the Client to respond to tool calls and other agent-initiated actions.
type ClientHandler interface {
	// HandleReadTextFile handles a request to read a text file.
	HandleReadTextFile(ctx context.Context, req *ReadTextFileRequest) (*ReadTextFileResult, error)
	// HandleWriteTextFile handles a request to write a text file.
	HandleWriteTextFile(ctx context.Context, req *WriteTextFileRequest) (*WriteTextFileResult, error)
	// Add other agent-initiated methods here
}

// AgentHandler defines the interface for handling requests sent FROM a Client TO the Agent.
// Implementing this interface allows the Agent to respond to lifecycle events and prompts.
type AgentHandler interface {
	// HandleInitialize handles the initialization handshake from the Client.
	HandleInitialize(ctx context.Context, req *InitializeRequest) (*InitializeResult, error)
	// HandlePrompt handles a chat prompt from the Client.
	HandlePrompt(ctx context.Context, req *PromptRequest) (any, error) // Return type might vary
	// Add other client-initiated methods here
}
