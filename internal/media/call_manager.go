package media

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"sync"
)

// virtualSinkName is the PipeWire null-sink created for each call.
// OBS / Mixxx can pick up remote audio from its monitor source:
//
//	p2pchat_call.monitor
const virtualSinkName = "p2pchat_call"

type callSession struct {
	sender      *AudioPipeline
	receiver    *AudioPipeline
	pwModuleIdx string // pactl module index to unload on stop
}

var (
	callMu      sync.Mutex
	activeCall  *callSession
)

// StartAudioCall creates a virtual PipeWire sink, then starts the RTP sender
// (mic → peer) and receiver (peer → virtual sink) pipelines.
//
//   - peerIP:        remote peer's IP address
//   - localRTPPort:  UDP port we listen on for incoming audio
//   - remoteRTPPort: UDP port the peer listens on
//   - inputDevice:   PipeWire source node name for mic (empty = system default)
func StartAudioCall(peerIP string, localRTPPort, remoteRTPPort int, inputDevice string) error {
	callMu.Lock()
	defer callMu.Unlock()

	// Defensive: tear down any leftover session.
	stopLocked()

	moduleIdx, err := createVirtualSink(virtualSinkName)
	if err != nil {
		log.Printf("warning: could not create virtual PipeWire sink, using system default: %v", err)
		moduleIdx = ""
	}

	sinkTarget := ""
	if moduleIdx != "" {
		sinkTarget = virtualSinkName
	}

	recv, err := NewAudioReceiver(localRTPPort, sinkTarget)
	if err != nil {
		removeVirtualSink(moduleIdx)
		return fmt.Errorf("audio receiver: %w", err)
	}
	if err := recv.Start(); err != nil {
		removeVirtualSink(moduleIdx)
		return fmt.Errorf("start audio receiver: %w", err)
	}

	send, err := NewAudioSender(peerIP, remoteRTPPort, inputDevice)
	if err != nil {
		recv.Stop()
		removeVirtualSink(moduleIdx)
		return fmt.Errorf("audio sender: %w", err)
	}
	if err := send.Start(); err != nil {
		recv.Stop()
		removeVirtualSink(moduleIdx)
		return fmt.Errorf("start audio sender: %w", err)
	}

	activeCall = &callSession{
		sender:      send,
		receiver:    recv,
		pwModuleIdx: moduleIdx,
	}

	log.Printf("audio call started — listen :%d, send %s:%d, sink %q (module %s)",
		localRTPPort, peerIP, remoteRTPPort, sinkTarget, moduleIdx)
	return nil
}

// MuteMic pauses or resumes the audio sender pipeline.
func MuteMic(muted bool) {
	callMu.Lock()
	defer callMu.Unlock()
	if activeCall == nil {
		return
	}
	activeCall.sender.ToggleMuted(muted)
	log.Printf("mic muted: %v", muted)
}

// StopAudioCall tears down pipelines and removes the virtual PipeWire sink.
func StopAudioCall() {
	callMu.Lock()
	defer callMu.Unlock()
	stopLocked()
}

func stopLocked() {
	if activeCall == nil {
		return
	}
	s := activeCall
	activeCall = nil

	s.sender.Stop()
	s.receiver.Stop()
	removeVirtualSink(s.pwModuleIdx)
	log.Printf("audio call stopped")
}

// createVirtualSink loads module-null-sink via pactl and returns the module
// index string needed to unload it later.
// The resulting node exposes a monitor source at <name>.monitor that
// applications like OBS or Mixxx can use as an audio input.
func createVirtualSink(name string) (string, error) {
	out, err := exec.Command("pactl", "load-module", "module-null-sink",
		"sink_name="+name,
		`sink_properties=device.description="P2P Chat Call"`,
	).Output()
	if err != nil {
		return "", fmt.Errorf("pactl load-module: %w", err)
	}
	idx := strings.TrimSpace(string(out))
	if idx == "" {
		return "", fmt.Errorf("pactl returned empty module index")
	}
	log.Printf("virtual PipeWire sink %q created (module %s)", name, idx)
	return idx, nil
}

func removeVirtualSink(moduleIdx string) {
	if moduleIdx == "" {
		return
	}
	if err := exec.Command("pactl", "unload-module", moduleIdx).Run(); err != nil {
		log.Printf("warning: could not unload PipeWire module %s: %v", moduleIdx, err)
	} else {
		log.Printf("virtual PipeWire sink removed (module %s)", moduleIdx)
	}
}
