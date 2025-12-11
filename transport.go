package acp

import (

	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
)

// Transport handles the JSON-RPC 2.0 transport layer over an io.ReadWriteCloser.
type Transport struct {
	rwc           io.ReadWriteCloser
	seq           int64
	pending       map[string]chan *JsonRpcResponse
	pendingMu     sync.Mutex
	handler       func(req *JsonRpcRequest)
	closeCh       chan struct{}
}

// NewTransport creates a new Transport instance using the provided ReadWriteCloser.
func NewTransport(rwc io.ReadWriteCloser) *Transport {
	return &Transport{
		rwc:     rwc,
		pending: make(map[string]chan *JsonRpcResponse),
		closeCh: make(chan struct{}),
	}
}

// SetHandler sets the handler for incoming requests/notifications
// SetHandler sets the handler function for incoming requests and notifications.
func (t *Transport) SetHandler(h func(req *JsonRpcRequest)) {
	t.handler = h
}

// Close closes the underlying connection and the Transport.
func (t *Transport) Close() error {
	close(t.closeCh)
	return t.rwc.Close()
}

// SendRequest sends a JSON-RPC request and waits for a response.
// It returns the 'result' raw JSON or an error if the RPC fails.
func (t *Transport) SendRequest(method string, params any) (json.RawMessage, error) {
	id := fmt.Sprintf("%d", atomic.AddInt64(&t.seq, 1))
	req := JsonRpcRequest{
		JSONRPC: "2.0",
		Method:  method,
	}
	
	idRaw := json.RawMessage(fmt.Sprintf(`"%s"`, id))
	req.ID = &idRaw

	if params != nil {
		pBytes, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		req.Params = pBytes
	}

	respCh := make(chan *JsonRpcResponse, 1)
	t.pendingMu.Lock()
	t.pending[id] = respCh
	t.pendingMu.Unlock()

	defer func() {
		t.pendingMu.Lock()
		delete(t.pending, id)
		t.pendingMu.Unlock()
	}()

	if err := json.NewEncoder(t.rwc).Encode(req); err != nil {
		return nil, err
	}

	select {
	case resp := <-respCh:
		if resp.Error != nil {
			return nil, fmt.Errorf("rpc error %d: %s", resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil
	case <-t.closeCh:
		return nil, errors.New("transport closed")
	}
}

// SendNotification sends a JSON-RPC notification (no response expected).
func (t *Transport) SendNotification(method string, params any) error {
	req := JsonRpcRequest{
		JSONRPC: "2.0",
		Method:  method,
	}
	// No ID for notifications

	if params != nil {
		pBytes, err := json.Marshal(params)
		if err != nil {
			return err
		}
		req.Params = pBytes
	}

	return json.NewEncoder(t.rwc).Encode(req)
}

// SendResponse sends a JSON-RPC response to a previous request.
func (t *Transport) SendResponse(id *json.RawMessage, result any, rpcErr *JsonRpcError) error {
	resp := JsonRpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   rpcErr,
	}
	if result != nil {
		resBytes, err := json.Marshal(result)
		if err != nil {
			return err
		}
		resp.Result = resBytes
	}
	return json.NewEncoder(t.rwc).Encode(resp)
}

// Serve starts the read loop for the transport. It blocks until the connection is closed.
func (t *Transport) Serve() {
	decoder := json.NewDecoder(t.rwc)
	for {
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			if err == io.EOF {
				return
			}
			// Handle decode error?
			continue
		}

		// Try to decode as Response first (has result or error)
		// Or Request (has method)
		// We'll decode into a map to check fields temporarily or try struct
		// Optimization: Check for "method" field using simple string check or structure
		
		var reqCheck struct {
			Method string `json:"method"`
			ID     *json.RawMessage `json:"id"`
		}

		if err := json.Unmarshal(raw, &reqCheck); err != nil {
			// Failed to decode structure, skip
			continue
		}

		if reqCheck.Method != "" {
			// It's a request or notification
			var req JsonRpcRequest
			if err := json.Unmarshal(raw, &req); err != nil {
				continue
			}
			if t.handler != nil {
				go t.handler(&req)
			}
		} else if reqCheck.ID != nil {
			// It's a response
			var resp JsonRpcResponse
			if err := json.Unmarshal(raw, &resp); err != nil {
				continue
			}
			
			// Unquote ID if needed
			var idVal interface{}
			if err := json.Unmarshal(*resp.ID, &idVal); err != nil {
				// Failed to decode ID, cannot route response
				continue
			}
			idStr := fmt.Sprintf("%v", idVal)

			t.pendingMu.Lock()
			ch, ok := t.pending[idStr]
			t.pendingMu.Unlock()
			if ok {
				ch <- &resp
			}
		}
	}
}
