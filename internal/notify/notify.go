package notify

import (
	"fmt"
	"log"

	"github.com/godbus/dbus/v5"
)

const (
	notifService = "org.freedesktop.Notifications"
	notifPath    = "/org/freedesktop/Notifications"
	notifIface   = "org.freedesktop.Notifications"
)

var conn *dbus.Conn

func Init() error {
	var err error
	conn, err = dbus.SessionBus()
	if err != nil {
		return fmt.Errorf("dbus session bus: %w", err)
	}
	return nil
}

func SendIncomingCall(displayName string, callID string, onAccept, onReject func()) {
	if conn == nil {
		return
	}

	obj := conn.Object(notifService, notifPath)

	actions := []string{
		"accept", "Accepter",
		"reject", "Refuser",
	}

	hints := map[string]dbus.Variant{
		"urgency": dbus.MakeVariant(byte(2)),
	}

	var id uint32
	err := obj.Call(notifIface+".Notify", 0,
		"p2p-chat",
		uint32(0),
		"p2p-chat",
		"p2p-chat — Appel entrant",
		fmt.Sprintf("%s vous appelle", displayName),
		actions,
		hints,
		int32(-1),
	).Store(&id)

	if err != nil {
		log.Printf("notification error: %v", err)
		return
	}

	go listenAction(id, onAccept, onReject)
}

func SendMessage(displayName, content string) {
	if conn == nil {
		return
	}

	obj := conn.Object(notifService, notifPath)

	preview := content
	if len(preview) > 50 {
		preview = preview[:50]
	}

	hints := map[string]dbus.Variant{}

	var id uint32
	err := obj.Call(notifIface+".Notify", 0,
		"p2p-chat",
		uint32(0),
		"p2p-chat",
		fmt.Sprintf("p2p-chat — %s", displayName),
		preview,
		[]string{},
		hints,
		int32(5000),
	).Store(&id)

	if err != nil {
		log.Printf("notification error: %v", err)
	}
}

func listenAction(notifID uint32, onAccept, onReject func()) {
	ch := make(chan *dbus.Signal, 4)
	conn.Signal(ch)
	defer conn.RemoveSignal(ch)

	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface(notifIface),
		dbus.WithMatchMember("ActionInvoked"),
	); err != nil {
		return
	}

	for sig := range ch {
		if sig.Name != notifIface+".ActionInvoked" {
			continue
		}
		if len(sig.Body) < 2 {
			continue
		}
		id := sig.Body[0].(uint32)
		action := sig.Body[1].(string)
		if id != notifID {
			continue
		}
		switch action {
		case "accept":
			if onAccept != nil {
				onAccept()
			}
		case "reject":
			if onReject != nil {
				onReject()
			}
		}
		return
	}
}
