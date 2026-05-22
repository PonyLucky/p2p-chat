package ui

import (
	"encoding/json"
	"log"
	"time"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"

	"p2p-chat/ui/models"
)

// Bridge wraps a QObject and exposes RPC calls to QML via invokable methods.
type Bridge struct {
	*qt6.QObject
}

func newBridge() *Bridge {
	return &Bridge{QObject: qt6.NewQObject2(nil)}
}

func (b *Bridge) callAsync(method string, params interface{}, callback func(json.RawMessage)) {
	if rpcClient == nil {
		log.Printf("bridge: not connected, cannot call %s", method)
		return
	}
	go func() {
		var result json.RawMessage
		if err := rpcClient.Call(method, params, &result); err != nil {
			log.Printf("bridge %s: %v", method, err)
			return
		}
		if callback != nil {
			mainthread.Start(func() {
				callback(result)
			})
		}
	}()
}

// SendMessage sends a chat message to the currently connected peer.
func (b *Bridge) SendMessage(peerID int, content string) {
	b.callAsync("message.send", map[string]interface{}{
		"peer_id": peerID,
		"content": content,
	}, func(raw json.RawMessage) {
		var resp struct {
			MessageID uint      `json:"message_id"`
			SentAt    time.Time `json:"sent_at"`
		}
		if json.Unmarshal(raw, &resp) != nil {
			return
		}
		msgModel.Append(models.MessageData{
			ID:        resp.MessageID,
			Direction: "out",
			Content:   content,
			SentAt:    resp.SentAt,
		})
	})
}

// LoadHistory fetches message history for a peer and updates the message model.
func (b *Bridge) LoadHistory(peerID int) {
	b.callAsync("message.history", map[string]interface{}{
		"peer_id": peerID,
		"limit":   50,
		"offset":  0,
	}, func(raw json.RawMessage) {
		msgModel.SetFromJSON(raw)
	})
}

// StartCall initiates an outgoing call.
func (b *Bridge) StartCall(peerID int, callType string) {
	b.callAsync("call.start", map[string]interface{}{
		"peer_id": peerID,
		"type":    callType,
	}, nil)
}

// AcceptCall accepts an incoming call.
func (b *Bridge) AcceptCall(callID string) {
	b.callAsync("call.accept", map[string]string{"call_id": callID}, nil)
}

// RejectCall rejects an incoming call.
func (b *Bridge) RejectCall(callID string) {
	b.callAsync("call.reject", map[string]string{"call_id": callID}, nil)
}

// HangUp ends the active call.
func (b *Bridge) HangUp(callID string) {
	b.callAsync("call.hangup", map[string]string{"call_id": callID}, nil)
}

// StartScreenshare begins screen capture and sharing.
func (b *Bridge) StartScreenshare(callID string) {
	b.callAsync("screenshare.start", map[string]string{"call_id": callID}, nil)
}

// StopScreenshare stops an active screen share.
func (b *Bridge) StopScreenshare(callID string) {
	b.callAsync("screenshare.stop", map[string]string{"call_id": callID}, nil)
}

// ApprovePeer approves an incoming connection request.
func (b *Bridge) ApprovePeer(peerID int) {
	b.callAsync("peers.approve", map[string]int{"peer_id": peerID}, func(_ json.RawMessage) {
		go loadPeers()
	})
}

// RejectPeer rejects an incoming connection request.
func (b *Bridge) RejectPeer(peerID int) {
	b.callAsync("peers.reject", map[string]int{"peer_id": peerID}, nil)
}

// BlockPeer blocks a peer permanently.
func (b *Bridge) BlockPeer(peerID int) {
	b.callAsync("peers.block", map[string]int{"peer_id": peerID}, func(_ json.RawMessage) {
		go loadPeers()
	})
}

// SetConfig sets a daemon configuration key/value.
func (b *Bridge) SetConfig(key, value string) {
	b.callAsync("config.set", map[string]string{"key": key, "value": value}, nil)
}

// RefreshPeers reloads the peer list from the daemon.
func (b *Bridge) RefreshPeers() {
	go loadPeers()
}
