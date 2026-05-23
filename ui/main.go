package ui

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"
	miqtqml "github.com/mappu/miqt/qt6/qml"

	"p2p-chat/internal/config"
	"p2p-chat/ui/models"
	uirpc "p2p-chat/ui/rpc"
)

// cfgPropToKey maps QML property names on the cfg map to daemon config keys.
var cfgPropToKey = map[string]string{
	"displayName": "identity.display_name",
	"videoCodec":  "media.video_codec",
	"videoMaxRes": "media.video_max_res",
	"videoMaxFPS": "media.video_max_fps",
	"audioBitrate": "media.audio_bitrate",
	"tcpPort":     "network.port",
	"rtpPortBase": "network.rtp_port_base",
}

var (
	app       *qt6.QApplication
	engine    *miqtqml.QQmlApplicationEngine
	cfgMap    *miqtqml.QQmlPropertyMap
	rpcClient *uirpc.Client
	peerModel *models.PeerModel
	msgModel  *models.MessageModel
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
		models.PeerRoleID:          []byte("peerId"),
		models.PeerRolePublicKey:   []byte("publicKey"),
		models.PeerRoleDisplayName: []byte("displayName"),
		models.PeerRoleHostname:    []byte("hostname"),
		models.PeerRoleStatus:      []byte("status"),
		models.PeerRoleLastSeen:    []byte("lastSeen"),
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

	// Expose models and bridge via QML root context
	ctx := engine.RootContext()
	ctx.SetContextProperty("peerModel", peerModel.Model().QAbstractItemModel.QObject)
	ctx.SetContextProperty("messageModel", msgModel.Model().QAbstractItemModel.QObject)

	bridge := newBridge()
	ctx.SetContextProperty("bridge", bridge.QObject)

	// Initialize string context properties
	ctx.SetContextProperty2("daemonStatus", qt6.NewQVariant11("idle"))
	ctx.SetContextProperty2("incomingCallID", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("incomingCallType", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("pendingApprovalKey", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("pendingApprovalName", qt6.NewQVariant11(""))
	ctx.SetContextProperty2("screenshareSHMKey", qt6.NewQVariant11(""))

	// Config property map: QML reads/writes cfg.xxx; OnValueChanged saves to daemon
	cfgMap = miqtqml.NewQQmlPropertyMap()
	// Pre-seed string keys so QML doesn't see undefined before LoadConfig completes.
	cfgMap.Insert("displayName", qt6.NewQVariant11(""))
	cfgMap.Insert("publicKey", qt6.NewQVariant11(""))
	cfgMap.Insert("videoCodec", qt6.NewQVariant11(""))
	cfgMap.Insert("videoMaxRes", qt6.NewQVariant11(""))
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

	if rpcClient != nil {
		go loadPeers()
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

	case "peer.lost":
		var p struct {
			PublicKey string `json:"public_key"`
		}
		json.Unmarshal(params, &p)
		peerModel.RemovePeer(p.PublicKey)
		go loadPeers()

	case "peer.approval_request":
		var p struct {
			PublicKey   string `json:"public_key"`
			DisplayName string `json:"display_name"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("pendingApprovalName", qt6.NewQVariant11(p.DisplayName))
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

	case "call.incoming":
		var p struct {
			CallID string `json:"call_id"`
			Type   string `json:"type"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("incomingCallID", qt6.NewQVariant11(p.CallID))
		ctx.SetContextProperty2("incomingCallType", qt6.NewQVariant11(p.Type))

	case "screenshare.stream_ready":
		var p struct {
			SHMKey string `json:"shm_key"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("screenshareSHMKey", qt6.NewQVariant11(p.SHMKey))

	case "daemon.status":
		var p struct {
			Status string `json:"status"`
		}
		json.Unmarshal(params, &p)
		ctx.SetContextProperty2("daemonStatus", qt6.NewQVariant11(p.Status))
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
