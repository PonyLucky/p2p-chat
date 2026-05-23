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
	log.Println("mDNS discovery stopped")
}

func IsActive() bool {
	mu.Lock()
	defer mu.Unlock()
	return active
}

// browse periodically restarts the mDNS resolver so fresh queries go out
// regularly. The zeroconf library stops probing after finding the first peer
// (disableProbing), so a single Browse call will miss peers that don't
// respond in the initial window.
func browse(ctx context.Context, service string) {
	seen := make(map[string]bool)
	var seenMu sync.Mutex

	for {
		if ctx.Err() != nil {
			return
		}
		runBrowseCycle(ctx, service, seen, &seenMu)
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func runBrowseCycle(parentCtx context.Context, service string, seen map[string]bool, seenMu *sync.Mutex) {
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		log.Printf("mDNS resolver error: %v", err)
		return
	}

	// Each cycle lasts 45s, then we restart to send a fresh query.
	browseCtx, cancel := context.WithTimeout(parentCtx, 45*time.Second)
	defer cancel()

	entries := make(chan *zeroconf.ServiceEntry)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for entry := range entries {
			handleEntry(entry, seen, seenMu)
		}
	}()

	if err := resolver.Browse(browseCtx, service, "local.", entries); err != nil {
		if parentCtx.Err() == nil {
			log.Printf("mDNS browse error: %v", err)
		}
	}

	<-done
}

func handleEntry(entry *zeroconf.ServiceEntry, seen map[string]bool, seenMu *sync.Mutex) {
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

	seenMu.Lock()
	alreadySeen := seen[pk]
	seen[pk] = true
	seenMu.Unlock()

	if !alreadySeen && hdlrs.OnDiscovered != nil {
		hdlrs.OnDiscovered(PeerEntry{
			PublicKey:   pk,
			DisplayName: name,
			Hostname:    entry.HostName,
			Addr:        addr,
		})
	}
}

