package shm

import (
	"encoding/binary"
	"fmt"
	"os"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Linux POSIX shared memory lives under /dev/shm/
const shmDir = "/dev/shm"

const (
	headerSize = 16 // 4×uint32: width, height, frame_index, format
	formatBGRA = 0
)

type SharedFrame struct {
	fd     int
	data   []byte
	size   int
	path   string
	key    string
	Width  uint32
	Height uint32
}

func shmPath(key string) string {
	// POSIX shm names start with '/' but /dev/shm omits the leading slash
	name := key
	if len(name) > 0 && name[0] == '/' {
		name = name[1:]
	}
	return shmDir + "/" + name
}

func Create(key string, width, height uint32) (*SharedFrame, error) {
	size := headerSize + int(width*height*4)
	path := shmPath(key)

	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return nil, fmt.Errorf("create shm %s: %w", path, err)
	}
	fd := int(f.Fd())

	if err := unix.Ftruncate(fd, int64(size)); err != nil {
		f.Close()
		os.Remove(path)
		return nil, fmt.Errorf("ftruncate: %w", err)
	}

	data, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		f.Close()
		os.Remove(path)
		return nil, fmt.Errorf("mmap: %w", err)
	}

	sf := &SharedFrame{
		fd:     fd,
		data:   data,
		size:   size,
		path:   path,
		key:    key,
		Width:  width,
		Height: height,
	}

	binary.LittleEndian.PutUint32(data[0:], width)
	binary.LittleEndian.PutUint32(data[4:], height)
	binary.LittleEndian.PutUint32(data[8:], 0)
	binary.LittleEndian.PutUint32(data[12:], formatBGRA)

	return sf, nil
}

func Open(key string) (*SharedFrame, error) {
	path := shmPath(key)

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open shm %s: %w", path, err)
	}
	fd := int(f.Fd())

	// Read header to get dimensions
	header := make([]byte, headerSize)
	if _, err := f.Read(header); err != nil {
		f.Close()
		return nil, fmt.Errorf("read shm header: %w", err)
	}
	width := binary.LittleEndian.Uint32(header[0:])
	height := binary.LittleEndian.Uint32(header[4:])

	size := headerSize + int(width*height*4)

	// Re-seek to start for mmap
	f.Seek(0, 0)

	data, err := unix.Mmap(fd, 0, size, unix.PROT_READ, unix.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("mmap: %w", err)
	}

	return &SharedFrame{
		fd:     fd,
		data:   data,
		size:   size,
		path:   path,
		key:    key,
		Width:  width,
		Height: height,
	}, nil
}

func (sf *SharedFrame) WriteFrame(pixels []byte) error {
	if len(pixels) != int(sf.Width*sf.Height*4) {
		return fmt.Errorf("pixel data size mismatch: got %d, want %d",
			len(pixels), sf.Width*sf.Height*4)
	}
	copy(sf.data[headerSize:], pixels)
	ptr := (*uint32)(unsafe.Pointer(&sf.data[8]))
	atomic.AddUint32(ptr, 1)
	return nil
}

func (sf *SharedFrame) ReadFrame() ([]byte, uint32) {
	ptr := (*uint32)(unsafe.Pointer(&sf.data[8]))
	idx := atomic.LoadUint32(ptr)
	pixels := make([]byte, sf.Width*sf.Height*4)
	copy(pixels, sf.data[headerSize:])
	return pixels, idx
}

func (sf *SharedFrame) FrameIndex() uint32 {
	ptr := (*uint32)(unsafe.Pointer(&sf.data[8]))
	return atomic.LoadUint32(ptr)
}

func (sf *SharedFrame) Close() error {
	if sf.data != nil {
		unix.Munmap(sf.data)
		sf.data = nil
	}
	if sf.fd >= 0 {
		unix.Close(sf.fd)
		sf.fd = -1
	}
	return nil
}

func (sf *SharedFrame) Unlink() error {
	return os.Remove(sf.path)
}
