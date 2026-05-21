package uirpc

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"path/filepath"
	"sync"
	"sync/atomic"

	"p2p-chat/internal/config"
)

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  interface{}     `json:"params,omitempty"`
	ID      int64           `json:"id"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
	ID      *int64          `json:"id,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Notification struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type NotificationHandler func(method string, params json.RawMessage)

type Client struct {
	mu       sync.Mutex
	conn     net.Conn
	dec      *json.Decoder
	pending  map[int64]chan *Response
	nextID   atomic.Int64
	onNotify NotificationHandler
}

func NewClient(onNotify NotificationHandler) (*Client, error) {
	sockPath := filepath.Join(config.Dir(), "rpc.sock")

	conn, err := net.Dial("unix", sockPath)
	if err != nil {
		return nil, fmt.Errorf("dial rpc socket: %w", err)
	}

	c := &Client{
		conn:     conn,
		dec:      json.NewDecoder(conn),
		pending:  make(map[int64]chan *Response),
		onNotify: onNotify,
	}

	go c.readLoop()
	return c, nil
}

func (c *Client) Call(method string, params interface{}, result interface{}) error {
	id := c.nextID.Add(1)

	req := Request{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      id,
	}

	ch := make(chan *Response, 1)

	c.mu.Lock()
	c.pending[id] = ch
	data, err := json.Marshal(req)
	if err != nil {
		delete(c.pending, id)
		c.mu.Unlock()
		return err
	}
	data = append(data, '\n')
	_, err = c.conn.Write(data)
	c.mu.Unlock()

	if err != nil {
		return fmt.Errorf("write request: %w", err)
	}

	resp := <-ch
	if resp.Error != nil {
		return fmt.Errorf("rpc error %d: %s", resp.Error.Code, resp.Error.Message)
	}

	if result != nil && resp.Result != nil {
		return json.Unmarshal(resp.Result, result)
	}
	return nil
}

func (c *Client) readLoop() {
	for {
		var raw json.RawMessage
		if err := c.dec.Decode(&raw); err != nil {
			if err != io.EOF {
				log.Printf("rpc client read: %v", err)
			}
			return
		}

		// Peek at the message to determine if it's a response or notification
		var peek struct {
			ID     *int64 `json:"id"`
			Method string `json:"method"`
		}
		json.Unmarshal(raw, &peek)

		if peek.ID != nil {
			// Response
			var resp Response
			json.Unmarshal(raw, &resp)

			c.mu.Lock()
			ch, ok := c.pending[*resp.ID]
			if ok {
				delete(c.pending, *resp.ID)
			}
			c.mu.Unlock()

			if ok {
				ch <- &resp
			}
		} else if peek.Method != "" {
			// Notification
			var notif Notification
			json.Unmarshal(raw, &notif)
			if c.onNotify != nil {
				c.onNotify(notif.Method, notif.Params)
			}
		}
	}
}

func (c *Client) Close() {
	c.conn.Close()
}
