package ui

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	miqtqml "github.com/mappu/miqt/qt6/qml"
	"github.com/mappu/miqt/qt6/multimedia"

	"p2p-chat/internal/config"
	"p2p-chat/internal/notify"
	"p2p-chat/ui/models"
	uirpc "p2p-chat/ui/rpc"
	"p2p-chat/ui/video"
)

// cfgPropToKey maps QML property names on the cfg map to daemon config keys.
var cfgPropToKey = map[string]string{
	"displayName":  "identity.display_name",
	"videoCodec":   "media.video_codec",
	"videoMaxRes":  "media.video_max_res",
	"videoMaxFPS":  "media.video_max_fps",
	"videoBitrate": "media.video_bitrate",
	"audioBitrate": "media.audio_bitrate",
	"tcpPort":      "network.port",
	"rtpPortBase":  "network.rtp_port_base",
}

var (
	app          *qt6.QApplication
	engine       *miqtqml.QQmlApplicationEngine
	cfgMap       *miqtqml.QQmlPropertyMap
	rpcClient    *uirpc.Client
	peerModel    *models.PeerModel
	msgModel     *models.MessageModel
	shmVideoSink = video.NewSHMVideoSink()
	videoQSink   *multimedia.QVideoSink // registered from QML via videoSinkMap

	// windowActive tracks whether the app window currently has focus.
	// Only accessed from the Qt main thread.
	windowActive = true

	// soundMsgReceivedCount increments each time an incoming message arrives;
	// QML watches this property to trigger the message-received sound.
	soundMsgReceivedCount uint
)

// Run starts the Qt UI on the calling goroutine (must be the main OS thread).
func Run() {
	app = qt6.NewQApplication(os.Args)
	qt6.QGuiApplication_SetQuitOnLastWindowClosed(false)
	qt6.QCoreApplication_SetApplicationName("p2p-chat")
	qt6.QCoreApplication_SetApplicationVersion("1.0")
	qt6.QCoreApplication_SetOrganizationName("p2p-chat")

	engine = miqtqml.NewQQmlApplicationEngine()

	// Connect to daemon RPC with retry
	var err error
	rpcClient, err = connectRPC()
	if err != nil {
		log.Printf("UI: RPC connect failed: %v", err)
	}

	// Create models
	peerModel = models.NewPeerModel()
	msgModel = models.NewMessageModel()

	// Set role names so QML can access named roles
	peerRoles := map[int][]byte{
		models.PeerRoleID:                   []byte("peerId"),
		models.PeerRolePublicKey:            []byte("publicKey"),
		models.PeerRoleDisplayName:          []byte("displayName"),
		models.PeerRoleHostname:             []byte("hostname"),
		models.PeerRoleStatus:               []byte("status"),
		models.PeerRoleLastSeen:             []byte("lastSeen"),
		models.PeerRoleApproved:             []byte("approved"),
		models.PeerRoleAwaitingTheirApproval: []byte("awaitingTheirApproval"),
	}
	peerModel.Model().SetItemRoleNames(peerRoles)

	msgRoles := map[int][]byte{
		models.MsgRoleID:        []byte("msgId"),
		models.MsgRoleDirection: []byte("direction"),
		models.MsgRoleContent:   []byte("content"),
		models.MsgRoleSentAt:    []byte("sentAt"),
		models.MsgRoleDelivered: []byte("delivered"),
	}
	msgModel.Model().SetItemRoleNames(msgRoles)

	// Expose models via QML root context
	ctx := engine.RootContext()
	ctx.SetContextProperty("peerModel", peerModel.Model().QAbstractItemModel.QObject)
	ctx.SetContextProperty("messageModel", msgModel.Model().QAbstractItemModel.QObject)

	bridge := newBridge()

	// Command map: QML writes JSON-encoded commands here; OnValueChanged dispatches to Go.
	cmdMap := miqtqml.NewQQmlPropertyMap()
	cmdMap.OnValueChanged(func(key string, raw *qt6.QVariant) {
		dispatchBridgeCmd(bridge, key, raw.ToString())
	})

	// Initialize string context properties
	ctx.SetContextProperty2("daemonStatus", qt6.NewQVariant11("idle"))
	ctx.SetContextProperty2("incomingCallID", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("incomingCallType", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("incomingCallerName", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("pendingApprovalKey", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("pendingApprovalName", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("pendingApprovalPeerID", qt6.NewQVariant5(uint(0)))
	ctx.SetContextProperty2("screenshareSHMKey", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("screenshareWidth", qt6.NewQVariant5(uint(0)))
	ctx.SetContextProperty2("screenshareHeight", qt6.NewQVariant5(uint(0)))
	ctx.SetContextProperty2("screenshareFailed", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("callAudioFailed", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("callEndedReason", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("audioDevicesJSON", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("audioAttributionsJSON", qt6.NewQVariant11(buildAudioAttributionsJSON()))
	ctx.SetContextProperty2("soundMsgReceived", qt6.NewQVariant5(uint(0)))

	// videoSinkMap lets QML register its VideoOutput.videoSink so we can push
	// screenshare frames directly into the Qt Quick video pipeline.
	// QML writes: videoSinkMap["sink"] = videoOutput.videoSink
	videoSinkMap := miqtqml.NewQQmlPropertyMap()
	videoSinkMap.OnValueChanged(func(key string, value *qt6.QVariant) {
		if key != "sink" {
			return
		}
		// QVariant holds a QObject* when set from QML with a Qt object value.
		// Data() returns a pointer to the internally stored QObject*.
		ptr := *(*unsafe.Pointer)(value.Data())
		if ptr == nil {
			return
		}
		videoQSink = multimedia.UnsafeNewQVideoSink(ptr)
		log.Printf("video sink registered from QML (%p)", ptr)
	})
	ctx.SetContextProperty("videoSinkMap", videoSinkMap.QObject)

	// Config property map: QML reads/writes cfg.xxx; OnValueChanged saves to daemon
	cfgMap = miqtqml.NewQQmlPropertyMap()
	// Pre-seed string keys so QML doesn't see undefined before LoadConfig completes.
	cfgMap.Insert("displayName", qt6.NewQVariant11(""))
	cfgMap.Insert("publicKey", qt6.NewQVariant11(""))
	cfgMap.Insert("videoCodec", qt6.NewQVariant11(""))
	cfgMap.Insert("videoMaxRes", qt6.NewQVariant11(""))
	cfgMap.Insert("videoBitrate", qt6.NewQVariant5(uint(0)))
	cfgMap.OnValueChanged(func(key string, value *qt6.QVariant) {
		// Convert camelCase property name to dotted config key (first camel boundary → dot)
		// e.g. videoCodec → media.video_codec is handled by cfgPropToKey
		configKey, ok := cfgPropToKey[key]
		if !ok {
			return
		}
		if err := config.Set(configKey, value.ToString()); err != nil {
			log.Printf("cfg.Set %s: %v", configKey, err)
		}
	})
	ctx.SetContextProperty("cfg", cfgMap.QObject)

	// Load QML file from disk
	qmlPath := qmlMainFile()
	engine.LoadWithFilePath(qmlPath)

	// Expose cmdMap to the JS global scope so the bridge JS object can write to it,
	// then define a `bridge` JS object whose methods forward calls via cmdMap.
	// QML components read `bridge` from the JS global scope.
	cmdJSVal := engine.NewQObject(cmdMap.QObject)
	engine.GlobalObject().SetProperty("bridgeCmds", cmdJSVal)
	bridgeVal := engine.Evaluate(`(function() {
		var _n = 0;
		function n() { return ++_n; }
		return {
			LoadHistory:      function(peerID)                             { bridgeCmds.loadHistory      = JSON.stringify({n:n(), peerID:peerID}); },
			SendMessage:      function(peerID, content)                    { bridgeCmds.sendMessage      = JSON.stringify({n:n(), peerID:peerID, content:content}); },
			StartCall:        function(peerID, callType, inDev, outDev)    { bridgeCmds.startCall        = JSON.stringify({n:n(), peerID:peerID, callType:callType, inputDevice:inDev||"", outputDevice:outDev||""}); },
			HangUp:           function(callID)                             { bridgeCmds.hangUp           = JSON.stringify({n:n(), callID:callID}); },
			StartScreenshare: function(callID)                             { bridgeCmds.startScreenshare = JSON.stringify({n:n(), callID:callID}); },
			StopScreenshare:  function(callID)                             { bridgeCmds.stopScreenshare  = JSON.stringify({n:n(), callID:callID}); },
			AcceptCall:       function(callID, inDev, outDev)               { bridgeCmds.acceptCall       = JSON.stringify({n:n(), callID:callID, inputDevice:inDev||"", outputDevice:outDev||""}); },
			RejectCall:       function(callID)                             { bridgeCmds.rejectCall       = JSON.stringify({n:n(), callID:callID}); },
			ApprovePeer:      function(peerID)                             { bridgeCmds.approvePeer      = JSON.stringify({n:n(), peerID:peerID}); },
			RejectPeer:       function(peerID)                             { bridgeCmds.rejectPeer       = JSON.stringify({n:n(), peerID:peerID}); },
			RemovePeer:       function(peerID)                             { bridgeCmds.removePeer       = JSON.stringify({n:n(), peerID:peerID}); },
			BlockPeer:        function(peerID)                             { bridgeCmds.blockPeer        = JSON.stringify({n:n(), peerID:peerID}); },
			GetAudioDevices:  function()                                   { bridgeCmds.getAudioDevices  = JSON.stringify({n:n()}); },
			MuteMic:          function(muted)                              { bridgeCmds.muteMic          = JSON.stringify({n:n(), muted:muted}); }
		};
	})()`)
	if bridgeVal.IsError() {
		log.Printf("bridge JS setup error: %v", bridgeVal.ToString())
	}
	engine.GlobalObject().SetProperty("bridge", bridgeVal)

	if rpcClient != nil {
		go loadPeers()
		go loadDaemonStatus()
		bridge.LoadConfig()
	}

	qt6.QApplication_Exec()
}

func qmlMainFile() string {
	exe, err := os.Executable()
	if err != nil {
		return "ui/qml/main.qml"
	}
	dir := filepath.Dir(exe)
	candidates := []string{
		filepath.Join(dir, "ui", "qml", "main.qml"),       // installed: binary next to ui/
		filepath.Join(dir, "..", "ui", "qml", "main.qml"), // dev: binary in bin/
	}
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dataHome = filepath.Join(home, ".local", "share")
		}
	}
	if dataHome != "" {
		candidates = append(candidates, filepath.Join(dataHome, "p2p-chat", "ui", "qml", "main.qml"))
	}
	for _, p := range candidates {
		if abs, err := filepath.Abs(p); err == nil {
			if _, err := os.Stat(abs); err == nil {
				return abs
			}
		}
	}
	return "ui/qml/main.qml"
}

func connectRPC() (*uirpc.Client, error) {
	var client *uirpc.Client
	var err error
	for i := 0; i < 20; i++ {
		client, err = uirpc.NewClient(handleNotification)
		if err == nil {
			return client, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, err
}

// handleNotification is called from the RPC reader goroutine.
// It schedules the actual dispatch on the Qt main thread.
func handleNotification(method string, params json.RawMessage) {
	mainthread.Start(func() {
		dispatchNotification(method, params)
	})
}

func dispatchNotification(method string, params json.RawMessage) {
	ctx := engine.RootContext()

	switch method {
	case "peer.discovered":
		var p struct {
			PublicKey   string `json:"public_key"`
			DisplayName string `json:"display_name"`
			Hostname    string `json:"hostname"`
		}
		json.Unmarshal(params, &p)
		peerModel.AddPeer(models.PeerData{
			PublicKey:   p.PublicKey,
			DisplayName: p.DisplayName,
			Hostname:    p.Hostname,
			Status:      "discovered",
		})
		go loadPeers()

	case "peer.lost":
		var p struct {
			PublicKey string `json:"public_key"`
		}
		json.Unmarshal(params, &p)
		peerModel.RemovePeer(p.PublicKey)
		go loadPeers()

	case "peer.approval_request":
		var p struct {
			PeerID      uint   `json:"peer_id"`
			PublicKey   string `json:"public_key"`
			DisplayName string `json:"display_name"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("pendingApprovalName", qt6.NewQVariant11(p.DisplayName))
		ctx.SetContextProperty2("pendingApprovalPeerID", qt6.NewQVariant5(p.PeerID))
		ctx.SetContextProperty2("pendingApprovalKey", qt6.NewQVariant11(p.PublicKey))

	case "message.received":
		var p struct {
			PeerID    uint      `json:"peer_id"`
			MessageID uint      `json:"message_id"`
			Content   string    `json:"content"`
			SentAt    time.Time `json:"sent_at"`
		}
		json.Unmarshal(params, &p)
		msgModel.Append(models.MessageData{
			ID:        p.MessageID,
			Direction: "in",
			Content:   p.Content,
			SentAt:    p.SentAt,
			Delivered: true,
		})
		soundMsgReceivedCount++
		ctx.SetContextProperty2("soundMsgReceived", qt6.NewQVariant5(soundMsgReceivedCount))
		// An incoming message proves the session is live — fix stale offline status.
		peerModel.MarkConnected(p.PeerID)
		go loadDaemonStatus()
		if !windowActive {
			displayName := peerModel.DisplayName(p.PeerID)
			if displayName == "" {
				displayName = "Inconnu"
			}
			go notify.SendMessage(displayName, p.Content)
		}

	case "screenshare.stopped":
		shmVideoSink.StopStreaming()
		ctx.SetContextProperty2("screenshareSHMKey", qt6.NewQVariant11(""))

	case "call.accepted":
		// Peer accepted our outgoing call — audio is starting on the daemon side.
		// Nothing extra needed in the UI (we're already on CallScreen).

	case "call.rejected":
		var p struct {
			CallID string `json:"call_id"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("callEndedReason", qt6.NewQVariant11("rejected"))

	case "call.ended":
		shmVideoSink.StopStreaming()
		ctx.SetContextProperty2("screenshareSHMKey", qt6.NewQVariant11(""))
		ctx.SetContextProperty2("callEndedReason", qt6.NewQVariant11("remote_hangup"))

	case "call.incoming":
		var p struct {
			CallID string `json:"call_id"`
			PeerID uint   `json:"peer_id"`
			Type   string `json:"type"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("callAudioFailed", qt6.NewQVariant11(""))
		ctx.SetContextProperty2("callEndedReason", qt6.NewQVariant11(""))
		ctx.SetContextProperty2("incomingCallID", qt6.NewQVariant11(p.CallID))
		ctx.SetContextProperty2("incomingCallType", qt6.NewQVariant11(p.Type))
		ctx.SetContextProperty2("incomingCallerName", qt6.NewQVariant11(peerModel.DisplayName(p.PeerID)))
		peerModel.MarkConnected(p.PeerID)
		go loadDaemonStatus()
		if !windowActive {
			displayName := peerModel.DisplayName(p.PeerID)
			if displayName == "" {
				displayName = "Inconnu"
			}
			capturedCallID := p.CallID
			notify.SendIncomingCall(displayName, capturedCallID,
				func() {
					ShowWindow()
				},
				func() {
					mainthread.Start(func() {
						engine.RootContext().SetContextProperty2("incomingCallID", qt6.NewQVariant11(""))
					})
					if rpcClient != nil {
						go rpcClient.Call("call.reject", map[string]string{"call_id": capturedCallID}, nil)
					}
				},
			)
		}

	case "call.audio_failed":
		var p struct {
			Reason string `json:"reason"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("callAudioFailed", qt6.NewQVariant11(p.Reason))

	case "screenshare.failed":
		var p struct {
			Reason string `json:"reason"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("screenshareFailed", qt6.NewQVariant11(p.Reason))

	case "screenshare.stream_ready":
		var p struct {
			SHMKey string `json:"shm_key"`
			Width  uint32 `json:"width"`
			Height uint32 `json:"height"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("screenshareSHMKey", qt6.NewQVariant11(p.SHMKey))
		ctx.SetContextProperty2("screenshareWidth", qt6.NewQVariant5(uint(p.Width)))
		ctx.SetContextProperty2("screenshareHeight", qt6.NewQVariant5(uint(p.Height)))
		if videoQSink != nil {
			shmVideoSink.StartStreaming(p.SHMKey, p.Width, p.Height, videoQSink)
		}

	case "daemon.status":
		var p struct {
			Status string `json:"status"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("daemonStatus", qt6.NewQVariant11(p.Status))
		go loadPeers()
	}
}

func loadPeers() {
	if rpcClient == nil {
		return
	}
	var result json.RawMessage
	if err := rpcClient.Call("peers.list", nil, &result); err != nil {
		log.Printf("peers.list: %v", err)
		return
	}
	mainthread.Start(func() {
		peerModel.SetFromJSON(result)
	})
}

func loadDaemonStatus() {
	if rpcClient == nil {
		return
	}
	var result json.RawMessage
	if err := rpcClient.Call("daemon.status", nil, &result); err != nil {
		log.Printf("daemon.status: %v", err)
		return
	}
	mainthread.Start(func() {
		var p struct {
			Status string `json:"status"`
		}
		if json.Unmarshal(result, &p) == nil {
			engine.RootContext().SetContextProperty2("daemonStatus", qt6.NewQVariant11(p.Status))
		}
	})
}

// dispatchBridgeCmd is called by cmdMap.OnValueChanged to route QML bridge calls to Go.
func dispatchBridgeCmd(b *Bridge, key, raw string) {
	data := []byte(raw)
	switch key {
	case "loadHistory":
		var args struct {
			PeerID int `json:"peerID"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.LoadHistory(args.PeerID)
		}
	case "sendMessage":
		var args struct {
			PeerID  int    `json:"peerID"`
			Content string `json:"content"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.SendMessage(args.PeerID, args.Content)
		}
	case "startCall":
		var args struct {
			PeerID       int    `json:"peerID"`
			CallType     string `json:"callType"`
			InputDevice  string `json:"inputDevice"`
			OutputDevice string `json:"outputDevice"`
		}
		if json.Unmarshal(data, &args) == nil {
			engine.RootContext().SetContextProperty2("callEndedReason", qt6.NewQVariant11(""))
			b.StartCall(args.PeerID, args.CallType, args.InputDevice, args.OutputDevice)
		}
	case "hangUp":
		var args struct {
			CallID string `json:"callID"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.HangUp(args.CallID)
		}
	case "startScreenshare":
		var args struct {
			CallID string `json:"callID"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.StartScreenshare(args.CallID)
		}
	case "stopScreenshare":
		var args struct {
			CallID string `json:"callID"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.StopScreenshare(args.CallID)
		}
	case "acceptCall":
		var args struct {
			CallID       string `json:"callID"`
			InputDevice  string `json:"inputDevice"`
			OutputDevice string `json:"outputDevice"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.AcceptCall(args.CallID, args.InputDevice, args.OutputDevice)
		}
	case "rejectCall":
		var args struct {
			CallID string `json:"callID"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.RejectCall(args.CallID)
		}
	case "approvePeer":
		var args struct {
			PeerID int `json:"peerID"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.ApprovePeer(args.PeerID)
		}
	case "rejectPeer":
		var args struct {
			PeerID int `json:"peerID"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.RejectPeer(args.PeerID)
		}
	case "removePeer":
		var args struct {
			PeerID int `json:"peerID"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.RemovePeer(args.PeerID)
		}
	case "getAudioDevices":
		b.GetAudioDevices()
	case "muteMic":
		var args struct {
			Muted bool `json:"muted"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.MuteMic(args.Muted)
		}
	case "blockPeer":
		var args struct {
			PeerID int `json:"peerID"`
		}
		if json.Unmarshal(data, &args) == nil {
			b.BlockPeer(args.PeerID)
		}
	case "windowActive":
		var args struct {
			Active bool `json:"active"`
		}
		if json.Unmarshal(data, &args) == nil {
			windowActive = args.Active
		}
	}
}

// Quit asks the Qt event loop to exit. Safe to call from any goroutine.
func Quit() {
	mainthread.Start(func() {
		qt6.QCoreApplication_Quit()
	})
}

// ShowWindow brings the main window to front, safe to call from any goroutine.
func ShowWindow() {
	if engine == nil {
		log.Println("ShowWindow: engine not ready")
		return
	}
	mainthread.Start(func() {
		objs := engine.RootObjects()
		if len(objs) == 0 {
			log.Println("ShowWindow: no root objects (QML failed to load?)")
			return
		}
		obj := objs[0]
		qt6.QMetaObject_InvokeMethod4(obj, "show")
		qt6.QMetaObject_InvokeMethod4(obj, "raise")
	})
}
