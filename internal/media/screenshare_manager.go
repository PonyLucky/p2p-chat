package media

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"p2p-chat/internal/config"
	"p2p-chat/internal/shm"
)

const shmVideoKey = "/p2pchat_video"

type sendSession struct {
	castSess *ScreenCastSession
	pipeline *VideoPipeline
}

type recvSession struct {
	pipeline *VideoPipeline
	frame    *shm.SharedFrame
}

var (
	ssMu   sync.Mutex
	ssSend *sendSession
	ssRecv *recvSession
)

// StartScreenshareSend opens the XDG ScreenCast portal (shows the OS picker
// dialog), then starts a GStreamer video sender pipeline that encodes and sends
// the captured screen to peerIP:rtpPort.
//
// This call blocks until the portal interaction completes (user picks a window
// or monitor). Call it in a goroutine.
func StartScreenshareSend(peerIP string, rtpPort int) error {
	ssMu.Lock()
	defer ssMu.Unlock()

	stopSendLocked()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	castSess, err := StartScreenCast(ctx)
	if err != nil {
		return fmt.Errorf("screen cast portal: %w", err)
	}

	pipeline, err := NewVideoSender(castSess.FD, castSess.NodeID, peerIP, rtpPort)
	if err != nil {
		castSess.Close()
		return fmt.Errorf("video sender pipeline: %w", err)
	}
	if err := pipeline.Start(); err != nil {
		castSess.Close()
		return fmt.Errorf("start video sender: %w", err)
	}

	ssSend = &sendSession{castSess: castSess, pipeline: pipeline}
	log.Printf("screenshare sending started → %s:%d", peerIP, rtpPort)
	return nil
}

// StopScreenshareSend stops the sender pipeline and closes the portal session.
func StopScreenshareSend() {
	ssMu.Lock()
	defer ssMu.Unlock()
	stopSendLocked()
}

func stopSendLocked() {
	if ssSend == nil {
		return
	}
	ssSend.pipeline.Stop()
	ssSend.castSess.Close()
	ssSend = nil
	log.Printf("screenshare sending stopped")
}

// StartScreenshareRecv allocates a POSIX shared memory region and starts a
// GStreamer receiver pipeline that decodes incoming video into it.
// Returns the SHM key that the UI reads from.
func StartScreenshareRecv(rtpPort int, codec string, width, height uint32) (string, error) {
	ssMu.Lock()
	defer ssMu.Unlock()

	stopRecvLocked()

	frame, err := shm.Create(shmVideoKey, width, height)
	if err != nil {
		return "", fmt.Errorf("shm create: %w", err)
	}

	pipeline, err := NewVideoReceiver(rtpPort, codec, frame, nil)
	if err != nil {
		frame.Close()
		frame.Unlink()
		return "", fmt.Errorf("video receiver pipeline: %w", err)
	}
	if err := pipeline.Start(); err != nil {
		frame.Close()
		frame.Unlink()
		return "", fmt.Errorf("start video receiver: %w", err)
	}

	ssRecv = &recvSession{pipeline: pipeline, frame: frame}
	log.Printf("screenshare receiving started on :%d (shm %s %dx%d codec=%s)", rtpPort, shmVideoKey, width, height, codec)
	return shmVideoKey, nil
}

// StopScreenshareRecv stops the receiver pipeline and removes the SHM region.
func StopScreenshareRecv() {
	ssMu.Lock()
	defer ssMu.Unlock()
	stopRecvLocked()
}

func stopRecvLocked() {
	if ssRecv == nil {
		return
	}
	ssRecv.pipeline.Stop()
	ssRecv.frame.Close()
	ssRecv.frame.Unlink()
	ssRecv = nil
	log.Printf("screenshare receiving stopped")
}

// VideoSendParams returns the codec and frame dimensions used by the sender,
// so they can be included in the screenshare.start network payload.
func VideoSendParams() (codec string, width, height uint32) {
	cfg := config.Get()
	w, h, _ := resolutionParams(cfg.Media.VideoMaxRes, cfg.Media.VideoMaxFPS)
	return cfg.Media.VideoCodec, uint32(w), uint32(h)
}
