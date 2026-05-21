package network

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"time"

	"p2p-chat/internal/config"
	"p2p-chat/internal/identity"
	"p2p-chat/internal/storage"
)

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

	// Send our handshake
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

	// Read their handshake
	reply, err := ReadMessage(conn)
	if err != nil {
		return nil, fmt.Errorf("read handshake reply: %w", err)
	}
	if reply.Type != "handshake" {
		return nil, fmt.Errorf("expected handshake, got %s", reply.Type)
	}

	var theirHS HandshakePayload
	if err := DecodePayload(reply, &theirHS); err != nil {
		return nil, err
	}

	// Verify their signature on our nonce
	nonceRaw, _ := hex.DecodeString(nonce)
	sigRaw, _ := hex.DecodeString(theirHS.SignedNonce)
	if !identity.VerifyNonce(theirHS.PublicKey, nonceRaw, sigRaw) {
		return nil, fmt.Errorf("invalid signature from peer")
	}

	// Sign their nonce and send back
	theirNonceRaw, _ := hex.DecodeString(theirHS.Nonce)
	sig := identity.SignNonce(theirNonceRaw)
	ack := HandshakePayload{
		PublicKey:   identity.PublicKeyBase58(),
		DisplayName: cfg.Identity.DisplayName,
		Nonce:       theirHS.Nonce,
		SignedNonce:  hex.EncodeToString(sig),
	}
	ackMsg, _ := MakeMessage("handshake_ack", ack)
	if err := WriteMessage(conn, ackMsg); err != nil {
		return nil, fmt.Errorf("send handshake ack: %w", err)
	}

	// Check if peer is known
	peer, err := storage.GetPeerByPublicKey(theirHS.PublicKey)
	if err != nil || peer == nil {
		// Unknown peer: request approval
		req := IncomingRequest{
			PublicKey:   theirHS.PublicKey,
			DisplayName: theirHS.DisplayName,
			Hostname:    theirHS.DisplayName,
			Addr:        remoteAddr,
		}
		if handlers.OnApprovalRequest != nil {
			handlers.OnApprovalRequest(req)
		}
		// Wait for approval (connection stays open but session is pending)
		// For now, close connection — approval is async
		conn.Close()
		return nil, fmt.Errorf("peer requires approval")
	}

	if peer.IsBlocked {
		conn.Close()
		return nil, fmt.Errorf("peer is blocked")
	}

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
