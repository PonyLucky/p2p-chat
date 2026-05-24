package discovery

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/grandcat/zeroconf"

	"p2p-chat/internal/config"
	"p2p-chat/internal/identity"
)

type PeerEntry struct {
	PublicKey   string
	DisplayName string
	Hostname    string
	Addr        string
}

type Handlers struct {
	OnDiscovered func(PeerEntry)
	OnLost       func(publicKey string)
}

var (
	mu       sync.Mutex
	server   *zeroconf.Server
	cancelFn context.CancelFunc
	active   bool
	hdlrs    Handlers

	lastSeenMu sync.Mutex
	lastSeen   = make(map[string]time.Time)
)

func SetHandlers(h Handlers) {
	hdlrs = h
}

func Start() error {
	mu.Lock()
	defer mu.Unlock()

	if active {
		return nil
	}

	cfg := config.Get()
	pk := identity.PublicKeyBase58()
	name := cfg.Identity.DisplayName

	txt := []string{
		"pk=" + pk,
		"name=" + name,
	}

	var err error
	server, err = zeroconf.Register(
		name,
		cfg.Network.MDNSService,
		"local.",
		cfg.Network.Port,
		txt,
		nil,
	)
	if err != nil {
		return fmt.Errorf("register mDNS: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancelFn = cancel
	active = true

	go browse(ctx, cfg.Network.MDNSService)
	go watchExpiry(ctx)
	go periodicAnnounce(ctx, server)
	log.Printf("mDNS discovery started (service: %s)", cfg.Network.MDNSService)
	return nil
}

func Stop() {
	mu.Lock()
	defer mu.Unlock()

	if !active {
		return
	}

	if cancelFn != nil {
		cancelFn()
		cancelFn = nil
	}
	if server != nil {
		server.Shutdown()
		server = nil
	}
	active = false

	lastSeenMu.Lock()
	lastSeen = make(map[string]time.Time)
	lastSeenMu.Unlock()

	log.Println("mDNS discovery stopped")
}

func IsActive() bool {
	mu.Lock()
	defer mu.Unlock()
	return active
}

// IsDiscovered reports whether a peer with the given public key is currently
// visible on mDNS (i.e. has been seen recently and not yet expired).
func IsDiscovered(publicKey string) bool {
	lastSeenMu.Lock()
	_, ok := lastSeen[publicKey]
	lastSeenMu.Unlock()
	return ok
}

func Announce() {
	mu.Lock()
	srv := server
	mu.Unlock()
	if srv != nil {
		go srv.Announce()
	}
}

// browse periodically restarts the mDNS resolver so fresh queries go out
// regularly. The zeroconf library stops probing after finding the first peer
// (disableProbing), so a single Browse call will miss peers that don't
// respond in the initial window.
func browse(ctx context.Context, service string) {
	for {
		if ctx.Err() != nil {
			return
		}
		runBrowseCycle(ctx, service)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(config.Get().Discovery.BrowsePause) * time.Second):
		}
	}
}

func runBrowseCycle(parentCtx context.Context, service string) {
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		log.Printf("mDNS resolver error: %v", err)
		return
	}

	cfg := config.Get()
	browseCtx, cancel := context.WithTimeout(parentCtx, time.Duration(cfg.Discovery.BrowseWindow)*time.Second)
	defer cancel()

	entries := make(chan *zeroconf.ServiceEntry)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for entry := range entries {
			handleEntry(entry)
		}
	}()

	if err := resolver.Browse(browseCtx, service, "local.", entries); err != nil {
		if parentCtx.Err() == nil {
			log.Printf("mDNS browse error: %v", err)
		}
	}

	<-done
}

// handleEntry is called for every discovered peer each browse cycle.
// OnDiscovered is always fired (upsert semantics) so display name and
// address changes propagate to the UI.
func handleEntry(entry *zeroconf.ServiceEntry) {
	var pk, name string
	for _, txt := range entry.Text {
		if len(txt) > 3 && txt[:3] == "pk=" {
			pk = txt[3:]
		}
		if len(txt) > 5 && txt[:5] == "name=" {
			name = txt[5:]
		}
	}

	if pk == "" || pk == identity.PublicKeyBase58() {
		return
	}

	var addr string
	if len(entry.AddrIPv4) > 0 {
		addr = fmt.Sprintf("%s:%d", entry.AddrIPv4[0].String(), entry.Port)
	} else if len(entry.AddrIPv6) > 0 {
		addr = fmt.Sprintf("[%s]:%d", entry.AddrIPv6[0].String(), entry.Port)
	}

	lastSeenMu.Lock()
	_, alreadySeen := lastSeen[pk]
	lastSeen[pk] = time.Now()
	lastSeenMu.Unlock()

	// New peer just appeared: announce ourselves immediately so they can
	// discover us without waiting for the next periodicAnnounce tick.
	if !alreadySeen {
		mu.Lock()
		srv := server
		mu.Unlock()
		if srv != nil {
			go srv.Announce()
		}
	}

	if hdlrs.OnDiscovered != nil {
		hdlrs.OnDiscovered(PeerEntry{
			PublicKey:   pk,
			DisplayName: name,
			Hostname:    entry.HostName,
			Addr:        addr,
		})
	}
}

// periodicAnnounce re-broadcasts our service record on the multicast group so
// peers that joined after our initial probe can discover us passively without
// relying on the active Browse query-response path.
func periodicAnnounce(ctx context.Context, srv *zeroconf.Server) {
	ticker := time.NewTicker(time.Duration(config.Get().Discovery.AnnounceInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			srv.Announce()
		}
	}
}

// watchExpiry calls OnLost for peers that haven't been seen within peerExpiry.
func watchExpiry(ctx context.Context) {
	cfg := config.Get()
	ticker := time.NewTicker(time.Duration(cfg.Discovery.ExpiryCheck) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			var expired []string
			now := time.Now()
			expiry := time.Duration(config.Get().Discovery.PeerExpiry) * time.Second
			lastSeenMu.Lock()
			for pk, t := range lastSeen {
				if now.Sub(t) > expiry {
					delete(lastSeen, pk)
					expired = append(expired, pk)
				}
			}
			lastSeenMu.Unlock()

			if hdlrs.OnLost != nil {
				for _, pk := range expired {
					hdlrs.OnLost(pk)
				}
			}
		}
	}
}
