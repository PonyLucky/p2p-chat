package network

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"p2p-chat/internal/config"
	"p2p-chat/internal/identity"
	"p2p-chat/internal/storage"
)

var pendingRetry sync.Map // publicKey -> addr string

// awaitingTheirApproval tracks peers we've approved locally but whose
// connections fail because they haven't approved us yet.
var awaitingTheirApproval sync.Map // publicKey -> struct{}

// IsAwaitingTheirApproval reports whether a previous connection attempt to this
// peer failed because the remote side has not approved us yet.
func IsAwaitingTheirApproval(publicKey string) bool {
	_, ok := awaitingTheirApproval.Load(publicKey)
	return ok
}

func StorePendingRetry(publicKey, addr string) {
	pendingRetry.Store(publicKey, addr)
}

func ConnectIfPending(publicKey string) {
	if v, ok := pendingRetry.LoadAndDelete(publicKey); ok {
		go func() {
			if _, err := Connect(v.(string)); err != nil {
				log.Printf("pending retry to %s: %v", v, err)
			}
		}()
	}
}

type IncomingRequest struct {
	PublicKey   string
	DisplayName string
	Hostname    string
	Addr        string
}

type Handlers struct {
	OnApprovalRequest func(req IncomingRequest)
	OnMessage         func(session *Session, msg *Message)
	OnSessionStart    func(session *Session)
	OnSessionEnd      func(peerID uint)
}

var handlers Handlers

func SetHandlers(h Handlers) {
	handlers = h
}

func Listen() error {
	cfg := config.Get()
	addr := fmt.Sprintf("0.0.0.0:%d", cfg.Network.Port)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen TCP: %w", err)
	}

	log.Printf("TCP server listening on %s", addr)
	go acceptLoop(ln)
	return nil
}

func Connect(addr string) (*Session, error) {
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", addr, err)
	}

	session, err := performHandshake(conn, conn.RemoteAddr().String())
	if err != nil {
		conn.Close()
		return nil, err
	}
	return session, nil
}

func acceptLoop(ln net.Listener) {
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			return
		}
		go handleIncoming(conn)
	}
}

func handleIncoming(conn net.Conn) {
	defer func() {
		// If handshake fails, close conn
	}()

	if HasActiveSession() {
		// Send busy error and close
		msg, _ := MakeMessage("error", ErrorPayload{Code: "busy", Message: "session already active"})
		WriteMessage(conn, msg)
		conn.Close()
		return
	}

	session, err := performHandshake(conn, conn.RemoteAddr().String())
	if err != nil {
		log.Printf("handshake failed: %v", err)
		conn.Close()
		return
	}
	_ = session
}

func performHandshake(conn net.Conn, remoteAddr string) (*Session, error) {
	cfg := config.Get()

	// Generate nonce
	nonceBytes := make([]byte, 32)
	if _, err := rand.Read(nonceBytes); err != nil {
		return nil, err
	}
	nonce := hex.EncodeToString(nonceBytes)

	// Step 1: both sides send their handshake simultaneously (no signature yet —
	// we haven't seen the remote nonce to sign).
	ourHandshake := HandshakePayload{
		PublicKey:   identity.PublicKeyBase58(),
		DisplayName: cfg.Identity.DisplayName,
		Nonce:       nonce,
	}
	msg, err := MakeMessage("handshake", ourHandshake)
	if err != nil {
		return nil, err
	}
	if err := WriteMessage(conn, msg); err != nil {
		return nil, fmt.Errorf("send handshake: %w", err)
	}

	// Step 2: read their handshake
	reply, err := ReadMessage(conn)
	if err != nil {
		return nil, fmt.Errorf("read handshake: %w", err)
	}
	if reply.Type != "handshake" {
		return nil, fmt.Errorf("expected handshake, got %s", reply.Type)
	}
	var theirHS HandshakePayload
	if err := DecodePayload(reply, &theirHS); err != nil {
		return nil, err
	}

	// Step 3: check approval before proceeding with the ack exchange.
	// Both sides do this; if either side hasn't approved the other the
	// connection is rejected here and the approval-request notification fires.
	peer, _ := storage.GetPeerByPublicKey(theirHS.PublicKey)
	if peer == nil || peer.ApprovedAt.IsZero() {
		req := IncomingRequest{
			PublicKey:   theirHS.PublicKey,
			DisplayName: theirHS.DisplayName,
			Hostname:    theirHS.DisplayName,
			Addr:        remoteAddr,
		}
		if handlers.OnApprovalRequest != nil {
			handlers.OnApprovalRequest(req)
		}
		conn.Close()
		return nil, fmt.Errorf("peer not approved")
	}
	if peer.IsBlocked {
		conn.Close()
		return nil, fmt.Errorf("peer is blocked")
	}

	// Step 4: sign their nonce and send handshake_ack
	theirNonceRaw, _ := hex.DecodeString(theirHS.Nonce)
	sig := identity.SignNonce(theirNonceRaw)
	ack := HandshakePayload{
		PublicKey:   identity.PublicKeyBase58(),
		DisplayName: cfg.Identity.DisplayName,
		SignedNonce:  hex.EncodeToString(sig),
	}
	ackMsg, _ := MakeMessage("handshake_ack", ack)
	if err := WriteMessage(conn, ackMsg); err != nil {
		// Remote likely closed the connection because they haven't approved us.
		awaitingTheirApproval.Store(theirHS.PublicKey, struct{}{})
		return nil, fmt.Errorf("send handshake_ack: %w", err)
	}

	// Step 5: read their handshake_ack
	ackReply, err := ReadMessage(conn)
	if err != nil {
		// Remote closed the connection because they haven't approved us.
		awaitingTheirApproval.Store(theirHS.PublicKey, struct{}{})
		return nil, fmt.Errorf("read handshake_ack: %w", err)
	}
	if ackReply.Type != "handshake_ack" {
		return nil, fmt.Errorf("expected handshake_ack, got %s", ackReply.Type)
	}
	var theirAck HandshakePayload
	if err := DecodePayload(ackReply, &theirAck); err != nil {
		return nil, err
	}

	// Step 6: verify their signature on our nonce
	nonceRaw, _ := hex.DecodeString(nonce)
	sigRaw, _ := hex.DecodeString(theirAck.SignedNonce)
	if !identity.VerifyNonce(theirHS.PublicKey, nonceRaw, sigRaw) {
		conn.Close()
		return nil, fmt.Errorf("invalid signature from peer")
	}
	awaitingTheirApproval.Delete(theirHS.PublicKey)

	peerInfo := PeerInfo{
		PublicKey:   theirHS.PublicKey,
		DisplayName: theirHS.DisplayName,
		Hostname:    peer.Hostname,
		Addr:        remoteAddr,
		PeerID:      peer.ID,
	}

	storage.UpdatePeerLastSeen(peer.ID)

	onClose := func() {
		if handlers.OnSessionEnd != nil {
			handlers.OnSessionEnd(peerInfo.PeerID)
		}
	}

	onMsg := func(msg *Message) {
		if handlers.OnMessage != nil {
			handlers.OnMessage(GetActiveSession(), msg)
		}
	}

	session := NewSession(conn, peerInfo, onMsg, onClose)

	if handlers.OnSessionStart != nil {
		handlers.OnSessionStart(session)
	}

	return session, nil
}
