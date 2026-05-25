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

// StartCall initiates an outgoing call with optional device preferences.
func (b *Bridge) StartCall(peerID int, callType, inputDevice, outputDevice string) {
	b.callAsync("call.start", map[string]interface{}{
		"peer_id":       peerID,
		"type":          callType,
		"input_device":  inputDevice,
		"output_device": outputDevice,
	}, nil)
}

// AcceptCall accepts an incoming call. Pass empty strings for inputDevice /
// outputDevice to use the system default PipeWire source/sink.
func (b *Bridge) AcceptCall(callID, inputDevice, outputDevice string) {
	b.callAsync("call.accept", map[string]string{
		"call_id":       callID,
		"input_device":  inputDevice,
		"output_device": outputDevice,
	}, nil)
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

// RemovePeer permanently deletes a peer and all associated data.
func (b *Bridge) RemovePeer(peerID int) {
	b.callAsync("peers.remove", map[string]int{"peer_id": peerID}, func(_ json.RawMessage) {
		go loadPeers()
	})
}

// GetAudioDevices fetches available audio input/output devices and updates the
// audioDevicesJSON context property with a JSON object {inputs:[...], outputs:[...]}.
func (b *Bridge) GetAudioDevices() {
	b.callAsync("media.list_devices", nil, func(raw json.RawMessage) {
		engine.RootContext().SetContextProperty2("audioDevicesJSON", qt6.NewQVariant11(string(raw)))
	})
}

// MuteMic mutes or unmutes the local microphone during an active call.
func (b *Bridge) MuteMic(muted bool) {
	b.callAsync("call.mute", map[string]bool{"muted": muted}, nil)
}

// BlockPeer blocks a peer permanently.
func (b *Bridge) BlockPeer(peerID int) {
	b.callAsync("peers.block", map[string]int{"peer_id": peerID}, func(_ json.RawMessage) {
		go loadPeers()
	})
}

// LoadConfig fetches the current config from the daemon and populates the cfg QQmlPropertyMap.
func (b *Bridge) LoadConfig() {
	b.callAsync("config.get", nil, func(raw json.RawMessage) {
		var c struct {
			Identity struct {
				DisplayName string `json:"display_name"`
				PublicKey   string `json:"public_key"`
			} `json:"identity"`
			Network struct {
				Port        int `json:"port"`
				RTPPortBase int `json:"rtp_port_base"`
			} `json:"network"`
			Media struct {
				VideoCodec   string `json:"video_codec"`
				VideoMaxRes  string `json:"video_max_res"`
				VideoMaxFPS  int    `json:"video_max_fps"`
				VideoBitrate int    `json:"video_bitrate"`
				AudioBitrate int    `json:"audio_bitrate"`
			} `json:"media"`
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			log.Printf("LoadConfig: %v", err)
			return
		}
		cfgMap.Insert("displayName", qt6.NewQVariant11(c.Identity.DisplayName))
		cfgMap.Insert("publicKey", qt6.NewQVariant11(c.Identity.PublicKey))
		cfgMap.Insert("videoCodec", qt6.NewQVariant11(c.Media.VideoCodec))
		cfgMap.Insert("videoMaxRes", qt6.NewQVariant11(c.Media.VideoMaxRes))
		cfgMap.Insert("videoMaxFPS", qt6.NewQVariant5(uint(c.Media.VideoMaxFPS)))
		cfgMap.Insert("videoBitrate", qt6.NewQVariant5(uint(c.Media.VideoBitrate)))
		cfgMap.Insert("audioBitrate", qt6.NewQVariant5(uint(c.Media.AudioBitrate)))
		cfgMap.Insert("tcpPort", qt6.NewQVariant5(uint(c.Network.Port)))
		cfgMap.Insert("rtpPortBase", qt6.NewQVariant5(uint(c.Network.RTPPortBase)))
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
