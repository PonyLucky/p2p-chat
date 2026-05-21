package media

import (
	"fmt"
	"log"

	"github.com/go-gst/go-gst/gst"

	"p2p-chat/internal/config"
)

type AudioPipeline struct {
	pipeline *gst.Pipeline
	mode     string // "send" | "recv"
}

func NewAudioSender(peerAddr string, rtpPort int) (*AudioPipeline, error) {
	cfg := config.Get()
	bitrate := cfg.Media.AudioBitrate * 1000

	pipelineStr := fmt.Sprintf(
		"pipewiresrc ! audioconvert ! audioresample ! "+
			"opusenc bitrate=%d bandwidth=fullband frame-size=2 ! "+
			"rtpopuspay ! udpsink host=%s port=%d",
		bitrate, peerAddr, rtpPort,
	)

	return buildAudioPipeline(pipelineStr, "send")
}

func NewAudioReceiver(rtpPort int) (*AudioPipeline, error) {
	pipelineStr := fmt.Sprintf(
		"udpsrc port=%d ! rtpopusdepay ! opusdec ! "+
			"audioconvert ! audioresample ! pipewiresink",
		rtpPort,
	)

	return buildAudioPipeline(pipelineStr, "recv")
}

func buildAudioPipeline(pipelineStr, mode string) (*AudioPipeline, error) {
	pipeline, err := gst.NewPipelineFromString(pipelineStr)
	if err != nil {
		return nil, fmt.Errorf("create audio pipeline (%s): %w", mode, err)
	}
	return &AudioPipeline{pipeline: pipeline, mode: mode}, nil
}

func (ap *AudioPipeline) Start() error {
	if err := ap.pipeline.SetState(gst.StatePlaying); err != nil {
		return fmt.Errorf("start audio pipeline (%s): %w", ap.mode, err)
	}
	log.Printf("Audio pipeline (%s) started", ap.mode)
	return nil
}

func (ap *AudioPipeline) Stop() {
	if ap.pipeline == nil {
		return
	}
	ap.pipeline.SetState(gst.StateNull)
	ap.pipeline = nil
	log.Printf("Audio pipeline (%s) stopped", ap.mode)
}
