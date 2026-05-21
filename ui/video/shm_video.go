package video

import (
	"log"
	"time"
	"unsafe"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/multimedia"

	"p2p-chat/internal/shm"
)

// SHMVideoSink reads video frames from POSIX shared memory and feeds them to a QVideoSink.
type SHMVideoSink struct {
	frame     *shm.SharedFrame
	lastIndex uint32
	ticker    *time.Ticker
	stopCh    chan struct{}
}

func NewSHMVideoSink() *SHMVideoSink {
	return &SHMVideoSink{
		stopCh: make(chan struct{}, 1),
	}
}

func (s *SHMVideoSink) StartStreaming(shmKey string, width, height uint32, sink *multimedia.QVideoSink) {
	s.StopStreaming()

	frame, err := shm.Open(shmKey)
	if err != nil {
		log.Printf("shm open %s: %v", shmKey, err)
		return
	}
	s.frame = frame
	s.lastIndex = 0
	s.stopCh = make(chan struct{})
	s.ticker = time.NewTicker(16 * time.Millisecond) // ~60 fps

	go s.loop(width, height, sink)
}

func (s *SHMVideoSink) StopStreaming() {
	if s.ticker != nil {
		s.ticker.Stop()
		s.ticker = nil
	}
	select {
	case <-s.stopCh:
	default:
		close(s.stopCh)
	}
	if s.frame != nil {
		s.frame.Close()
		s.frame = nil
	}
}

func (s *SHMVideoSink) loop(width, height uint32, sink *multimedia.QVideoSink) {
	for {
		select {
		case <-s.stopCh:
			return
		case <-s.ticker.C:
			if s.frame == nil || sink == nil {
				continue
			}
			idx := s.frame.FrameIndex()
			if idx == s.lastIndex {
				continue
			}
			s.lastIndex = idx
			pixels, _ := s.frame.ReadFrame()
			pushFrame(sink, pixels, int(width), int(height))
		}
	}
}

func pushFrame(sink *multimedia.QVideoSink, pixels []byte, width, height int) {
	format := multimedia.NewQVideoFrameFormat2(
		qt6.NewQSize2(width, height),
		multimedia.QVideoFrameFormat__Format_BGRA8888,
	)
	frame := multimedia.NewQVideoFrame2(format)
	if !frame.Map(multimedia.QVideoFrame__WriteOnly) {
		return
	}

	bitsPtr := frame.Bits(0)
	if bitsPtr != nil {
		dst := unsafe.Slice(bitsPtr, len(pixels))
		copy(dst, pixels)
	}
	frame.Unmap()
	sink.SetVideoFrame(frame)
}
