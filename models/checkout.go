package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

type CheckoutStatus string

const (
	CheckoutStatusPending   CheckoutStatus = "PENDING"
	CheckoutStatusCompleted CheckoutStatus = "COMPLETED"
	CheckoutStatusFailed    CheckoutStatus = "FAILED"
	CheckoutStatusCancelled CheckoutStatus = "CANCELLED"
)

// ==================== CHECKOUT ENTITY ====================

type Checkout struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	UserID          string          `gorm:"type:varchar(28);not null" json:"userId"` // Changed to varchar(28) to match User ID
	OrderID         *string         `gorm:"type:uuid" json:"orderId,omitempty"`
	Amount          float64         `gorm:"type:decimal(10,2);not null" json:"amount"`
	PaymentMethod   string          `gorm:"type:varchar(50);not null" json:"paymentMethod"`
	PaymentIntentID *string         `gorm:"type:uuid" json:"paymentIntentId,omitempty"`
	PaymentUrl      *string         `gorm:"type:varchar" json:"paymentUrl,omitempty"`
	Status          CheckoutStatus  `gorm:"type:varchar(20);default:'PENDING'" json:"status"`
	PaymentDetails  json.RawMessage `gorm:"type:jsonb" json:"paymentDetails,omitempty"`

	// Timestamps
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

	// Relations
	User  *User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Order *Order `gorm:"foreignKey:OrderID" json:"order,omitempty"`
}

func (Checkout) TableName() string {
	return "checkouts"
}

func (c *Checkout) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

// ==================== CHECKOUT DTOs ====================

type CreateCheckoutDTO struct {
	FoodID          string                 `json:"foodId" binding:"required,uuid"`
	Amount          float64                `json:"amount" binding:"required"`
	PaymentMethod   string                 `json:"paymentMethod" binding:"required"`
	Status          *CheckoutStatus        `json:"status" binding:"omitempty"`
	PaymentIntentID *string                `json:"paymentIntentId" binding:"omitempty"`
	PaymentDetails  map[string]interface{} `json:"paymentDetails" binding:"omitempty"`
}

func (dto *CreateCheckoutDTO) ToCheckout() *Checkout {
	c := &Checkout{
		Amount:        dto.Amount,
		PaymentMethod: dto.PaymentMethod,
		Status:        CheckoutStatusPending,
	}
	if dto.Status != nil {
		c.Status = *dto.Status
	}
	if dto.PaymentIntentID != nil {
		c.PaymentIntentID = dto.PaymentIntentID
	}
	if dto.PaymentDetails != nil {
		bytes, _ := json.Marshal(dto.PaymentDetails)
		c.PaymentDetails = bytes
	}
	// Note: FoodID logic needs to be handled in service to create/link Order
	return c
}

type CheckoutResponse struct {
	ID              string                 `json:"id"`
	UserID          string                 `json:"userId"`
	OrderID         *string                `json:"orderId,omitempty"`
	Amount          float64                `json:"amount"`
	PaymentMethod   string                 `json:"paymentMethod"`
	PaymentIntentID *string                `json:"paymentIntentId,omitempty"`
	PaymentUrl      *string                `json:"paymentUrl,omitempty"`
	Status          CheckoutStatus         `json:"status"`
	PaymentDetails  map[string]interface{} `json:"paymentDetails,omitempty"`
	CreatedAt       time.Time              `json:"createdAt"`
	UpdatedAt       time.Time              `json:"updatedAt"`
}

func (c *Checkout) ToResponse() CheckoutResponse {
	var details map[string]interface{}
	if len(c.PaymentDetails) > 0 {
		_ = json.Unmarshal(c.PaymentDetails, &details)
	}

	return CheckoutResponse{
		ID:              c.ID,
		UserID:          c.UserID,
		OrderID:         c.OrderID,
		Amount:          c.Amount,
		PaymentMethod:   c.PaymentMethod,
		PaymentIntentID: c.PaymentIntentID,
		PaymentUrl:      c.PaymentUrl,
		Status:          c.Status,
		PaymentDetails:  details,
		CreatedAt:       c.CreatedAt,
		UpdatedAt:       c.UpdatedAt,
	}
}
