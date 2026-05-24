package rpc

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"

	"p2p-chat/internal/config"
	"p2p-chat/internal/discovery"
	"p2p-chat/internal/media"
	"p2p-chat/internal/network"
	"p2p-chat/internal/storage"
)

type DaemonStatus struct {
	Status        string `json:"status"` // "idle" | "connected" | "in_call"
	PeerConnected bool   `json:"peer_connected"`
	CallActive    bool   `json:"call_active"`
}

type ActiveCallInfo struct {
	mu             sync.Mutex
	CallID         string
	PeerID         uint
	CallType       string
	Active         bool
	Screenshare    bool
	InputDevice    string
	OutputDevice   string
	PeerAddr       string // IP address of the remote peer (no port)
	RemoteRTPPort  int    // RTPPortBase advertised by the remote side
}

var (
	activeCall   ActiveCallInfo
	pendingPeers sync.Map // publicKey -> storage.Peer (pending approval)
	notifySrv    *Server  // set by RegisterHandlers; used to push notifications from goroutines
)

// RegisterHandlers wires all JSON-RPC methods to the server.
func RegisterHandlers(srv *Server) {
	notifySrv = srv
	srv.Register("peers.list", handlePeersList)
	srv.Register("peers.approve", handlePeersApprove)
	srv.Register("peers.reject", handlePeersReject)
	srv.Register("peers.block", handlePeersBlock)
	srv.Register("peers.remove", handlePeersRemove)
	srv.Register("message.send", handleMessageSend)
	srv.Register("message.history", handleMessageHistory)
	srv.Register("call.start", handleCallStart)
	srv.Register("call.accept", handleCallAccept)
	srv.Register("call.reject", handleCallReject)
	srv.Register("call.hangup", handleCallHangup)
	srv.Register("call.mute", handleCallMute)
	srv.Register("screenshare.start", handleScreenshareStart)
	srv.Register("screenshare.stop", handleScreenshareStop)
	srv.Register("config.get", handleConfigGet)
	srv.Register("config.set", handleConfigSet)
	srv.Register("daemon.status", handleDaemonStatus)
	srv.Register("media.list_devices", handleMediaListDevices)
}

func handlePeersList(params json.RawMessage) (interface{}, error) {
	peers, err := storage.ListPeers()
	if err != nil {
		return nil, err
	}

	type peerDTO struct {
		ID                   uint       `json:"id"`
		PublicKey            string     `json:"public_key"`
		DisplayName          string     `json:"display_name"`
		Hostname             string     `json:"hostname"`
		Status               string     `json:"status"`
		LastSeen             *time.Time `json:"last_seen"`
		Approved             bool       `json:"approved"`
		AwaitingTheirApproval bool      `json:"awaiting_their_approval"`
	}

	result := make([]peerDTO, len(peers))
	for i, p := range peers {
		status := "offline"
		if sess := network.GetActiveSession(); sess != nil && sess.Peer().PeerID == p.ID {
			status = "connected"
		} else if discovery.IsDiscovered(p.PublicKey) {
			status = "discovered"
		}
		result[i] = peerDTO{
			ID:                   p.ID,
			PublicKey:            p.PublicKey,
			DisplayName:          p.DisplayName,
			Hostname:             p.Hostname,
			Status:               status,
			LastSeen:             p.LastSeenAt,
			Approved:             !p.ApprovedAt.IsZero(),
			AwaitingTheirApproval: network.IsAwaitingTheirApproval(p.PublicKey),
		}
	}
	return result, nil
}

func handlePeersApprove(params json.RawMessage) (interface{}, error) {
	var p struct {
		PeerID uint `json:"peer_id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	if err := storage.ApprovePeer(p.PeerID); err != nil {
		return nil, err
	}
	if peer, err := storage.GetPeerByID(p.PeerID); err == nil && peer != nil {
		network.ConnectIfPending(peer.PublicKey)
	}
	discovery.Announce()
	return map[string]bool{"ok": true}, nil
}

func handlePeersReject(params json.RawMessage) (interface{}, error) {
	var p struct {
		PeerID uint `json:"peer_id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	if err := storage.RejectPeer(p.PeerID); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func handlePeersBlock(params json.RawMessage) (interface{}, error) {
	var p struct {
		PeerID uint `json:"peer_id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	if err := storage.BlockPeer(p.PeerID); err != nil {
		return nil, err
	}
	// If there's an active session with this peer, close it
	sess := network.GetActiveSession()
	if sess != nil {
		peer, _ := storage.GetPeerByID(p.PeerID)
		if peer != nil && sess.Peer().PublicKey == peer.PublicKey {
			sess.Close()
		}
	}
	return map[string]bool{"ok": true}, nil
}

func handlePeersRemove(params json.RawMessage) (interface{}, error) {
	var p struct {
		PeerID uint `json:"peer_id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	sess := network.GetActiveSession()
	if sess != nil {
		peer, _ := storage.GetPeerByID(p.PeerID)
		if peer != nil && sess.Peer().PublicKey == peer.PublicKey {
			sess.Close()
		}
	}
	if err := storage.DeletePeer(p.PeerID); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

type audioDevice struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

func handleMediaListDevices(_ json.RawMessage) (interface{}, error) {
	return map[string]interface{}{
		"inputs":  listPactlDevices("sources"),
		"outputs": listPactlDevices("sinks"),
	}, nil
}

func listPactlDevices(kind string) []audioDevice {
	devices := []audioDevice{{Name: "", Label: "Défaut (système)"}}
	out, err := exec.Command("pactl", "list", kind).Output()
	if err != nil {
		return devices
	}
	var name, desc string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "Name: "):
			name = strings.TrimPrefix(line, "Name: ")
			desc = ""
		case strings.HasPrefix(line, "Description: ") && name != "":
			desc = strings.TrimPrefix(line, "Description: ")
			label := desc
			if label == "" {
				label = name
			}
			devices = append(devices, audioDevice{Name: name, Label: label})
			name = ""
		}
	}
	return devices
}

func handleMessageSend(params json.RawMessage) (interface{}, error) {
	var p struct {
		PeerID  uint   `json:"peer_id"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}

	sess := network.GetActiveSession()
	if sess == nil {
		return nil, fmt.Errorf("peer not connected")
	}
	peerID := sess.Peer().PeerID
	if p.PeerID != 0 && p.PeerID != peerID {
		return nil, fmt.Errorf("peer not connected")
	}

	now := time.Now()
	msg := &storage.Message{
		PeerID:    peerID,
		Direction: "out",
		Content:   p.Content,
		SentAt:    now,
		Delivered: false,
	}
	if err := storage.SaveMessage(msg); err != nil {
		return nil, err
	}

	netMsg, err := network.MakeMessage("chat", network.ChatPayload{
		MessageID: fmt.Sprintf("%d", msg.ID),
		Content:   p.Content,
		SentAt:    now.Format(time.RFC3339),
	})
	if err != nil {
		return nil, err
	}
	if err := sess.Send(netMsg); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"message_id": msg.ID,
		"sent_at":    now,
	}, nil
}

func handleMessageHistory(params json.RawMessage) (interface{}, error) {
	var p struct {
		PeerID uint `json:"peer_id"`
		Limit  int  `json:"limit"`
		Offset int  `json:"offset"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	if p.Limit == 0 {
		p.Limit = 50
	}

	messages, err := storage.GetMessages(p.PeerID, p.Limit, p.Offset)
	if err != nil {
		return nil, err
	}

	type msgDTO struct {
		ID        uint      `json:"id"`
		Direction string    `json:"direction"`
		Content   string    `json:"content"`
		SentAt    time.Time `json:"sent_at"`
		Delivered bool      `json:"delivered"`
	}
	result := make([]msgDTO, len(messages))
	for i, m := range messages {
		result[i] = msgDTO{
			ID:        m.ID,
			Direction: m.Direction,
			Content:   m.Content,
			SentAt:    m.SentAt,
			Delivered: m.Delivered,
		}
	}
	return result, nil
}

func handleCallStart(params json.RawMessage) (interface{}, error) {
	var p struct {
		PeerID       uint   `json:"peer_id"`
		Type         string `json:"type"`
		InputDevice  string `json:"input_device"`
		OutputDevice string `json:"output_device"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}

	sess := network.GetActiveSession()
	if sess == nil || sess.Peer().PeerID != p.PeerID {
		return nil, fmt.Errorf("peer not connected")
	}

	callID := fmt.Sprintf("call-%d-%d", p.PeerID, time.Now().UnixNano())
	cfg := config.Get()

	offer := network.CallOfferPayload{
		CallID:      callID,
		Type:        p.Type,
		RTPPortBase: cfg.Network.RTPPortBase,
	}

	netMsg, _ := network.MakeMessage("call.offer", offer)
	if err := sess.Send(netMsg); err != nil {
		return nil, err
	}

	peerIP, _, _ := net.SplitHostPort(sess.Peer().Addr)

	activeCall.mu.Lock()
	activeCall.CallID = callID
	activeCall.PeerID = p.PeerID
	activeCall.CallType = p.Type
	activeCall.InputDevice = p.InputDevice
	activeCall.OutputDevice = p.OutputDevice
	activeCall.PeerAddr = peerIP
	activeCall.Active = false // becomes true on accept
	activeCall.mu.Unlock()

	log.Printf("Call offer sent: %s", callID)
	return map[string]string{"call_id": callID}, nil
}

func handleCallAccept(params json.RawMessage) (interface{}, error) {
	var p struct {
		CallID       string `json:"call_id"`
		InputDevice  string `json:"input_device"`
		OutputDevice string `json:"output_device"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}

	sess := network.GetActiveSession()
	if sess == nil {
		return nil, fmt.Errorf("no active session")
	}

	cfg := config.Get()
	answer := network.CallAnswerPayload{
		CallID:      p.CallID,
		RTPPortBase: cfg.Network.RTPPortBase,
	}

	netMsg, _ := network.MakeMessage("call.answer", answer)
	if err := sess.Send(netMsg); err != nil {
		return nil, err
	}

	activeCall.mu.Lock()
	activeCall.Active = true
	peerIP := activeCall.PeerAddr
	remoteRTPPort := activeCall.RemoteRTPPort
	activeCall.mu.Unlock()

	// Prefer device explicitly chosen by the callee; fall back to caller's preference.
	inputDevice := p.InputDevice
	if inputDevice == "" {
		activeCall.mu.Lock()
		inputDevice = activeCall.InputDevice
		activeCall.mu.Unlock()
	}

	// Disable mDNS during call
	discovery.Stop()

	localRTPPort := cfg.Network.RTPPortBase
	go func() {
		if err := media.StartAudioCall(peerIP, localRTPPort, remoteRTPPort, inputDevice); err != nil {
			log.Printf("error starting audio call: %v", err)
			if notifySrv != nil {
				notifySrv.Notify("call.audio_failed", map[string]string{"reason": err.Error()})
			}
		}
	}()

	return map[string]bool{"ok": true}, nil
}

func handleCallReject(params json.RawMessage) (interface{}, error) {
	var p struct {
		CallID string `json:"call_id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}

	sess := network.GetActiveSession()
	if sess == nil {
		return nil, fmt.Errorf("no active session")
	}

	reject := network.CallRejectPayload{
		CallID: p.CallID,
		Reason: "rejected",
	}
	netMsg, _ := network.MakeMessage("call.reject", reject)
	sess.Send(netMsg)

	return map[string]bool{"ok": true}, nil
}

func handleCallHangup(params json.RawMessage) (interface{}, error) {
	var p struct {
		CallID string `json:"call_id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}

	sess := network.GetActiveSession()
	if sess != nil {
		hangup := network.CallHangupPayload{
			CallID: p.CallID,
			Reason: "hangup",
		}
		netMsg, _ := network.MakeMessage("call.hangup", hangup)
		sess.Send(netMsg)
	}

	activeCall.mu.Lock()
	activeCall.Active = false
	activeCall.mu.Unlock()

	media.StopAudioCall()
	media.StopScreenshareSend()
	media.StopScreenshareRecv()

	// Re-enable mDNS
	discovery.Start()

	return map[string]bool{"ok": true}, nil
}

func handleCallMute(params json.RawMessage) (interface{}, error) {
	var p struct {
		Muted bool `json:"muted"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	media.MuteMic(p.Muted)
	return map[string]bool{"ok": true}, nil
}

func handleScreenshareStart(params json.RawMessage) (interface{}, error) {
	var p struct {
		CallID string `json:"call_id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}

	sess := network.GetActiveSession()
	if sess == nil {
		return nil, fmt.Errorf("no active session")
	}

	peerIP, _, _ := net.SplitHostPort(sess.Peer().Addr)
	cfg := config.Get()
	videoRTPPort := cfg.Network.RTPPortBase + 2
	callID := p.CallID

	// Portal interaction blocks until the user picks a source; run async.
	go func() {
		if err := media.StartScreenshareSend(peerIP, videoRTPPort); err != nil {
			log.Printf("screenshare send failed: %v", err)
			if notifySrv != nil {
				notifySrv.Notify("screenshare.failed", map[string]string{"reason": err.Error()})
			}
			return
		}

		codec, width, height := media.VideoSendParams()

		// Tell the peer to open a receiver on videoRTPPort.
		payload := network.ScreenshareStartPayload{
			CallID:  callID,
			RTPPort: videoRTPPort,
			Codec:   codec,
			Width:   width,
			Height:  height,
		}
		if s := network.GetActiveSession(); s != nil {
			netMsg, _ := network.MakeMessage("screenshare.start", payload)
			s.Send(netMsg)
		}
	}()

	return map[string]bool{"ok": true}, nil
}

func handleScreenshareStop(params json.RawMessage) (interface{}, error) {
	var p struct {
		CallID string `json:"call_id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}

	media.StopScreenshareSend()

	sess := network.GetActiveSession()
	if sess != nil {
		stop := network.ScreenshareStopPayload{CallID: p.CallID}
		netMsg, _ := network.MakeMessage("screenshare.stop", stop)
		sess.Send(netMsg)
	}

	return map[string]bool{"ok": true}, nil
}

func handleConfigGet(params json.RawMessage) (interface{}, error) {
	return config.Get(), nil
}

func handleConfigSet(params json.RawMessage) (interface{}, error) {
	var p struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	if err := config.Set(p.Key, p.Value); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func handleDaemonStatus(params json.RawMessage) (interface{}, error) {
	status := "idle"
	peerConnected := network.HasActiveSession()
	callActive := false

	activeCall.mu.Lock()
	callActive = activeCall.Active
	activeCall.mu.Unlock()

	if callActive {
		status = "in_call"
	} else if peerConnected {
		status = "connected"
	}

	return DaemonStatus{
		Status:        status,
		PeerConnected: peerConnected,
		CallActive:    callActive,
	}, nil
}

// HandleNetworkMessage processes messages received over the TCP session.
func HandleNetworkMessage(srv *Server, sess *network.Session, msg *network.Message) {
	switch msg.Type {
	case "chat":
		var payload network.ChatPayload
		if err := network.DecodePayload(msg, &payload); err != nil {
			return
		}
		peer := sess.Peer()
		sentAt, _ := time.Parse(time.RFC3339, payload.SentAt)
		dbMsg := &storage.Message{
			PeerID:    peer.PeerID,
			Direction: "in",
			Content:   payload.Content,
			SentAt:    sentAt,
			Delivered: true,
		}
		storage.SaveMessage(dbMsg)
		srv.Notify("message.received", map[string]interface{}{
			"peer_id":    peer.PeerID,
			"message_id": dbMsg.ID,
			"content":    payload.Content,
			"sent_at":    sentAt,
		})

	case "call.offer":
		var payload network.CallOfferPayload
		if err := network.DecodePayload(msg, &payload); err != nil {
			return
		}
		peer := sess.Peer()
		peerIP, _, _ := net.SplitHostPort(peer.Addr)
		activeCall.mu.Lock()
		activeCall.CallID = payload.CallID
		activeCall.PeerID = peer.PeerID
		activeCall.CallType = payload.Type
		activeCall.PeerAddr = peerIP
		activeCall.RemoteRTPPort = payload.RTPPortBase
		activeCall.mu.Unlock()

		srv.Notify("call.incoming", map[string]interface{}{
			"call_id": payload.CallID,
			"peer_id": peer.PeerID,
			"type":    payload.Type,
		})

	case "call.answer":
		var payload network.CallAnswerPayload
		if err := network.DecodePayload(msg, &payload); err != nil {
			return
		}
		activeCall.mu.Lock()
		activeCall.Active = true
		peerIP := activeCall.PeerAddr
		inputDevice := activeCall.InputDevice
		activeCall.mu.Unlock()

		cfg := config.Get()
		localRTPPort := cfg.Network.RTPPortBase
		remoteRTPPort := payload.RTPPortBase

		discovery.Stop()
		go func() {
			if err := media.StartAudioCall(peerIP, localRTPPort, remoteRTPPort, inputDevice); err != nil {
				log.Printf("error starting audio call: %v", err)
				srv.Notify("call.audio_failed", map[string]string{"reason": err.Error()})
			}
		}()

		srv.Notify("call.accepted", map[string]interface{}{
			"call_id": payload.CallID,
		})

	case "call.reject":
		var payload network.CallRejectPayload
		if err := network.DecodePayload(msg, &payload); err != nil {
			return
		}
		srv.Notify("call.rejected", map[string]interface{}{
			"call_id": payload.CallID,
		})

	case "call.hangup":
		var payload network.CallHangupPayload
		if err := network.DecodePayload(msg, &payload); err != nil {
			return
		}
		activeCall.mu.Lock()
		activeCall.Active = false
		activeCall.mu.Unlock()
		media.StopAudioCall()
		media.StopScreenshareSend()
		media.StopScreenshareRecv()
		discovery.Start()
		srv.Notify("call.ended", map[string]interface{}{
			"call_id": payload.CallID,
			"reason":  "remote_hangup",
		})

	case "screenshare.start":
		var payload network.ScreenshareStartPayload
		if err := network.DecodePayload(msg, &payload); err != nil {
			return
		}
		go func() {
			shmKey, err := media.StartScreenshareRecv(payload.RTPPort, payload.Codec, payload.Width, payload.Height)
			if err != nil {
				log.Printf("screenshare recv failed: %v", err)
				return
			}
			srv.Notify("screenshare.stream_ready", map[string]interface{}{
				"shm_key": shmKey,
				"width":   payload.Width,
				"height":  payload.Height,
			})
		}()

	case "screenshare.stop":
		var payload network.ScreenshareStopPayload
		if err := network.DecodePayload(msg, &payload); err != nil {
			return
		}
		media.StopScreenshareRecv()
		srv.Notify("screenshare.stopped", map[string]interface{}{
			"call_id": payload.CallID,
		})

	case "ping":
		pong, _ := network.MakeMessage("pong", nil)
		sess.Send(pong)

	case "pong":
		// keepalive ack — no action needed

	default:
		log.Printf("unknown message type: %s", msg.Type)
	}
}
