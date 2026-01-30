package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

type PromotionType string

const (
	PromotionTypeFoodDiscount     PromotionType = "FOOD_DISCOUNT"
	PromotionTypeShippingDiscount PromotionType = "SHIPPING_DISCOUNT"
)

// ==================== PROMOTION ENTITY ====================

type Promotion struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	Description       string        `json:"description,omitempty"`
	Type              PromotionType `gorm:"type:varchar(30);default:'FOOD_DISCOUNT'" json:"type"`
	DiscountPercent   *float64      `gorm:"type:decimal(10,2)" json:"discountPercent,omitempty"`
	DiscountAmount    *float64      `gorm:"type:decimal(10,2)" json:"discountAmount,omitempty"`
	MinOrderValue     *float64      `gorm:"type:decimal(10,2)" json:"minOrderValue,omitempty"`
	MaxDiscountAmount *float64      `gorm:"type:decimal(10,2)" json:"maxDiscountAmount,omitempty"`
	Image             string        `json:"image,omitempty"`
	Code              string        `gorm:"type:varchar(50);unique" json:"code"`
	StartDate         *time.Time    `json:"startDate,omitempty"`
	EndDate           *time.Time    `json:"endDate,omitempty"`
	NumberOfUsed      int           `gorm:"default:0" json:"numberOfUsed"`
	MaxUsage          *int          `json:"maxUsage,omitempty"`

	// Relations
	Orders []Order `gorm:"foreignKey:PromotionID" json:"orders,omitempty"`
}

func (Promotion) TableName() string {
	return "promotions"
}

func (p *Promotion) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

// ==================== PROMOTION DTOs ====================

type CreatePromotionDTO struct {
	Code              string        `json:"code" binding:"required"`
	Type              PromotionType `json:"type" binding:"required"`
	Description       *string       `json:"description" binding:"omitempty"`
	DiscountPercent   *float64      `json:"discountPercent" binding:"omitempty,min=0"`
	DiscountAmount    *float64      `json:"discountAmount" binding:"omitempty,min=0"`
	MinOrderValue     *float64      `json:"minOrderValue" binding:"omitempty,min=0"`
	MaxDiscountAmount *float64      `json:"maxDiscountAmount" binding:"omitempty,min=0"`
	Image             *string       `json:"image" binding:"omitempty"`
	StartDate         *time.Time    `json:"startDate" binding:"omitempty"`
	EndDate           *time.Time    `json:"endDate" binding:"omitempty"`
	MaxUsage          *int          `json:"maxUsage" binding:"omitempty,min=1"`
}

func (dto *CreatePromotionDTO) ToPromotion() *Promotion {
	p := &Promotion{
		Code: dto.Code,
		Type: dto.Type,
	}
	if dto.Description != nil {
		p.Description = *dto.Description
	}
	if dto.DiscountPercent != nil {
		p.DiscountPercent = dto.DiscountPercent
	}
	if dto.DiscountAmount != nil {
		p.DiscountAmount = dto.DiscountAmount
	}
	if dto.MinOrderValue != nil {
		p.MinOrderValue = dto.MinOrderValue
	}
	if dto.MaxDiscountAmount != nil {
		p.MaxDiscountAmount = dto.MaxDiscountAmount
	}
	if dto.Image != nil {
		p.Image = *dto.Image
	}
	if dto.StartDate != nil {
		p.StartDate = dto.StartDate
	}
	if dto.EndDate != nil {
		p.EndDate = dto.EndDate
	}
	if dto.MaxUsage != nil {
		p.MaxUsage = dto.MaxUsage
	}
	return p
}

type UpdatePromotionDTO struct {
	Description       *string        `json:"description" binding:"omitempty"`
	Type              *PromotionType `json:"type" binding:"omitempty"`
	DiscountPercent   *float64       `json:"discountPercent" binding:"omitempty,min=0"`
	DiscountAmount    *float64       `json:"discountAmount" binding:"omitempty,min=0"`
	MinOrderValue     *float64       `json:"minOrderValue" binding:"omitempty,min=0"`
	MaxDiscountAmount *float64       `json:"maxDiscountAmount" binding:"omitempty,min=0"`
	Image             *string        `json:"image" binding:"omitempty"`
	Code              *string        `json:"code" binding:"omitempty"`
	StartDate         *time.Time     `json:"startDate" binding:"omitempty"`
	EndDate           *time.Time     `json:"endDate" binding:"omitempty"`
	MaxUsage          *int           `json:"maxUsage" binding:"omitempty,min=1"`
}

func (dto *UpdatePromotionDTO) ApplyToPromotion(p *Promotion) {
	if dto.Description != nil {
		p.Description = *dto.Description
	}
	if dto.Type != nil {
		p.Type = *dto.Type
	}
	if dto.DiscountPercent != nil {
		p.DiscountPercent = dto.DiscountPercent
	}
	if dto.DiscountAmount != nil {
		p.DiscountAmount = dto.DiscountAmount
	}
	if dto.MinOrderValue != nil {
		p.MinOrderValue = dto.MinOrderValue
	}
	if dto.MaxDiscountAmount != nil {
		p.MaxDiscountAmount = dto.MaxDiscountAmount
	}
	if dto.Image != nil {
		p.Image = *dto.Image
	}
	if dto.Code != nil {
		p.Code = *dto.Code
	}
	if dto.StartDate != nil {
		p.StartDate = dto.StartDate
	}
	if dto.EndDate != nil {
		p.EndDate = dto.EndDate
	}
	if dto.MaxUsage != nil {
		p.MaxUsage = dto.MaxUsage
	}
}

type PromotionResponse struct {
	ID                string        `json:"id"`
	Code              string        `json:"code"`
	Type              PromotionType `json:"type"`
	Description       string        `json:"description,omitempty"`
	DiscountPercent   *float64      `json:"discountPercent,omitempty"`
	DiscountAmount    *float64      `json:"discountAmount,omitempty"`
	MinOrderValue     *float64      `json:"minOrderValue,omitempty"`
	MaxDiscountAmount *float64      `json:"maxDiscountAmount,omitempty"`
	Image             string        `json:"image,omitempty"`
	StartDate         *time.Time    `json:"startDate,omitempty"`
	EndDate           *time.Time    `json:"endDate,omitempty"`
	NumberOfUsed      int           `json:"numberOfUsed"`
	MaxUsage          *int          `json:"maxUsage,omitempty"`
}

func (p *Promotion) ToResponse() PromotionResponse {
	return PromotionResponse{
		ID:                p.ID,
		Code:              p.Code,
		Type:              p.Type,
		Description:       p.Description,
		DiscountPercent:   p.DiscountPercent,
		DiscountAmount:    p.DiscountAmount,
		MinOrderValue:     p.MinOrderValue,
		MaxDiscountAmount: p.MaxDiscountAmount,
		Image:             p.Image,
		StartDate:         p.StartDate,
		EndDate:           p.EndDate,
		NumberOfUsed:      p.NumberOfUsed,
		MaxUsage:          p.MaxUsage,
	}
}
