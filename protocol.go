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

// ClientHandler defines how a Client handles requests FROM an Agent.
// These are methods the Agent calls on the Client.
type ClientHandler interface {
	HandleReadTextFile(ctx context.Context, req *ReadTextFileRequest) (*ReadTextFileResult, error)
	HandleWriteTextFile(ctx context.Context, req *WriteTextFileRequest) (*WriteTextFileResult, error)
	// Add other agent-initiated methods here
}

// AgentHandler defines how an Agent handles requests FROM a Client.
// These are methods the Client calls on the Agent.
type AgentHandler interface {
	HandleInitialize(ctx context.Context, req *InitializeRequest) (*InitializeResult, error)
	HandlePrompt(ctx context.Context, req *PromptRequest) (any, error) // Return type might vary
	// Add other client-initiated methods here
}
