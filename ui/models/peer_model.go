package models

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/mappu/miqt/qt6"
)

const (
	PeerRoleID                   = int(qt6.UserRole) + 1
	PeerRolePublicKey            = int(qt6.UserRole) + 2
	PeerRoleDisplayName          = int(qt6.UserRole) + 3
	PeerRoleHostname             = int(qt6.UserRole) + 4
	PeerRoleStatus               = int(qt6.UserRole) + 5
	PeerRoleLastSeen             = int(qt6.UserRole) + 6
	PeerRoleApproved             = int(qt6.UserRole) + 7
	PeerRoleAwaitingTheirApproval = int(qt6.UserRole) + 8
)

type PeerData struct {
	ID                   uint       `json:"id"`
	PublicKey            string     `json:"public_key"`
	DisplayName          string     `json:"display_name"`
	Hostname             string     `json:"hostname"`
	Status               string     `json:"status"`
	LastSeen             *time.Time `json:"last_seen"`
	Approved             bool       `json:"approved"`
	AwaitingTheirApproval bool      `json:"awaiting_their_approval"`
}

type PeerModel struct {
	mu    sync.Mutex
	model *qt6.QStandardItemModel
	peers []PeerData
}

func NewPeerModel() *PeerModel {
	return &PeerModel{
		model: qt6.NewQStandardItemModel(),
	}
}

func (pm *PeerModel) Model() *qt6.QStandardItemModel {
	return pm.model
}

func (pm *PeerModel) SetFromJSON(raw json.RawMessage) {
	var peers []PeerData
	if err := json.Unmarshal(raw, &peers); err != nil {
		return
	}
	pm.mu.Lock()
	pm.peers = peers
	pm.mu.Unlock()
	pm.rebuild()
}

func (pm *PeerModel) AddPeer(p PeerData) {
	pm.mu.Lock()
	for i, existing := range pm.peers {
		if existing.PublicKey == p.PublicKey {
			if p.ID == 0 {
				p.ID = existing.ID
			}
			pm.peers[i] = p
			pm.mu.Unlock()
			pm.rebuild()
			return
		}
	}
	pm.peers = append(pm.peers, p)
	pm.mu.Unlock()
	pm.rebuild()
}

// MarkConnected sets a peer's status to "connected" and clears
// AwaitingTheirApproval. Used when proof of an active session arrives
// (e.g. an incoming message) before the daemon.status notification fires.
func (pm *PeerModel) MarkConnected(peerID uint) {
	pm.mu.Lock()
	changed := false
	for i, p := range pm.peers {
		if p.ID == peerID && p.Status != "connected" {
			pm.peers[i].Status = "connected"
			pm.peers[i].AwaitingTheirApproval = false
			changed = true
			break
		}
	}
	pm.mu.Unlock()
	if changed {
		pm.rebuild()
	}
}

func (pm *PeerModel) RemovePeer(publicKey string) {
	pm.mu.Lock()
	for i, p := range pm.peers {
		if p.PublicKey == publicKey {
			pm.peers = append(pm.peers[:i], pm.peers[i+1:]...)
			break
		}
	}
	pm.mu.Unlock()
	pm.rebuild()
}

func (pm *PeerModel) DisplayName(peerID uint) string {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	for _, p := range pm.peers {
		if p.ID == peerID {
			if p.DisplayName != "" {
				return p.DisplayName
			}
			return p.Hostname
		}
	}
	return ""
}

func (pm *PeerModel) rebuild() {
	pm.mu.Lock()
	peers := make([]PeerData, len(pm.peers))
	copy(peers, pm.peers)
	pm.mu.Unlock()

	pm.model.Clear()
	for _, p := range peers {
		item := qt6.NewQStandardItem()
		lastSeen := ""
		if p.LastSeen != nil {
			lastSeen = p.LastSeen.Format("2006-01-02 15:04")
		}
		item.SetData(qt6.NewQVariant5(uint(p.ID)), PeerRoleID)
		item.SetData(qt6.NewQVariant11(p.PublicKey), PeerRolePublicKey)
		item.SetData(qt6.NewQVariant11(p.DisplayName), PeerRoleDisplayName)
		item.SetData(qt6.NewQVariant11(p.Hostname), PeerRoleHostname)
		item.SetData(qt6.NewQVariant11(p.Status), PeerRoleStatus)
		item.SetData(qt6.NewQVariant11(lastSeen), PeerRoleLastSeen)
		item.SetData(qt6.NewQVariant8(p.Approved), PeerRoleApproved)
		item.SetData(qt6.NewQVariant8(p.AwaitingTheirApproval), PeerRoleAwaitingTheirApproval)
		pm.model.AppendRowWithItem(item)
	}
}
