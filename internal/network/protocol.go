package network

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
)

const maxMessageSize = 10 * 1024 * 1024 // 10 MB

type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Handshake payload
type HandshakePayload struct {
	PublicKey   string `json:"public_key"`
	DisplayName string `json:"display_name"`
	Nonce       string `json:"nonce"`
	SignedNonce  string `json:"signed_nonce,omitempty"`
}

// Chat payload
type ChatPayload struct {
	MessageID string `json:"message_id"`
	Content   string `json:"content"`
	SentAt    string `json:"sent_at"`
}

// Call offer payload
type CallOfferPayload struct {
	CallID      string `json:"call_id"`
	Type        string `json:"type"` // "audio" | "screenshare" | "audio+screenshare"
	RTPPortBase int    `json:"rtp_port_base"`
}

// Call answer payload
type CallAnswerPayload struct {
	CallID      string `json:"call_id"`
	RTPPortBase int    `json:"rtp_port_base"`
}

// Call reject payload
type CallRejectPayload struct {
	CallID string `json:"call_id"`
	Reason string `json:"reason"`
}

// Call hangup payload
type CallHangupPayload struct {
	CallID string `json:"call_id"`
	Reason string `json:"reason"`
}

// Screenshare start payload
type ScreenshareStartPayload struct {
	CallID  string `json:"call_id"`
	RTPPort int    `json:"rtp_port"`
	Codec   string `json:"codec"`
	Width   uint32 `json:"width"`
	Height  uint32 `json:"height"`
}

// Screenshare stop payload
type ScreenshareStopPayload struct {
	CallID string `json:"call_id"`
}

// Error payload
type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteMessage(conn net.Conn, msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	length := uint32(len(data))
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, length)

	if _, err := conn.Write(header); err != nil {
		return fmt.Errorf("write header: %w", err)
	}
	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("write body: %w", err)
	}
	return nil
}

func ReadMessage(conn net.Conn) (*Message, error) {
	header := make([]byte, 4)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	length := binary.BigEndian.Uint32(header)
	if length > maxMessageSize {
		return nil, fmt.Errorf("message too large: %d", length)
	}

	body := make([]byte, length)
	if _, err := io.ReadFull(conn, body); err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	var msg Message
	if err := json.Unmarshal(body, &msg); err != nil {
		return nil, fmt.Errorf("unmarshal message: %w", err)
	}
	return &msg, nil
}

func MakeMessage(msgType string, payload interface{}) (*Message, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &Message{Type: msgType, Payload: data}, nil
}

func DecodePayload(msg *Message, target interface{}) error {
	if msg.Payload == nil {
		return nil
	}
	return json.Unmarshal(msg.Payload, target)
}
