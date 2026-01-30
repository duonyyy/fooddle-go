package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== TOPPING ENTITY ====================

// Topping model - chuyển từ topping.entity.ts
type Topping struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	Name        string  `gorm:"not null" json:"name"`
	Price       float64 `gorm:"type:decimal(10,2);default:0" json:"price"` // 0 = free topping
	IsAvailable bool    `gorm:"default:true" json:"isAvailable"`

	// Timestamps
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`

	// Foreign Key
	FoodID *string `gorm:"column:food_id;type:uuid" json:"foodId,omitempty"`

	// Relation
	Food *Food `gorm:"foreignKey:FoodID;constraint:OnDelete:CASCADE" json:"food,omitempty"`
}

func (Topping) TableName() string {
	return "toppings"
}

func (t *Topping) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

// ==================== TOPPING DTOs ====================

// CreateToppingDTO - tương đương create-topping.dto.ts
type CreateToppingDTO struct {
	Name        string  `json:"name" binding:"required"`
	Price       string  `json:"price" binding:"required"` // String như NestJS
	IsAvailable *bool   `json:"isAvailable" binding:"omitempty"`
	Image       *string `json:"image" binding:"omitempty"`
}

func (dto *CreateToppingDTO) ToTopping() *Topping {
	isAvailable := true
	if dto.IsAvailable != nil {
		isAvailable = *dto.IsAvailable
	}

	// Parse price từ string sang float
	var price float64
	_, _ = fmt.Sscanf(dto.Price, "%f", &price)

	return &Topping{
		Name:        dto.Name,
		Price:       price,
		IsAvailable: isAvailable,
	}
}

// UpdateToppingDTO - tương đương update-topping.dto.ts (PartialType)
type UpdateToppingDTO struct {
	Name        *string `json:"name" binding:"omitempty"`
	Price       *string `json:"price" binding:"omitempty"`
	IsAvailable *bool   `json:"isAvailable" binding:"omitempty"`
}

func (dto *UpdateToppingDTO) ApplyToTopping(t *Topping) {
	if dto.Name != nil {
		t.Name = *dto.Name
	}
	if dto.Price != nil {
		var price float64
		_, _ = fmt.Sscanf(*dto.Price, "%f", &price)
		t.Price = price
	}
	if dto.IsAvailable != nil {
		t.IsAvailable = *dto.IsAvailable
	}
}

// ToppingResponse - response DTO
type ToppingResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Price       float64   `json:"price"`
	IsAvailable bool      `json:"isAvailable"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (t *Topping) ToResponse() ToppingResponse {
	return ToppingResponse{
		ID:          t.ID,
		Name:        t.Name,
		Price:       t.Price,
		IsAvailable: t.IsAvailable,
		CreatedAt:   t.CreatedAt,
	}
}
