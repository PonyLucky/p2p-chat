package config

import (
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/BurntSushi/toml"
)

type IdentityConfig struct {
	DisplayName string `toml:"display_name" json:"display_name"`
	PublicKey   string `toml:"public_key"   json:"public_key"`
}

type NetworkConfig struct {
	Port        int    `toml:"port"         json:"port"`
	RTPPortBase int    `toml:"rtp_port_base" json:"rtp_port_base"`
	MDNSService string `toml:"mdns_service" json:"mdns_service"`
}

type MediaConfig struct {
	VideoCodec      string `toml:"video_codec"     json:"video_codec"`
	VideoMaxRes     string `toml:"video_max_res"   json:"video_max_res"`
	VideoMaxFPS     int    `toml:"video_max_fps"   json:"video_max_fps"`
	VideoBitrate    int    `toml:"video_bitrate"   json:"video_bitrate"`    // kbps
	AudioBitrate    int    `toml:"audio_bitrate"   json:"audio_bitrate"`    // kbps; max 512 (GStreamer opusenc limit)
	AudioSampleRate int    `toml:"audio_samplerate" json:"audio_samplerate"`
}

type UIConfig struct {
	AutostartUI bool `toml:"autostart_ui" json:"autostart_ui"`
}

type DiscoveryConfig struct {
	BrowseWindow      int `toml:"browse_window"      json:"browse_window"`       // seconds per browse cycle
	BrowsePause       int `toml:"browse_pause"       json:"browse_pause"`        // seconds between browse cycles
	AnnounceInterval  int `toml:"announce_interval"  json:"announce_interval"`   // seconds between re-announcements
	ExpiryCheck       int `toml:"expiry_check"       json:"expiry_check"`        // seconds between expiry checks
	PeerExpiry        int `toml:"peer_expiry"        json:"peer_expiry"`         // seconds before a peer is considered lost
}

type Config struct {
	Identity  IdentityConfig  `toml:"identity"  json:"identity"`
	Network   NetworkConfig   `toml:"network"   json:"network"`
	Media     MediaConfig     `toml:"media"     json:"media"`
	UI        UIConfig        `toml:"ui"        json:"ui"`
	Discovery DiscoveryConfig `toml:"discovery" json:"discovery"`
}

var (
	mu   sync.RWMutex
	cfg  *Config
	path string
)

func Dir() string {
	if d := os.Getenv("P2P_CHAT_CONFIG_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "p2p-chat")
}

func Path() string {
	return filepath.Join(Dir(), "config.toml")
}

func Load() (*Config, error) {
	mu.Lock()
	defer mu.Unlock()

	path = Path()
	if err := os.MkdirAll(Dir(), 0700); err != nil {
		return nil, err
	}

	cfg = &Config{
		Identity: IdentityConfig{
			DisplayName: hostname(),
		},
		Network: NetworkConfig{
			Port:        7777,
			RTPPortBase: 7778,
			MDNSService: "_p2pchat._tcp",
		},
		Media: MediaConfig{
			VideoCodec:      "h264",
			VideoMaxRes:     "1080p",
			VideoMaxFPS:     60,
			VideoBitrate:    5000,
			AudioBitrate:    320, // kbps (max 512 — GStreamer opusenc limit)
			AudioSampleRate: 48000,
		},
		UI: UIConfig{
			AutostartUI: true,
		},
		Discovery: DiscoveryConfig{
			BrowseWindow:     10,
			BrowsePause:      5,
			AnnounceInterval: 10,
			ExpiryCheck:      20,
			PeerExpiry:       120,
		},
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return cfg, save(cfg)
	}

	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, err
	}
	// Re-save to persist any newly added config fields into an existing file.
	return cfg, save(cfg)
}

func Get() *Config {
	mu.RLock()
	defer mu.RUnlock()
	return cfg
}

func Set(key, value string) error {
	mu.Lock()
	defer mu.Unlock()

	switch key {
	case "identity.display_name":
		cfg.Identity.DisplayName = value
	case "media.video_codec":
		cfg.Media.VideoCodec = value
	case "media.video_max_res":
		cfg.Media.VideoMaxRes = value
	case "media.video_max_fps":
		if n, err := strconv.Atoi(value); err == nil {
			cfg.Media.VideoMaxFPS = n
		}
	case "media.video_bitrate":
		if n, err := strconv.Atoi(value); err == nil {
			cfg.Media.VideoBitrate = n
		}
	case "media.audio_bitrate":
		if n, err := strconv.Atoi(value); err == nil {
			cfg.Media.AudioBitrate = n
		}
	case "network.port":
		if n, err := strconv.Atoi(value); err == nil {
			cfg.Network.Port = n
		}
	case "network.rtp_port_base":
		if n, err := strconv.Atoi(value); err == nil {
			cfg.Network.RTPPortBase = n
		}
	}
	return save(cfg)
}

func SetVideoCodec(codec string) error {
	mu.Lock()
	defer mu.Unlock()
	cfg.Media.VideoCodec = codec
	return save(cfg)
}

func SetPublicKey(pk string) error {
	mu.Lock()
	defer mu.Unlock()
	cfg.Identity.PublicKey = pk
	return save(cfg)
}

func save(c *Config) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	return toml.NewEncoder(f).Encode(c)
}

func hostname() string {
	h, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return h
}
