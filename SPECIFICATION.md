# `p2p-chat` — Spécification technique v1

## 1. Vue d'ensemble

`p2p-chat` est une application de communication pair-à-pair sur intranet local, limitée à des sessions **1:1 exclusives**. Elle se compose d'un daemon Go (logique métier, réseau, média) et d'une interface Qt6/QML écrite en Go via `miqt`, communiquant via **JSON-RPC 2.0 sur Unix socket**. Les deux composants sont compilés en un seul `go build` et partagent un unique `go.mod`.

## 2. Environnement cible

| Paramètre | Valeur |
|---|---|
| OS | Linux uniquement |
| Display server | Wayland |
| Architecture | x86_64 |
| Réseau | Intranet LAN uniquement |
| Go | ≥ 1.22 |
| Qt | ≥ 6.4 |

## 3. Structure du projet

```
p2p-chat/
│
├── cmd/
│   └── p2p-chat/
│       └── main.go                  # Point d'entrée unique : init daemon + spawn UI
│
├── internal/
│   ├── config/
│   │   └── config.go                # Lecture/écriture TOML, init au 1er lancement
│   ├── identity/
│   │   └── identity.go              # Génération Ed25519, signature/vérification nonce
│   ├── discovery/
│   │   └── discovery.go             # mDNS via zeroconf (_p2pchat._tcp)
│   ├── network/
│   │   ├── server.go                # Écoute TCP, accept/reject connexions entrantes
│   │   ├── session.go               # Gestion session 1:1 active
│   │   └── protocol.go              # Framing : 4 bytes BE length-prefix + JSON
│   ├── media/
│   │   ├── audio.go                 # Pipeline GStreamer Opus 48kHz / 1440 kbps
│   │   ├── video.go                 # Pipeline GStreamer AV1 (vaav1enc) / H.264 fallback
│   │   └── screenshare.go           # Capture PipeWire via portail XDG ScreenCast
│   ├── shm/
│   │   └── shm.go                   # Shared memory POSIX : écriture frames vidéo
│   ├── rpc/
│   │   └── server.go                # Serveur JSON-RPC 2.0 sur Unix socket
│   ├── storage/
│   │   └── storage.go               # GORM + SQLite : peers, messages, sessions
│   ├── tray/
│   │   └── tray.go                  # systray : icône, menu (Ouvrir / Quitter)
│   └── notify/
│       └── notify.go                # D-Bus org.freedesktop.Notifications
│
├── ui/
│   ├── main.go                      # QApplication, QQmlEngine, enregistrement types
│   ├── rpc/
│   │   └── client.go                # Client JSON-RPC Unix socket + goroutine notifications
│   ├── models/
│   │   ├── peer_model.go            # QAbstractListModel — liste des pairs
│   │   └── message_model.go         # QAbstractListModel — historique messages
│   ├── video/
│   │   └── shm_video.go             # QVideoSink + lecture SHM → frames QML
│   └── qml/
│       ├── main.qml
│       ├── screens/
│       │   ├── HomeScreen.qml       # Liste pairs, statuts, accès historique
│       │   ├── CallScreen.qml       # Appel vocal + rendu vidéo partage d'écran
│       │   └── SettingsScreen.qml   # Nom affiché, codec, résolution, FPS, ports
│       └── components/
│           ├── PeerCard.qml
│           ├── MessageBubble.qml
│           ├── IncomingCallDialog.qml
│           └── ApprovalDialog.qml   # Validation premier contact
│
├── assets/
│   ├── icon.png
│   └── p2p-chat.desktop
│
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

## 4. Cycle de vie applicatif

```
p2p-chat (binaire unique)
  │
  ├─► Lire/créer  ~/.config/p2p-chat/config.toml
  ├─► Générer     ~/.config/p2p-chat/identity.key  (si absent, Ed25519)
  ├─► Ouvrir      ~/.config/p2p-chat/db.sqlite
  ├─► Démarrer    serveur JSON-RPC  (~/.config/p2p-chat/rpc.sock)
  ├─► Démarrer    mDNS discovery
  ├─► Démarrer    écoute TCP entrante
  ├─► Démarrer    systray  (icône + menu)
  ├─► Spawn       goroutine UI  (QApplication via miqt, même processus)
  └─► Bloquer     sur signal  SIGTERM/SIGINT → shutdown propre
```

L'UI tourne dans une goroutine dédiée au thread principal Qt (contrainte Qt : le thread UI doit être le thread principal ou un thread dédié stable). La fermeture de la fenêtre UI ne termine pas le processus — le daemon continue. Le tray propose :

- **Ouvrir** — affiche la fenêtre UI si cachée/fermée
- **Quitter** — shutdown complet daemon + UI

## 5. Identité & authentification

- Génération **Ed25519** au premier lancement via `crypto/ed25519` (stdlib)
- Clé privée : `~/.config/p2p-chat/identity.key` — permissions `0600`, jamais exportée
- Clé publique encodée **base58** = identité publique du client, stockée dans `config.toml`

**Handshake TCP (premier contact) :**

```
A → B :  { "public_key": "<base58>", "display_name": "...", "nonce": "<32 bytes hex>" }
B → A :  { "public_key": "<base58>", "display_name": "...", "signed_nonce": "<sig hex>" }
A vérifie signed_nonce avec la pubkey de B
B vérifie de la même façon avec le nonce qu'il génère en retour
→ authentification mutuelle, pas de chiffrement de flux en v1
```

**Handshake TCP (pair connu) :**
Même échange, mais si la `public_key` est trouvée en base avec `is_blocked = false` et `approved_at` renseigné → connexion acceptée silencieusement, sans dialog UI.

**Premier contact :**
La `public_key` est inconnue → notification `peer.approval_request` envoyée à l'UI → `ApprovalDialog.qml` → l'utilisateur approuve ou rejette → stockage en SQLite.

## 6. Découverte mDNS

- Lib : `github.com/grandcat/zeroconf`
- Service annoncé : `_p2pchat._tcp` sur le port TCP configuré
- TXT records : `pk=<base58_pubkey>` + `name=<display_name>`
- **Désactivé automatiquement** dès qu'une session 1:1 est active
- **Réactivé** à la fin de la session
- Les pairs découverts sont notifiés à l'UI via `peer.discovered`
- Un pair qui disparaît du LAN déclenche `peer.lost`

## 7. Réseau TCP

- Port configurable, défaut `7777`
- Écoute permanente, même quand une session est active
- **1:1 strict** : toute connexion entrante supplémentaire reçoit immédiatement `{"error": "busy"}` et est fermée
- **Framing des messages TCP :**

```
┌─────────────────┬──────────────────────────┐
│  4 bytes (BE)   │  N bytes                 │
│  longueur JSON  │  payload JSON            │
└─────────────────┴──────────────────────────┘
```

- **Types de messages TCP** (échangés entre les deux daemons pairs) :

| Type | Direction | Description |
|---|---|---|
| `handshake` | bidirectionnel | Authentification initiale |
| `chat` | bidirectionnel | Message texte |
| `call.offer` | initiateur → récepteur | Proposition d'appel + type + ports RTP |
| `call.answer` | récepteur → initiateur | Acceptation |
| `call.reject` | récepteur → initiateur | Refus |
| `call.hangup` | bidirectionnel | Fin d'appel |
| `screenshare.start` | émetteur → récepteur | Début partage d'écran + port RTP |
| `screenshare.stop` | émetteur → récepteur | Fin partage d'écran |
| `ping` / `pong` | bidirectionnel | Keepalive |

## 8. Média — GStreamer via `go-gst`

### 8.1 Audio

**Émetteur :**
```
pipewiresrc (audio) → audioconvert → audioresample
  → opusenc (bitrate=1440000, bandwidth=fullband, frame-size=2.5ms)
  → rtpopuspay → udpsink (port=rtp_port_base)
```

**Récepteur :**
```
udpsrc (port=rtp_port_base) → rtpopusdepay
  → opusdec → audioconvert → audioresample → pipewiresink
```

### 8.2 Vidéo (partage d'écran)

La source vidéo est **toujours PipeWire via le portail XDG ScreenCast** (`org.freedesktop.portal.ScreenCast`). L'utilisateur choisit écran entier ou fenêtre via le dialog système natif Wayland.

**Émetteur — AV1 (défaut, si `vaav1enc` disponible) :**
```
pipewiresrc (fd=<portal_fd>, path=<node_id>)
  → videoconvert → videoscale → video/x-raw,width=W,height=H,framerate=FPS/1
  → vaav1enc (target-usage=4, keyframe-period=60)
  → rtpav1pay → udpsink (port=rtp_port_base+2)
```

**Émetteur — H.264 (fallback) :**
```
pipewiresrc → videoconvert → videoscale
  → vaapih264enc (rate-control=cbr, keyframe-period=60)
  → rtph264pay → udpsink (port=rtp_port_base+2)
```

**Récepteur :**
```
udpsrc (port=rtp_port_base+2) → rtpav1depay (ou rtph264depay)
  → vaav1dec (ou vaapih264dec)
  → videoconvert → video/x-raw,format=BGRA
  → appsink (emit-signals=true, max-buffers=2, drop=true)
```

L'`appsink` déclenche un callback Go à chaque frame → écriture en **shared memory POSIX** → notification JSON-RPC `screenshare.stream_ready` vers l'UI.

### 8.3 Détection codec au démarrage

Au lancement du daemon, `media/video.go` tente d'instancier `vaav1enc` via GStreamer. Si l'élément est absent ou si l'initialisation échoue → `config.toml` : `video_codec` forcé à `"h264"` pour la session, avec log d'avertissement. L'utilisateur peut forcer le choix dans les settings.

### 8.4 Ports RTP

```
rtp_port_base      (défaut 7778) → audio RTP
rtp_port_base + 1  (défaut 7779) → audio RTCP (optionnel)
rtp_port_base + 2  (défaut 7780) → vidéo/screen RTP
rtp_port_base + 3  (défaut 7781) → vidéo/screen RTCP (optionnel)
```

## 9. Shared Memory POSIX

- Lib : `golang.org/x/sys/unix`
- Clé SHM : `/p2pchat-screen-<call_id>`

**Layout mémoire :**

```
Offset  0  : uint32  width
Offset  4  : uint32  height
Offset  8  : uint32  frame_index   (incrémenté à chaque nouvelle frame)
Offset 12  : uint32  format        (0 = BGRA)
Offset 16  : []byte  pixel data    (width × height × 4 bytes)
```

- Le daemon **écrit** (mmap + mise à jour atomique de `frame_index`)
- L'UI **lit** via `shm_video.go` : polling léger sur `frame_index` (interval 16ms ~60fps) → `QVideoSink` → `VideoOutput` QML
- Nettoyage SHM (`shm_unlink`) à la fin de chaque session, dans les deux cas (fin normale ou erreur)

## 10. JSON-RPC 2.0 — contrat complet

Socket : `~/.config/p2p-chat/rpc.sock`

Toutes les requêtes UI → Daemon ont un `id`. Toutes les notifications Daemon → UI n'ont **pas** d'`id` (notifications JSON-RPC 2.0 pures).

### UI → Daemon (requêtes)

| Méthode | Paramètres | Retour |
|---|---|---|
| `peers.list` | — | `[]{id, public_key, display_name, hostname, status, last_seen}` |
| `peers.approve` | `{peer_id}` | `{ok: true}` |
| `peers.reject` | `{peer_id}` | `{ok: true}` |
| `peers.block` | `{peer_id}` | `{ok: true}` |
| `message.send` | `{peer_id, content}` | `{message_id, sent_at}` |
| `message.history` | `{peer_id, limit, offset}` | `[]{id, direction, content, sent_at, delivered}` |
| `call.start` | `{peer_id, type}` | `{call_id}` |
| `call.accept` | `{call_id}` | `{ok: true}` |
| `call.reject` | `{call_id}` | `{ok: true}` |
| `call.hangup` | `{call_id}` | `{ok: true}` |
| `screenshare.start` | `{call_id}` | `{ok: true}` |
| `screenshare.stop` | `{call_id}` | `{ok: true}` |
| `config.get` | — | `{...config complet}` |
| `config.set` | `{key, value}` | `{ok: true}` |
| `daemon.status` | — | `{status, peer_connected, call_active}` |

### Daemon → UI (notifications)

| Méthode | Paramètres |
|---|---|
| `peer.discovered` | `{public_key, display_name, hostname, addr}` |
| `peer.lost` | `{public_key}` |
| `peer.approval_request` | `{public_key, display_name, hostname, addr}` |
| `message.received` | `{peer_id, message_id, content, sent_at}` |
| `call.incoming` | `{call_id, peer_id, type}` |
| `call.accepted` | `{call_id}` |
| `call.rejected` | `{call_id}` |
| `call.ended` | `{call_id, reason}` — reason : `"hangup"` \| `"error"` \| `"remote_hangup"` |
| `screenshare.stream_ready` | `{call_id, shm_key, width, height}` |
| `screenshare.stopped` | `{call_id}` |
| `daemon.status` | `{status}` — `"idle"` \| `"connected"` \| `"in_call"` |

## 11. Configuration TOML

Chemin : `~/.config/p2p-chat/config.toml`

```toml
[identity]
display_name = ""           # défaut : $HOSTNAME au 1er lancement
public_key   = ""           # clé publique Ed25519 base58, générée automatiquement

[network]
port          = 7777        # port TCP (handshake + signaling + messages)
rtp_port_base = 7778        # base des ports UDP RTP (voir §8.4)
mdns_service  = "_p2pchat._tcp"

[media]
video_codec       = "av1"   # "av1" | "h264" (auto-détecté au 1er lancement)
video_max_res     = "2160p" # "720p" | "1080p" | "2160p"
video_max_fps     = 60      # 30 | 60
audio_bitrate     = 1440    # kbit/s
audio_samplerate  = 48000   # Hz

[ui]
autostart_ui = true         # afficher l'UI au démarrage du daemon
```

## 12. Base de données SQLite — modèles GORM

Chemin : `~/.config/p2p-chat/db.sqlite`

```go
type Peer struct {
    ID          uint           `gorm:"primarykey"`
    PublicKey   string         `gorm:"uniqueIndex;not null"`
    DisplayName string         `gorm:"not null"`
    Hostname    string
    ApprovedAt  time.Time      `gorm:"not null"`
    LastSeenAt  *time.Time
    IsBlocked   bool           `gorm:"default:false"`
}

type Message struct {
    ID        uint      `gorm:"primarykey"`
    PeerID    uint      `gorm:"not null;index"`
    Peer      Peer
    Direction string    `gorm:"not null"` // "in" | "out"
    Content   string    `gorm:"not null"`
    SentAt    time.Time `gorm:"not null"`
    Delivered bool      `gorm:"default:false"`
}

type CallSession struct {
    ID           uint       `gorm:"primarykey"`
    PeerID       uint       `gorm:"not null;index"`
    Peer         Peer
    StartedAt    time.Time  `gorm:"not null"`
    EndedAt      *time.Time
    Type         string     // "audio" | "screenshare" | "audio+screenshare"
    TerminatedBy string     // "local" | "remote" | "error"
}
```

## 13. Notifications desktop

Via D-Bus `org.freedesktop.Notifications` (`github.com/godbus/dbus/v5`), uniquement si l'UI est cachée ou fermée :

| Événement | Titre | Corps | Actions |
|---|---|---|---|
| Appel entrant | `p2p-chat — Appel entrant` | `<display_name> vous appelle` | `Accepter` / `Refuser` |
| Message reçu | `p2p-chat — <display_name>` | Aperçu du message (50 chars max) | — |

Les actions de la notification (Accepter/Refuser) envoient une requête JSON-RPC au daemon directement depuis `notify.go`, sans passer par l'UI.

## 14. Makefile

```makefile
BINARY     = p2p-chat
INSTALL_BIN  = $(HOME)/.local/bin
INSTALL_APPS = $(HOME)/.local/share/applications

.PHONY: build install uninstall clean

build:
	go build -o bin/$(BINARY) ./cmd/p2p-chat

install: build
	install -Dm755 bin/$(BINARY)           $(INSTALL_BIN)/$(BINARY)
	install -Dm644 assets/p2p-chat.desktop $(INSTALL_APPS)/p2p-chat.desktop

uninstall:
	rm -f $(INSTALL_BIN)/$(BINARY)
	rm -f $(INSTALL_APPS)/p2p-chat.desktop

clean:
	rm -rf bin/
```

## 15. Fichier `.desktop`

```ini
[Desktop Entry]
Name=p2p-chat
Comment=Peer-to-peer LAN communication
Exec=p2p-chat
Icon=p2p-chat
Terminal=false
Type=Application
Categories=Network;Chat;
Keywords=chat;voip;screenshare;p2p;lan;
StartupWMClass=p2p-chat
```

## 16. Dépendances Go complètes

| Module | Usage |
|---|---|
| `github.com/mappu/miqt/qt6` | Bindings Qt6 (UI complète) |
| `github.com/grandcat/zeroconf` | mDNS / DNS-SD discovery |
| `github.com/go-gst/go-gst` | Pipelines GStreamer (audio, vidéo, screen) |
| `github.com/BurntSushi/toml` | Lecture/écriture config TOML |
| `gorm.io/gorm` | ORM SQLite |
| `gorm.io/driver/sqlite` | Driver SQLite pour GORM |
| `github.com/getlantern/systray` | Icône tray système |
| `github.com/godbus/dbus/v5` | Notifications D-Bus + actions |
| `golang.org/x/sys/unix` | Shared memory POSIX (`shm_open`, `mmap`) |
| `crypto/ed25519` | Génération clés, signature (stdlib) |
| `encoding/json` | JSON-RPC payload (stdlib) |
| `net` | Unix socket, TCP (stdlib) |

## 17. Ce qui est hors scope v1

Pour mémoire, les points explicitement reportés à une version ultérieure :

- Chiffrement du flux TCP/RTP (pas de TLS, pas de Noise Protocol)
- Sessions groupe (N > 2)
- Appels vidéo face caméra (uniquement partage d'écran en v1)
- Transfert de fichiers
- Communication inter-réseau (pas de STUN/TURN, intranet uniquement)
- Appels audio sans partage d'écran simultané *(audio seul est prévu, mais sans vidéo caméra)*
