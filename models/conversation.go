package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

type ConversationType string

const (
	ConversationTypeCustomerShop    ConversationType = "customer_shop"
	ConversationTypeCustomerShipper ConversationType = "customer_shipper"
	ConversationTypeSupport         ConversationType = "support"
)

// ==================== CONVERSATION ENTITY ====================

type Conversation struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	LastMessage   string           `json:"lastMessage,omitempty"`
	LastMessageAt *time.Time       `json:"lastMessageAt,omitempty"`
	IsBlocked     bool             `gorm:"default:false" json:"isBlocked"`
	BlockedBy     string           `json:"blockedBy,omitempty"`
	Type          ConversationType `gorm:"column:conversation_type;type:varchar(20);default:'customer_shop'" json:"conversationType"`

	// Foreign Keys
	Participant1ID *string `gorm:"column:participant1_id;type:varchar(28)" json:"participant1Id,omitempty"`
	Participant2ID *string `gorm:"column:participant2_id;type:varchar(28)" json:"participant2Id,omitempty"`
	OrderID        *string `gorm:"column:order_id;type:uuid" json:"orderId,omitempty"`
	RestaurantID   *string `gorm:"column:restaurant_id;type:uuid" json:"restaurantId,omitempty"`

	// Relations
	Participant1 *User     `gorm:"foreignKey:Participant1ID" json:"participant1,omitempty"`
	Participant2 *User     `gorm:"foreignKey:Participant2ID" json:"participant2,omitempty"`
	Messages     []Message `gorm:"foreignKey:ConversationID" json:"messages,omitempty"`

	// Timestamps
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (Conversation) TableName() string {
	return "conversations"
}

func (c *Conversation) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

// ==================== CONVERSATION DTOs ====================

type CreateConversationDTO struct {
	Participant1ID string           `json:"participant1Id" binding:"required"`
	Participant2ID string           `json:"participant2Id" binding:"required"`
	Type           ConversationType `json:"type" binding:"required"`
	OrderID        *string          `json:"orderId" binding:"omitempty"`
	RestaurantID   *string          `json:"restaurantId" binding:"omitempty"`
}

func (dto *CreateConversationDTO) ToConversation() *Conversation {
	c := &Conversation{
		Participant1ID: &dto.Participant1ID,
		Participant2ID: &dto.Participant2ID,
		Type:           dto.Type,
	}
	if dto.OrderID != nil {
		c.OrderID = dto.OrderID
	}
	if dto.RestaurantID != nil {
		c.RestaurantID = dto.RestaurantID
	}
	return c
}

type ConversationResponse struct {
	ID            string           `json:"id"`
	Participant1  *UserResponse    `json:"participant1,omitempty"`
	Participant2  *UserResponse    `json:"participant2,omitempty"`
	LastMessage   string           `json:"lastMessage,omitempty"`
	LastMessageAt *time.Time       `json:"lastMessageAt,omitempty"`
	IsBlocked     bool             `json:"isBlocked"`
	Type          ConversationType `json:"conversationType"`
	OrderID       *string          `json:"orderId,omitempty"`
	RestaurantID  *string          `json:"restaurantId,omitempty"`
	CreatedAt     time.Time        `json:"createdAt"`
	UpdatedAt     time.Time        `json:"updatedAt"`
}

func (c *Conversation) ToResponse() ConversationResponse {
	resp := ConversationResponse{
		ID:            c.ID,
		LastMessage:   c.LastMessage,
		LastMessageAt: c.LastMessageAt,
		IsBlocked:     c.IsBlocked,
		Type:          c.Type,
		OrderID:       c.OrderID,
		RestaurantID:  c.RestaurantID,
		CreatedAt:     c.CreatedAt,
		UpdatedAt:     c.UpdatedAt,
	}
	if c.Participant1 != nil {
		u := c.Participant1.ToResponse()
		resp.Participant1 = &u
	}
	if c.Participant2 != nil {
		u := c.Participant2.ToResponse()
		resp.Participant2 = &u
	}
	return resp
}
