# p2p-chat

Peer-to-peer LAN chat application with audio calls and screen sharing. No server required — peers discover each other via mDNS and communicate directly over TCP/UDP.

## Features

- **1:1 sessions** over local network (intranet only)
- **Text chat** with message history (SQLite)
- **Audio calls** — Opus 48 kHz via GStreamer + PipeWire
- **Screen sharing** — AV1 (VA-API) or H.264 fallback, via XDG ScreenCast portal
- **mDNS discovery** — automatic peer detection on the LAN
- **Ed25519 identity** — mutual authentication on first contact
- **Desktop integration** — system tray, D-Bus notifications, `.desktop` file
- **Qt6/QML UI** — dark theme, responsive layout

## Requirements

| Dependency | Version |
|---|---|
| Go | ≥ 1.22 |
| Qt6 | ≥ 6.4 |
| GStreamer | 1.x (with `gst-plugins-good`, `gst-plugins-bad`, `gst-libav`) |
| PipeWire | for audio source/sink and screen capture |
| VA-API drivers + `gstreamer-vaapi` | hardware AV1/H.264 encode/decode (optional — software fallback is automatic) |
| ccache | recommended — caches Qt6 binding compilation, faster incremental builds |

### Arch Linux / CachyOS

```bash
sudo pacman -S go qt6-base qt6-declarative qt6-multimedia \
               gstreamer gst-plugins-good gst-plugins-bad gst-libav \
               pipewire pipewire-pulse xdg-desktop-portal \
               libayatana-appindicator libdbus ccache
# Optional: hardware-accelerated video (VA-API)
sudo pacman -S gstreamer-vaapi
```

### Fedora / RHEL / CentOS Stream

```bash
sudo dnf install golang qt6-qtbase-devel qt6-qtdeclarative-devel qt6-qtmultimedia-devel \
                 gstreamer1-devel gstreamer1-plugins-base-devel \
                 gstreamer1-plugins-good gstreamer1-plugins-bad-free gstreamer1-libav \
                 pipewire-devel xdg-desktop-portal \
                 libayatana-appindicator-gtk3-devel dbus-devel gcc-c++ ccache
```

> **Note:** Fedora ships GStreamer VA-API support in `gstreamer1-plugins-bad-free`. For full AV1 hardware encoding you may also need the RPM Fusion `gstreamer1-vaapi` package:
> ```bash
> sudo dnf install https://download1.rpmfusion.org/free/fedora/rpmfusion-free-release-$(rpm -E %fedora).noarch.rpm
> sudo dnf install gstreamer1-vaapi
> ```

### Ubuntu / Debian

```bash
sudo apt install golang qt6-base-dev qt6-declarative-dev qt6-multimedia-dev \
                 libgstreamer1.0-dev libgstreamer-plugins-base1.0-dev \
                 gstreamer1.0-plugins-good gstreamer1.0-plugins-bad \
                 libpipewire-0.3-dev xdg-desktop-portal \
                 libayatana-appindicator3-dev libdbus-1-dev ccache
```

## Build

```bash
make vendor   # first time only: vendors dependencies and patches a miqt header
make build
```

The binary is produced at `bin/p2p-chat`.

## Install

```bash
make install
```

Installs to `~/.local/bin/p2p-chat` and registers the `.desktop` entry.

## Run

```bash
p2p-chat
```

On first launch the app:
1. Generates an Ed25519 identity key at `~/.config/p2p-chat/identity.key`
2. Creates `~/.config/p2p-chat/config.toml` with default settings
3. Opens the SQLite database at `~/.config/p2p-chat/db.sqlite`
4. Starts mDNS discovery, TCP listener, and the JSON-RPC daemon
5. Shows the Qt6 UI window and a system tray icon

## Project structure

```
cmd/p2p-chat/       Entry point — starts daemon + UI
internal/
  config/           TOML config (read/write, defaults)
  identity/         Ed25519 key generation, base58 encoding, nonce signing
  discovery/        mDNS via zeroconf (_p2pchat._tcp)
  network/          TCP server, session manager, length-prefixed JSON framing
  media/            GStreamer audio/video pipelines, XDG ScreenCast portal
  shm/              POSIX shared memory (/dev/shm) for video frame transfer
  rpc/              JSON-RPC 2.0 server (Unix socket) + all method handlers
  storage/          GORM + SQLite (Peer, Message, CallSession models)
  tray/             System tray icon via libayatana-appindicator
  notify/           D-Bus desktop notifications (org.freedesktop.Notifications)
ui/
  rpc/              JSON-RPC client (reads notifications in background goroutine)
  models/           QStandardItemModel wrappers for peers and messages
  video/            SHM frame reader → QVideoSink (polling at ~60 fps)
  qml/              All QML screens and components
```

## Configuration

`~/.config/p2p-chat/config.toml`:

```toml
[identity]
display_name = "hostname"   # shown to other peers
public_key   = "..."        # Ed25519 pubkey (base58), auto-generated

[network]
port          = 7777        # TCP port for handshake and messaging
rtp_port_base = 7778        # UDP base port for RTP (audio=base, video=base+2)
mdns_service  = "_p2pchat._tcp"

[media]
video_codec      = "av1"    # "av1" | "h264"
video_max_res    = "2160p"  # "720p" | "1080p" | "2160p"
video_max_fps    = 60
audio_bitrate    = 1440     # kbit/s
audio_samplerate = 48000

[ui]
autostart_ui = true
```

## Security model (v1)

- Mutual Ed25519 authentication on every connection
- First contact requires explicit user approval (dialog + public key display)
- Known peers are stored with `approved_at` timestamp; reconnection is silent
- **No transport encryption** in v1 — suitable for trusted LAN only
- Blocked peers are persisted and refused immediately

## Ports used

| Port | Protocol | Purpose |
|---|---|---|
| 7777 | TCP | Handshake, signaling, chat |
| 7778 | UDP | Audio RTP |
| 7779 | UDP | Audio RTCP |
| 7780 | UDP | Video/screen RTP |
| 7781 | UDP | Video/screen RTCP |

All ports are configurable in `config.toml`.

## Firewall

If peers can't reach each other (connection timeout), open the ports on each machine.
The script below detects which firewall tool is present and opens the defaults:

```bash
# Adjust if you changed the ports in config.toml
TCP_PORT=7777
UDP_FROM=7778
UDP_TO=7781

if command -v ufw >/dev/null 2>&1; then
    sudo ufw allow ${TCP_PORT}/tcp
    sudo ufw allow ${UDP_FROM}:${UDP_TO}/udp
elif command -v firewall-cmd >/dev/null 2>&1; then
    sudo firewall-cmd --permanent --add-port=${TCP_PORT}/tcp
    sudo firewall-cmd --permanent --add-port=${UDP_FROM}-${UDP_TO}/udp
    sudo firewall-cmd --reload
else
    echo "No known firewall tool found (ufw / firewalld)"
fi
```

`make install` will also detect an active firewall and offer to open the ports automatically.

## Uninstall

```bash
make uninstall
rm -rf ~/.config/p2p-chat
```
