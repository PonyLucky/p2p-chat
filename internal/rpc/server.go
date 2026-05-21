package rpc

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"p2p-chat/internal/config"
)

const sockName = "rpc.sock"

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      *int64          `json:"id,omitempty"`
}

type Response struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
	ID      *int64      `json:"id,omitempty"`
}

type Notification struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Handler func(params json.RawMessage) (interface{}, error)

type Server struct {
	mu       sync.RWMutex
	handlers map[string]Handler
	clients  []*client
	sockPath string
	ln       net.Listener
}

type client struct {
	conn net.Conn
	enc  *json.Encoder
	mu   sync.Mutex
}

var defaultServer *Server

func NewServer() *Server {
	return &Server{
		handlers: make(map[string]Handler),
		sockPath: filepath.Join(config.Dir(), sockName),
	}
}

func Default() *Server {
	if defaultServer == nil {
		defaultServer = NewServer()
	}
	return defaultServer
}

func (s *Server) Register(method string, handler Handler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[method] = handler
}

func (s *Server) Start() error {
	// Remove stale socket
	os.Remove(s.sockPath)

	ln, err := net.Listen("unix", s.sockPath)
	if err != nil {
		return fmt.Errorf("listen unix socket: %w", err)
	}
	s.ln = ln
	log.Printf("RPC server listening on %s", s.sockPath)

	go s.acceptLoop()
	return nil
}

func (s *Server) Stop() {
	if s.ln != nil {
		s.ln.Close()
	}
	os.Remove(s.sockPath)
}

func (s *Server) Notify(method string, params interface{}) {
	notif := Notification{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
	}

	data, err := json.Marshal(notif)
	if err != nil {
		log.Printf("marshal notification: %v", err)
		return
	}
	data = append(data, '\n')

	s.mu.RLock()
	clients := make([]*client, len(s.clients))
	copy(clients, s.clients)
	s.mu.RUnlock()

	for _, c := range clients {
		c.mu.Lock()
		c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		c.conn.Write(data)
		c.mu.Unlock()
	}
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return
		}
		c := &client{conn: conn, enc: json.NewEncoder(conn)}
		s.mu.Lock()
		s.clients = append(s.clients, c)
		s.mu.Unlock()
		go s.handleClient(c)
	}
}

func (s *Server) handleClient(c *client) {
	defer func() {
		c.conn.Close()
		s.mu.Lock()
		for i, cl := range s.clients {
			if cl == c {
				s.clients = append(s.clients[:i], s.clients[i+1:]...)
				break
			}
		}
		s.mu.Unlock()
	}()

	dec := json.NewDecoder(c.conn)
	for {
		var req Request
		if err := dec.Decode(&req); err != nil {
			if err != io.EOF {
				log.Printf("decode RPC request: %v", err)
			}
			return
		}

		if req.JSONRPC != "2.0" {
			continue
		}

		// Notifications have no ID — skip responding
		if req.ID == nil {
			continue
		}

		s.mu.RLock()
		handler, ok := s.handlers[req.Method]
		s.mu.RUnlock()

		var resp Response
		resp.JSONRPC = "2.0"
		resp.ID = req.ID

		if !ok {
			resp.Error = &RPCError{Code: -32601, Message: "method not found: " + req.Method}
		} else {
			result, err := handler(req.Params)
			if err != nil {
				resp.Error = &RPCError{Code: -32000, Message: err.Error()}
			} else {
				resp.Result = result
			}
		}

		data, _ := json.Marshal(resp)
		data = append(data, '\n')

		c.mu.Lock()
		c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		c.conn.Write(data)
		c.mu.Unlock()
	}
}
