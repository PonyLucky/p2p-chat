package main

import (
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/go-gst/go-gst/gst"

	"p2p-chat/internal/config"
	"p2p-chat/internal/discovery"
	"p2p-chat/internal/identity"
	"p2p-chat/internal/media"
	"p2p-chat/internal/network"
	"p2p-chat/internal/notify"
	"p2p-chat/internal/rpc"
	"p2p-chat/internal/storage"
	"p2p-chat/internal/tray"
	"p2p-chat/ui"
)

func init() {
	// Qt requires the UI to run on a thread with a stable OS thread binding.
	runtime.LockOSThread()
}

func main() {
	// Initialize GStreamer
	gst.Init(nil) // nil means use os.Args

	// Load / create config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Initialize identity (Ed25519 key)
	if err := identity.Init(); err != nil {
		log.Fatalf("identity: %v", err)
	}

	// Open SQLite database
	if err := storage.Init(); err != nil {
		log.Fatalf("storage: %v", err)
	}

	// Detect video codec capability
	detectedCodec := media.DetectCodec()
	if cfg.Media.VideoCodec == "av1" && detectedCodec == "h264" {
		log.Println("AV1 not available, forcing H.264")
		config.SetVideoCodec("h264")
	}

	// Initialize D-Bus notifications
	if err := notify.Init(); err != nil {
		log.Printf("notify: %v (notifications disabled)", err)
	}

	// Create and start JSON-RPC server
	rpcServer := rpc.Default()
	rpc.RegisterHandlers(rpcServer)

	// Wire network handlers
	network.SetHandlers(network.Handlers{
		OnApprovalRequest: func(req network.IncomingRequest) {
			peer := &storage.Peer{
				PublicKey:   req.PublicKey,
				DisplayName: req.DisplayName,
				Hostname:    req.Hostname,
			}
			if err := storage.CreatePeer(peer); err != nil {
				// Peer already exists — look it up
				existing, lookupErr := storage.GetPeerByPublicKey(req.PublicKey)
				if lookupErr != nil || existing == nil {
					log.Printf("approval request: cannot store peer: %v", err)
					return
				}
				if !existing.ApprovedAt.IsZero() {
					return // already approved, stale retry
				}
				peer = existing
			}
			network.StorePendingRetry(req.PublicKey, req.Addr)
			rpcServer.Notify("peer.approval_request", map[string]interface{}{
				"peer_id":      peer.ID,
				"public_key":   req.PublicKey,
				"display_name": req.DisplayName,
				"hostname":     req.Hostname,
				"addr":         req.Addr,
			})
		},
		OnMessage: func(sess *network.Session, msg *network.Message) {
			rpc.HandleNetworkMessage(rpcServer, sess, msg)
		},
		OnSessionStart: func(sess *network.Session) {
			rpcServer.Notify("daemon.status", map[string]string{"status": "connected"})
		},
		OnSessionEnd: func(peerID uint) {
			rpcServer.Notify("daemon.status", map[string]string{"status": "idle"})
			discovery.Start()
		},
	})

	// Wire mDNS handlers
	discovery.SetHandlers(discovery.Handlers{
		OnDiscovered: func(entry discovery.PeerEntry) {
			rpcServer.Notify("peer.discovered", map[string]string{
				"public_key":   entry.PublicKey,
				"display_name": entry.DisplayName,
				"hostname":     entry.Hostname,
				"addr":         entry.Addr,
			})
			// Auto-connect when we have the lexicographically smaller public key
			// (tie-breaking so only one side initiates per pair).
			if network.HasActiveSession() || identity.PublicKeyBase58() >= entry.PublicKey {
				return
			}
			go func() {
				if _, err := network.Connect(entry.Addr); err != nil {
					log.Printf("auto-connect to %s (%s): %v", entry.DisplayName, entry.Addr, err)
				}
			}()
		},
		OnLost: func(publicKey string) {
			rpcServer.Notify("peer.lost", map[string]string{
				"public_key": publicKey,
			})
		},
	})

	// Start RPC server
	if err := rpcServer.Start(); err != nil {
		log.Fatalf("rpc server: %v", err)
	}

	// Start mDNS discovery
	if err := discovery.Start(); err != nil {
		log.Printf("discovery: %v", err)
	}

	// Start TCP listener
	if err := network.Listen(); err != nil {
		log.Fatalf("network: %v", err)
	}

	// shutdownCh is closed by onQuit to unblock the main thread (AutostartUI=false).
	shutdownCh := make(chan struct{})

	// Initialize systray. tray.Run() calls systray.Register() which is non-blocking;
	// Qt's GLib event dispatcher handles the appindicator events.
	iconData, _ := readRelativeToExe("assets/icon.png")
	tray.Init(iconData, func() {
		ui.ShowWindow()
	}, func() {
		rpcServer.Stop()
		discovery.Stop()
		tray.Quit()
		if cfg.UI.AutostartUI {
			ui.Quit()
		} else {
			close(shutdownCh)
		}
	})
	tray.Run()

	// Handle shutdown signals in background
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
		<-sigCh
		log.Println("Shutting down...")
		rpcServer.Stop()
		discovery.Stop()
		tray.Quit()
		os.Exit(0)
	}()

	// Block the main thread until the app should exit.
	if cfg.UI.AutostartUI {
		ui.Run()
	} else {
		<-shutdownCh
	}

	// Final cleanup after Qt (or shutdownCh) exits.
	rpcServer.Stop()
	discovery.Stop()
	tray.Quit()
	os.Exit(0)
}

func readRelativeToExe(rel string) ([]byte, error) {
	exe, err := os.Executable()
	if err != nil {
		return os.ReadFile(rel)
	}
	for _, base := range []string{filepath.Dir(exe), filepath.Join(filepath.Dir(exe), "..")} {
		if data, err := os.ReadFile(filepath.Join(base, rel)); err == nil {
			return data, nil
		}
	}
	return os.ReadFile(rel)
}
