package storage

import (
	"path/filepath"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"p2p-chat/internal/config"
)

type Peer struct {
	ID          uint       `gorm:"primarykey"`
	PublicKey   string     `gorm:"uniqueIndex;not null"`
	DisplayName string     `gorm:"not null"`
	Hostname    string
	ApprovedAt  time.Time  `gorm:"not null"`
	LastSeenAt  *time.Time
	IsBlocked   bool       `gorm:"default:false"`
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

var db *gorm.DB

func Init() error {
	dbPath := filepath.Join(config.Dir(), "db.sqlite")
	var err error
	db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return err
	}
	return db.AutoMigrate(&Peer{}, &Message{}, &CallSession{})
}

func DB() *gorm.DB {
	return db
}

func GetPeerByPublicKey(pk string) (*Peer, error) {
	var peer Peer
	result := db.Where("public_key = ?", pk).First(&peer)
	if result.Error != nil {
		return nil, result.Error
	}
	return &peer, nil
}

func CreatePeer(peer *Peer) error {
	return db.Create(peer).Error
}

// GetOrCreatePeer atomically finds a peer by public key or creates it.
// The passed peer's ID is populated on return (either the existing record's or the new one's).
func GetOrCreatePeer(peer *Peer) error {
	return db.Where("public_key = ?", peer.PublicKey).FirstOrCreate(peer).Error
}

func UpdatePeer(peer *Peer) error {
	return db.Save(peer).Error
}

func ListPeers() ([]Peer, error) {
	var peers []Peer
	result := db.Where("is_blocked = ?", false).Find(&peers)
	return peers, result.Error
}

func GetPeerByID(id uint) (*Peer, error) {
	var peer Peer
	result := db.First(&peer, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &peer, nil
}

func ApprovePeer(id uint) error {
	now := time.Now()
	return db.Model(&Peer{}).Where("id = ?", id).Updates(map[string]interface{}{
		"approved_at": now,
		"is_blocked":  false,
	}).Error
}

func RejectPeer(id uint) error {
	return db.Delete(&Peer{}, id).Error
}

func BlockPeer(id uint) error {
	return db.Model(&Peer{}).Where("id = ?", id).Update("is_blocked", true).Error
}

func SaveMessage(msg *Message) error {
	return db.Create(msg).Error
}

func GetMessages(peerID uint, limit, offset int) ([]Message, error) {
	var messages []Message
	result := db.Where("peer_id = ?", peerID).
		Order("sent_at desc").
		Limit(limit).
		Offset(offset).
		Find(&messages)
	return messages, result.Error
}

func MarkDelivered(msgID uint) error {
	return db.Model(&Message{}).Where("id = ?", msgID).Update("delivered", true).Error
}

func CreateCallSession(session *CallSession) error {
	return db.Create(session).Error
}

func EndCallSession(id uint, endedAt time.Time, terminatedBy string) error {
	return db.Model(&CallSession{}).Where("id = ?", id).Updates(map[string]interface{}{
		"ended_at":      endedAt,
		"terminated_by": terminatedBy,
	}).Error
}

func DeletePeer(id uint) error {
	if err := db.Where("peer_id = ?", id).Delete(&Message{}).Error; err != nil {
		return err
	}
	if err := db.Where("peer_id = ?", id).Delete(&CallSession{}).Error; err != nil {
		return err
	}
	return db.Delete(&Peer{}, id).Error
}

func UpdatePeerLastSeen(peerID uint) error {
	now := time.Now()
	return db.Model(&Peer{}).Where("id = ?", peerID).Update("last_seen_at", &now).Error
}
