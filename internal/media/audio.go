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

// NewAudioSender captures from inputDevice (empty = PipeWire default) and sends
// Opus/RTP to peerAddr:rtpPort.
func NewAudioSender(peerAddr string, rtpPort int, inputDevice string) (*AudioPipeline, error) {
	cfg := config.Get()
	bitrate := cfg.Media.AudioBitrate * 1000
	if bitrate > 510000 {
		bitrate = 510000 // GStreamer opusenc bitrate property cap
	}

	src := "pipewiresrc"
	if inputDevice != "" {
		src = fmt.Sprintf(`pipewiresrc target-object="%s"`, inputDevice)
	}

	pipelineStr := fmt.Sprintf(
		"%s ! audioconvert ! audioresample ! "+
			"opusenc bitrate=%d bandwidth=fullband frame-size=2 ! "+
			"rtpopuspay ! udpsink host=%s port=%d",
		src, bitrate, peerAddr, rtpPort,
	)

	return buildAudioPipeline(pipelineStr, "send")
}

// NewAudioReceiver decodes incoming Opus/RTP on rtpPort and plays to sinkName
// (empty = PipeWire default). Pass the virtual sink name so OBS/Mixxx can read
// the call audio from its monitor source.
func NewAudioReceiver(rtpPort int, sinkName string) (*AudioPipeline, error) {
	sink := "pipewiresink"
	if sinkName != "" {
		sink = fmt.Sprintf(`pipewiresink target-object="%s"`, sinkName)
	}

	pipelineStr := fmt.Sprintf(
		`udpsrc port=%d caps="application/x-rtp,media=audio,clock-rate=48000,encoding-name=OPUS,payload=96" ! `+
			"rtpopusdepay ! opusdec ! audioconvert ! audioresample ! %s",
		rtpPort, sink,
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

func (ap *AudioPipeline) ToggleMuted(muted bool) {
	if ap.pipeline == nil {
		return
	}
	if muted {
		ap.pipeline.SetState(gst.StatePaused)
	} else {
		ap.pipeline.SetState(gst.StatePlaying)
	}
}
