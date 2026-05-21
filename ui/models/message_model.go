package models

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/mappu/miqt/qt6"
)

const (
	MsgRoleID        = int(qt6.Qt__UserRole) + 1
	MsgRoleDirection = int(qt6.Qt__UserRole) + 2
	MsgRoleContent   = int(qt6.Qt__UserRole) + 3
	MsgRoleSentAt    = int(qt6.Qt__UserRole) + 4
	MsgRoleDelivered = int(qt6.Qt__UserRole) + 5
)

type MessageData struct {
	ID        uint      `json:"id"`
	Direction string    `json:"direction"`
	Content   string    `json:"content"`
	SentAt    time.Time `json:"sent_at"`
	Delivered bool      `json:"delivered"`
}

type MessageModel struct {
	mu       sync.Mutex
	model    *qt6.QStandardItemModel
	messages []MessageData
}

func NewMessageModel() *MessageModel {
	return &MessageModel{
		model: qt6.NewQStandardItemModel(),
	}
}

func (mm *MessageModel) Model() *qt6.QStandardItemModel {
	return mm.model
}

func (mm *MessageModel) SetFromJSON(raw json.RawMessage) {
	var messages []MessageData
	if err := json.Unmarshal(raw, &messages); err != nil {
		return
	}
	mm.mu.Lock()
	mm.messages = messages
	mm.mu.Unlock()
	mm.rebuild()
}

func (mm *MessageModel) Append(msg MessageData) {
	mm.mu.Lock()
	mm.messages = append(mm.messages, msg)
	mm.mu.Unlock()
	mm.model.AppendRowWithItem(mm.makeItem(msg))
}

func (mm *MessageModel) Clear() {
	mm.mu.Lock()
	mm.messages = nil
	mm.mu.Unlock()
	mm.model.Clear()
}

func (mm *MessageModel) rebuild() {
	mm.mu.Lock()
	messages := make([]MessageData, len(mm.messages))
	copy(messages, mm.messages)
	mm.mu.Unlock()

	mm.model.Clear()
	for _, m := range messages {
		mm.model.AppendRowWithItem(mm.makeItem(m))
	}
}

func (mm *MessageModel) makeItem(m MessageData) *qt6.QStandardItem {
	item := qt6.NewQStandardItem()
	item.SetData(qt6.NewQVariant5(uint(m.ID)), MsgRoleID)
	item.SetData(qt6.NewQVariant11(m.Direction), MsgRoleDirection)
	item.SetData(qt6.NewQVariant11(m.Content), MsgRoleContent)
	item.SetData(qt6.NewQVariant11(m.SentAt.Format("15:04")), MsgRoleSentAt)
	item.SetData(qt6.NewQVariant8(m.Delivered), MsgRoleDelivered)
	return item
}
