package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== PENDING SHIPPER ASSIGNMENT ENTITY ====================

type PendingShipperAssignment struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	Priority        int        `gorm:"default:1" json:"priority"`
	AttemptCount    int        `gorm:"default:0" json:"attemptCount"`
	LastAttemptAt   *time.Time `json:"lastAttemptAt,omitempty"`
	NextAttemptAt   *time.Time `json:"nextAttemptAt,omitempty"`
	Notes           string     `gorm:"type:text" json:"notes,omitempty"`
	IsSentToShipper bool       `gorm:"default:false" json:"isSentToShipper"`

	// Foreign Keys
	OrderID *string `gorm:"column:order_id;type:uuid" json:"orderId,omitempty"`

	// Relations
	Order *Order `gorm:"foreignKey:OrderID" json:"order,omitempty"`

	// Timestamps
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

func (PendingShipperAssignment) TableName() string {
	return "pending_shipper_assignments"
}

func (psa *PendingShipperAssignment) BeforeCreate(tx *gorm.DB) error {
	if psa.ID == "" {
		psa.ID = uuid.New().String()
	}
	return nil
}

// ==================== DTOs ====================
// These might be internal, but good to have DTOs for system operations

type CreatePendingAssignmentDTO struct {
	OrderID       string     `json:"orderId" binding:"required,uuid"`
	Priority      *int       `json:"priority" binding:"omitempty"`
	NextAttemptAt *time.Time `json:"nextAttemptAt" binding:"omitempty"`
}

func (dto *CreatePendingAssignmentDTO) ToAssignment() *PendingShipperAssignment {
	psa := &PendingShipperAssignment{
		OrderID: &dto.OrderID,
	}
	if dto.Priority != nil {
		psa.Priority = *dto.Priority
	}
	if dto.NextAttemptAt != nil {
		psa.NextAttemptAt = dto.NextAttemptAt
	}
	return psa
}
