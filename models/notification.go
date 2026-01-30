package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== NOTIFICATION ENTITY ====================

type Notification struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	Description string `json:"description,omitempty"`
	Content     string `json:"content,omitempty"`
	Type        string `json:"type,omitempty"`
	IsRead      bool   `gorm:"default:false" json:"isRead"`

	// Timestamps
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`

	// Foreign Keys
	ReceiveUserID *string `gorm:"column:receive_user;type:varchar(28)" json:"receiveUser,omitempty"`

	// Relations
	User *User `gorm:"foreignKey:ReceiveUserID" json:"user,omitempty"`
}

func (Notification) TableName() string {
	return "notifications"
}

func (n *Notification) BeforeCreate(tx *gorm.DB) error {
	if n.ID == "" {
		n.ID = uuid.New().String()
	}
	return nil
}

// ==================== NOTIFICATION DTOs ====================

type CreateNotificationDTO struct {
	Description string  `json:"description" binding:"omitempty"`
	Content     string  `json:"content" binding:"required"`
	Type        *string `json:"type" binding:"omitempty"`
	ReceiveUser string  `json:"receiveUser" binding:"required"`
}

func (dto *CreateNotificationDTO) ToNotification() *Notification {
	n := &Notification{
		Description:   dto.Description,
		Content:       dto.Content,
		ReceiveUserID: &dto.ReceiveUser,
		IsRead:        false,
	}
	if dto.Type != nil {
		n.Type = *dto.Type
	}
	return n
}

type UpdateNotificationDTO struct {
	IsRead *bool `json:"isRead" binding:"required"`
}

func (dto *UpdateNotificationDTO) ApplyToNotification(n *Notification) {
	if dto.IsRead != nil {
		n.IsRead = *dto.IsRead
	}
}

type NotificationResponse struct {
	ID          string    `json:"id"`
	Description string    `json:"description,omitempty"`
	Content     string    `json:"content,omitempty"`
	Type        string    `json:"type,omitempty"`
	IsRead      bool      `json:"isRead"`
	ReceiveUser string    `json:"receiveUser,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (n *Notification) ToResponse() NotificationResponse {
	resp := NotificationResponse{
		ID:          n.ID,
		Description: n.Description,
		Content:     n.Content,
		Type:        n.Type,
		IsRead:      n.IsRead,
		CreatedAt:   n.CreatedAt,
	}
	if n.ReceiveUserID != nil {
		resp.ReceiveUser = *n.ReceiveUserID
	}
	return resp
}
