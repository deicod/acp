# Agent Client Protocol (ACP) Specification

## Overview

The Agent Client Protocol (ACP) standardizes communication between code editors ("Clients") and AI coding agents ("Agents"). It is based on JSON-RPC 2.0 and reuses types from the Model Context Protocol (MCP).

Communication is typically over stdio, but can be over any bidirectional stream.

## Roles

- **Client**: The code editor (e.g., Zed, VS Code). Initiates connections and sends prompts to the agent.
- **Agent**: The AI service (e.g., Claude Code, generic agent). Receives prompts and executes actions (tool calls) by sending requests back to the client.

## Message Types

ACP uses JSON-RPC 2.0 for all messages.
- **Requests**: `id`, `method`, `params`. Expects a response (`result` or `error`).
- **Notifications**: `method`, `params`. No `id`, no response.

## Methods

### Client Requests (Client -> Agent)

These methods are sent by the Client to the Agent.

| Method | Description |
| :--- | :--- |
| `initialize` | Initialize the connection. Handshake. |
| `authenticate` | Authenticate the client/user with the agent. |
| `newSession` | Create a new conversation session. |
| `loadSession` | Load an existing session. |
| `setSessionMode` | Set the mode of the session (e.g., distinct agent behaviors). |
| `prompt` | Send a user prompt (chat message) to the agent. |

### Agent Requests (Agent -> Client)

These methods are sent by the Agent to the Client (typically "Tool Calls").

| Method | Description |
| :--- | :--- |
| `readTextFile` | Read the contents of a file in the project. |
| `writeTextFile` | Write/Update the contents of a file. |
| `requestPermission` | Ask user for permission to perform an action. |
| `createTerminal` | Create a new terminal instance. |
| `terminalOutput` | (Note: Check direction) Send/Receive terminal output. |
| `releaseTerminal` | Close/Release a terminal. |
| `waitForTerminalExit` | Wait for a terminal command/process to exit. |
| `killTerminalCommand` | Kill a running command in the terminal. |

*(Note: Exact JSON-RPC method strings should be verified against the Go implementation or constants, e.g. `agent/readTextFile` vs `readTextFile`)*

## Data Structures

ACP reuses MCP types where possible.
- **Resources**: File contents, etc.
- **Prompts**: Chat messages.
- **Tools**: Definitions of capabilities.

## Implementation Details

The Go package `acp` will implement:
1.  **Transport Layer**: JSON-RPC over `io.ReadWriteCloser`.
2.  **Types**: Go structs for all Requests, Responses, and Notifications.
3.  **Client/Agent Interfaces**: High-level abstractions for building Clients or Agents.
