package media

import (
	"context"
	"fmt"
	"log"

	"github.com/godbus/dbus/v5"
)

type ScreenCastSession struct {
	conn      *dbus.Conn
	sessionPath dbus.ObjectPath
	FD        int
	NodeID    uint32
}

// StartScreenCast opens the XDG ScreenCast portal and returns the PipeWire FD and node ID.
func StartScreenCast(ctx context.Context) (*ScreenCastSession, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, fmt.Errorf("dbus session: %w", err)
	}

	portal := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")

	// Create ScreenCast session
	options := map[string]dbus.Variant{
		"session_handle_token": dbus.MakeVariant("p2pchat_session"),
		"handle_token":         dbus.MakeVariant("p2pchat_request"),
	}

	var requestPath dbus.ObjectPath
	err = portal.Call("org.freedesktop.portal.ScreenCast.CreateSession", 0, options).Store(&requestPath)
	if err != nil {
		return nil, fmt.Errorf("create screenshare session: %w", err)
	}

	sessionHandle, err := waitForResponse(conn, requestPath, ctx)
	if err != nil {
		return nil, fmt.Errorf("create session response: %w", err)
	}

	// Select sources
	sourceOptions := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant("p2pchat_sources"),
		"types":        dbus.MakeVariant(uint32(3)), // MONITOR | WINDOW
		"multiple":     dbus.MakeVariant(false),
	}

	var sourcesRequestPath dbus.ObjectPath
	err = portal.Call("org.freedesktop.portal.ScreenCast.SelectSources", 0,
		sessionHandle, sourceOptions).Store(&sourcesRequestPath)
	if err != nil {
		return nil, fmt.Errorf("select sources: %w", err)
	}

	if _, err := waitForResponse(conn, sourcesRequestPath, ctx); err != nil {
		return nil, fmt.Errorf("select sources response: %w", err)
	}

	// Start session
	startOptions := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant("p2pchat_start"),
	}

	var startRequestPath dbus.ObjectPath
	err = portal.Call("org.freedesktop.portal.ScreenCast.Start", 0,
		sessionHandle, "", startOptions).Store(&startRequestPath)
	if err != nil {
		return nil, fmt.Errorf("start screenshare: %w", err)
	}

	startResult, err := waitForResponseWithBody(conn, startRequestPath, ctx)
	if err != nil {
		return nil, fmt.Errorf("start response: %w", err)
	}

	// Parse streams from result
	streamsVar, ok := startResult["streams"]
	if !ok {
		return nil, fmt.Errorf("no streams in response")
	}

	var streams [][]interface{}
	if err := streamsVar.Store(&streams); err != nil {
		return nil, fmt.Errorf("parse streams: %w", err)
	}
	if len(streams) == 0 {
		return nil, fmt.Errorf("no streams selected")
	}

	nodeID := uint32(streams[0][0].(uint32))

	// Get PipeWire FD via OpenPipeWireRemote — must be called on the portal's
	// main object path, with sessionHandle passed as the first argument.
	sessionObj := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	call := sessionObj.Call("org.freedesktop.portal.ScreenCast.OpenPipeWireRemote", 0,
		sessionHandle, map[string]dbus.Variant{})
	if call.Err != nil {
		return nil, fmt.Errorf("open pipewire remote: %w", call.Err)
	}

	// The FD is returned as a Unix FD in the reply body
	var fd int
	if len(call.Body) > 0 {
		if fdVal, ok := call.Body[0].(dbus.UnixFD); ok {
			fd = int(fdVal)
		}
	}
	log.Printf("ScreenCast session started: node=%d fd=%d", nodeID, fd)

	return &ScreenCastSession{
		conn:        conn,
		sessionPath: sessionHandle,
		FD:          fd,
		NodeID:      nodeID,
	}, nil
}

func (s *ScreenCastSession) Close() {
	if s.sessionPath != "" {
		obj := s.conn.Object("org.freedesktop.portal.Desktop", s.sessionPath)
		obj.Call("org.freedesktop.portal.Session.Close", 0)
	}
}

func waitForResponse(conn *dbus.Conn, requestPath dbus.ObjectPath, ctx context.Context) (dbus.ObjectPath, error) {
	ch := make(chan *dbus.Signal, 1)
	conn.Signal(ch)
	defer conn.RemoveSignal(ch)

	if err := conn.AddMatchSignal(
		dbus.WithMatchObjectPath(requestPath),
		dbus.WithMatchInterface("org.freedesktop.portal.Request"),
		dbus.WithMatchMember("Response"),
	); err != nil {
		return "", err
	}

	select {
	case sig := <-ch:
		if len(sig.Body) < 2 {
			return "", fmt.Errorf("invalid response")
		}
		code := sig.Body[0].(uint32)
		if code != 0 {
			return "", fmt.Errorf("portal response code: %d", code)
		}
		results := sig.Body[1].(map[string]dbus.Variant)
		if sh, ok := results["session_handle"]; ok {
			var path dbus.ObjectPath
			sh.Store(&path)
			return path, nil
		}
		return "", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func waitForResponseWithBody(conn *dbus.Conn, requestPath dbus.ObjectPath, ctx context.Context) (map[string]dbus.Variant, error) {
	ch := make(chan *dbus.Signal, 1)
	conn.Signal(ch)
	defer conn.RemoveSignal(ch)

	if err := conn.AddMatchSignal(
		dbus.WithMatchObjectPath(requestPath),
		dbus.WithMatchInterface("org.freedesktop.portal.Request"),
		dbus.WithMatchMember("Response"),
	); err != nil {
		return nil, err
	}

	select {
	case sig := <-ch:
		if len(sig.Body) < 2 {
			return nil, fmt.Errorf("invalid response")
		}
		code := sig.Body[0].(uint32)
		if code != 0 {
			return nil, fmt.Errorf("portal response code: %d", code)
		}
		return sig.Body[1].(map[string]dbus.Variant), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
