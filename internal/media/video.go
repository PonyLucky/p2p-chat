package media

import (
	"fmt"
	"log"

	"github.com/go-gst/go-gst/gst"
	"github.com/go-gst/go-gst/gst/app"

	"p2p-chat/internal/config"
	"p2p-chat/internal/shm"
)

type VideoPipeline struct {
	pipeline *gst.Pipeline
	mode     string
	codec    string
}

func DetectCodec() string {
	if gst.Find("vaav1enc") != nil {
		log.Println("AV1 encoder (vaav1enc) detected")
		return "av1"
	}
	switch {
	case gst.Find("vaapih264enc") != nil:
		log.Println("H.264 encoder: vaapih264enc (VA-API hardware)")
	case gst.Find("x264enc") != nil:
		log.Println("H.264 encoder: x264enc (software)")
	case gst.Find("avenc_libx264") != nil:
		log.Println("H.264 encoder: avenc_libx264 (software via libav)")
	default:
		log.Println("H.264 encoder: openh264enc (software fallback)")
	}
	return "h264"
}

func detectH264Encoder(bitrateKbps int) string {
	switch {
	case gst.Find("vaapih264enc") != nil:
		return fmt.Sprintf("vaapih264enc rate-control=cbr bitrate=%d keyframe-period=60", bitrateKbps)
	case gst.Find("x264enc") != nil:
		return fmt.Sprintf("x264enc tune=zerolatency speed-preset=ultrafast bitrate=%d key-int-max=60", bitrateKbps)
	case gst.Find("avenc_libx264") != nil:
		return fmt.Sprintf("avenc_libx264 bitrate=%d", bitrateKbps*1000)
	default:
		return fmt.Sprintf("openh264enc bitrate=%d", bitrateKbps*1000)
	}
}

func detectH264Decoder() string {
	if gst.Find("vaapih264dec") != nil {
		return "vaapih264dec"
	}
	return "avdec_h264"
}

func NewVideoReceiver(rtpPort int, codec string, shmFrame *shm.SharedFrame, onFrame func()) (*VideoPipeline, error) {
	var depay, dec, caps string
	switch codec {
	case "av1":
		depay = "rtpav1depay"
		dec = "vaav1dec"
		caps = "application/x-rtp,media=video,clock-rate=90000,encoding-name=AV1,payload=96"
	default:
		depay = "rtph264depay"
		dec = detectH264Decoder()
		caps = "application/x-rtp,media=video,clock-rate=90000,encoding-name=H264,payload=96"
	}

	pipelineStr := fmt.Sprintf(
		`udpsrc port=%d caps="%s" ! %s ! %s ! `+
			"videoconvert ! video/x-raw,format=BGRA ! "+
			"appsink name=videosink emit-signals=true max-buffers=2 drop=true",
		rtpPort, caps, depay, dec,
	)

	pipeline, err := gst.NewPipelineFromString(pipelineStr)
	if err != nil {
		return nil, fmt.Errorf("create video receiver pipeline: %w", err)
	}

	elem, err := pipeline.GetElementByName("videosink")
	if err != nil {
		return nil, fmt.Errorf("get appsink: %w", err)
	}

	sink := app.SinkFromElement(elem)
	sink.SetCallbacks(&app.SinkCallbacks{
		NewSampleFunc: func(sink *app.Sink) gst.FlowReturn {
			sample := sink.PullSample()
			if sample == nil {
				return gst.FlowEOS
			}

			buf := sample.GetBuffer()
			if buf == nil {
				return gst.FlowOK
			}
			pixels := buf.Bytes()
			if shmFrame != nil {
				shmFrame.WriteFrame(pixels)
			}
			if onFrame != nil {
				onFrame()
			}
			return gst.FlowOK
		},
	})

	return &VideoPipeline{pipeline: pipeline, mode: "recv", codec: codec}, nil
}

func NewVideoSender(portalFD int, nodeID uint32, peerAddr string, rtpPort int) (*VideoPipeline, error) {
	cfg := config.Get()
	codec := cfg.Media.VideoCodec

	width, height, fps := resolutionParams(cfg.Media.VideoMaxRes, cfg.Media.VideoMaxFPS)

	bitrate := cfg.Media.VideoBitrate
	if bitrate == 0 {
		bitrate = 5000
	}

	var enc, pay string
	switch codec {
	case "av1":
		enc = fmt.Sprintf("vaav1enc target-usage=4 keyframe-period=60 bitrate=%d", bitrate)
		pay = "rtpav1pay"
	default:
		enc = detectH264Encoder(bitrate)
		pay = "rtph264pay"
	}

	pipelineStr := fmt.Sprintf(
		"pipewiresrc fd=%d path=%d do-timestamp=true ! "+
			"videoconvert ! videoscale ! videorate ! "+
			"video/x-raw,width=%d,height=%d,framerate=%d/1 ! "+
			"queue max-size-buffers=2 leaky=downstream ! "+
			"videoconvert ! "+
			"%s ! %s ! udpsink host=%s port=%d",
		portalFD, nodeID, width, height, fps, enc, pay, peerAddr, rtpPort,
	)

	pipeline, err := gst.NewPipelineFromString(pipelineStr)
	if err != nil {
		return nil, fmt.Errorf("create video sender pipeline: %w", err)
	}

	return &VideoPipeline{pipeline: pipeline, mode: "send", codec: codec}, nil
}

func (vp *VideoPipeline) Start() error {
	if err := vp.pipeline.SetState(gst.StatePlaying); err != nil {
		return fmt.Errorf("start video pipeline (%s/%s): %w", vp.mode, vp.codec, err)
	}
	log.Printf("Video pipeline (%s/%s) started", vp.mode, vp.codec)
	return nil
}

func (vp *VideoPipeline) Stop() {
	if vp.pipeline == nil {
		return
	}
	vp.pipeline.SetState(gst.StateNull)
	vp.pipeline = nil
	log.Printf("Video pipeline (%s/%s) stopped", vp.mode, vp.codec)
}

func resolutionParams(maxRes string, maxFPS int) (int, int, int) {
	var w, h int
	switch maxRes {
	case "720p":
		w, h = 1280, 720
	case "1080p":
		w, h = 1920, 1080
	default:
		w, h = 3840, 2160
	}
	return w, h, maxFPS
}
