package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== MESSAGE ENTITY ====================

type Message struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	Content        string          `gorm:"type:text" json:"content"`
	MessageType    string          `json:"messageType,omitempty"` // 'text', 'image', 'file', 'location'
	AttachmentUrl  string          `json:"attachmentUrl,omitempty"`
	AttachmentType string          `json:"attachmentType,omitempty"`
	IsRead         bool            `gorm:"default:false" json:"isRead"`
	ReadAt         *time.Time      `json:"readAt,omitempty"`
	IsEdited       bool            `gorm:"default:false" json:"isEdited"`
	EditedAt       *time.Time      `json:"editedAt,omitempty"`
	IsDeleted      bool            `gorm:"default:false" json:"isDeleted"`
	DeletedAt      *time.Time      `json:"deletedAt,omitempty"`
	Metadata       json.RawMessage `gorm:"type:jsonb" json:"metadata,omitempty"`

	// Foreign Keys
	ConversationID string  `gorm:"column:conversation_id;type:uuid" json:"conversationId"`
	SenderID       *string `gorm:"column:sender_id;type:varchar(28)" json:"senderId"`
	ReplyToID      *string `gorm:"column:reply_to_message_id;type:uuid" json:"replyToMessageId,omitempty"`

	// Relations
	Conversation *Conversation `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE" json:"conversation,omitempty"`
	Sender       *User         `gorm:"foreignKey:SenderID" json:"sender,omitempty"`

	// Timestamps
	CreatedAt time.Time `gorm:"autoCreateTime;index" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (Message) TableName() string {
	return "messages"
}

func (m *Message) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.New().String()
	}
	return nil
}

// ==================== MESSAGE DTOs ====================

type CreateMessageDTO struct {
	ConversationID string                 `json:"conversationId" binding:"required,uuid"`
	SenderID       string                 `json:"senderId" binding:"required"`
	Content        string                 `json:"content" binding:"required"`
	MessageType    *string                `json:"messageType" binding:"omitempty"`
	AttachmentUrl  *string                `json:"attachmentUrl" binding:"omitempty"`
	AttachmentType *string                `json:"attachmentType" binding:"omitempty"`
	Metadata       map[string]interface{} `json:"metadata" binding:"omitempty"`
	ReplyToID      *string                `json:"replyToMessageId" binding:"omitempty,uuid"`
}

func (dto *CreateMessageDTO) ToMessage() *Message {
	m := &Message{
		ConversationID: dto.ConversationID,
		SenderID:       &dto.SenderID,
		Content:        dto.Content,
	}
	if dto.MessageType != nil {
		m.MessageType = *dto.MessageType
	}
	if dto.AttachmentUrl != nil {
		m.AttachmentUrl = *dto.AttachmentUrl
	}
	if dto.AttachmentType != nil {
		m.AttachmentType = *dto.AttachmentType
	}
	if dto.ReplyToID != nil {
		m.ReplyToID = dto.ReplyToID
	}
	if dto.Metadata != nil {
		bytes, _ := json.Marshal(dto.Metadata)
		m.Metadata = bytes
	}
	return m
}

type MessageResponse struct {
	ID             string                 `json:"id"`
	ConversationID string                 `json:"conversationId"`
	Sender         *UserResponse          `json:"sender,omitempty"`
	Content        string                 `json:"content"`
	MessageType    string                 `json:"messageType,omitempty"`
	AttachmentUrl  string                 `json:"attachmentUrl,omitempty"`
	IsRead         bool                   `json:"isRead"`
	CreatedAt      time.Time              `json:"createdAt"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	ReplyToID      *string                `json:"replyToMessageId,omitempty"`
}

func (m *Message) ToResponse() MessageResponse {
	var meta map[string]interface{}
	if len(m.Metadata) > 0 {
		_ = json.Unmarshal(m.Metadata, &meta)
	}

	resp := MessageResponse{
		ID:             m.ID,
		ConversationID: m.ConversationID,
		Content:        m.Content,
		MessageType:    m.MessageType,
		AttachmentUrl:  m.AttachmentUrl,
		IsRead:         m.IsRead,
		CreatedAt:      m.CreatedAt,
		Metadata:       meta,
		ReplyToID:      m.ReplyToID,
	}
	if m.Sender != nil {
		u := m.Sender.ToResponse()
		resp.Sender = &u
	}
	return resp
}
