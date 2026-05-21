package network

import (
	"fmt"
	"net"
	"sync"
	"time"
)

type SessionState int

const (
	StateConnected SessionState = iota
	StateInCall
	StateIdle
)

type PeerInfo struct {
	PublicKey   string
	DisplayName string
	Hostname    string
	Addr        string
	PeerID      uint
}

type Session struct {
	mu        sync.RWMutex
	conn      net.Conn
	peer      PeerInfo
	state     SessionState
	stopCh    chan struct{}
	msgCh     chan *Message
	onMessage func(*Message)
	onClose   func()
}

var (
	sessionMu      sync.RWMutex
	activeSession  *Session
)

func NewSession(conn net.Conn, peer PeerInfo, onMsg func(*Message), onClose func()) *Session {
	s := &Session{
		conn:      conn,
		peer:      peer,
		state:     StateConnected,
		stopCh:    make(chan struct{}),
		msgCh:     make(chan *Message, 64),
		onMessage: onMsg,
		onClose:   onClose,
	}

	sessionMu.Lock()
	activeSession = s
	sessionMu.Unlock()

	go s.readLoop()
	go s.writeLoop()
	return s
}

func GetActiveSession() *Session {
	sessionMu.RLock()
	defer sessionMu.RUnlock()
	return activeSession
}

func ClearActiveSession() {
	sessionMu.Lock()
	activeSession = nil
	sessionMu.Unlock()
}

func HasActiveSession() bool {
	sessionMu.RLock()
	defer sessionMu.RUnlock()
	return activeSession != nil
}

func (s *Session) Peer() PeerInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.peer
}

func (s *Session) Send(msg *Message) error {
	select {
	case s.msgCh <- msg:
		return nil
	case <-s.stopCh:
		return fmt.Errorf("session closed")
	case <-time.After(5 * time.Second):
		return fmt.Errorf("send timeout")
	}
}

func (s *Session) Close() {
	select {
	case <-s.stopCh:
	default:
		close(s.stopCh)
	}
	s.conn.Close()
	ClearActiveSession()
}

func (s *Session) readLoop() {
	defer func() {
		s.Close()
		if s.onClose != nil {
			s.onClose()
		}
	}()

	for {
		select {
		case <-s.stopCh:
			return
		default:
		}

		msg, err := ReadMessage(s.conn)
		if err != nil {
			return
		}

		if s.onMessage != nil {
			s.onMessage(msg)
		}
	}
}

func (s *Session) writeLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case msg := <-s.msgCh:
			if err := WriteMessage(s.conn, msg); err != nil {
				return
			}
		case <-ticker.C:
			ping, _ := MakeMessage("ping", nil)
			if err := WriteMessage(s.conn, ping); err != nil {
				return
			}
		}
	}
}
