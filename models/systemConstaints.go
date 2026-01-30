package models

import (
	"time"
)

// ==================== SYSTEM CONSTRAINT ENTITY ====================
// Note: This table usually has only one row

type SystemConstraint struct {
	ID uint `gorm:"primaryKey" json:"id"`

	MinCompletionRate   float64 `gorm:"type:float;default:0.7" json:"minCompletionRate"`
	MinTotalOrders      int     `gorm:"type:int;default:10" json:"minTotalOrders"`
	MaxActiveDeliveries int     `gorm:"type:int;default:3" json:"maxActiveDeliveries"`
	MaxDeliveryDistance float64 `gorm:"type:float;default:30" json:"maxDeliveryDistance"`
	MinShipperRating    float64 `gorm:"type:float;default:3.5" json:"minShipperRating"`
	MaxDeliveryTimeMin  int     `gorm:"type:int;default:45" json:"maxDeliveryTimeMin"`

	// Shipping fee tiers
	BaseDistanceKm   float64 `gorm:"type:float;default:5" json:"baseDistanceKm"`
	BaseShippingFee  int     `gorm:"type:int;default:15000" json:"baseShippingFee"`
	Tier2DistanceKm  float64 `gorm:"type:float;default:10" json:"tier2DistanceKm"`
	Tier2ShippingFee int     `gorm:"type:int;default:25000" json:"tier2ShippingFee"`
	Tier3ShippingFee int     `gorm:"type:int;default:35000" json:"tier3ShippingFee"`

	// Timestamps
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (SystemConstraint) TableName() string {
	return "system_constraints"
}

// DTOs for updating system constraints (admin only usually)
type UpdateSystemConstraintDTO struct {
	MinCompletionRate   *float64 `json:"minCompletionRate" binding:"omitempty"`
	MinTotalOrders      *int     `json:"minTotalOrders" binding:"omitempty"`
	MaxActiveDeliveries *int     `json:"maxActiveDeliveries" binding:"omitempty"`
	MaxDeliveryDistance *float64 `json:"maxDeliveryDistance" binding:"omitempty"`
	MinShipperRating    *float64 `json:"minShipperRating" binding:"omitempty"`
	MaxDeliveryTimeMin  *int     `json:"maxDeliveryTimeMin" binding:"omitempty"`
	BaseDistanceKm      *float64 `json:"baseDistanceKm" binding:"omitempty"`
	BaseShippingFee     *int     `json:"baseShippingFee" binding:"omitempty"`
	Tier2DistanceKm     *float64 `json:"tier2DistanceKm" binding:"omitempty"`
	Tier2ShippingFee    *int     `json:"tier2ShippingFee" binding:"omitempty"`
	Tier3ShippingFee    *int     `json:"tier3ShippingFee" binding:"omitempty"`
}

func (dto *UpdateSystemConstraintDTO) ApplyToConstraint(sc *SystemConstraint) {
	if dto.MinCompletionRate != nil {
		sc.MinCompletionRate = *dto.MinCompletionRate
	}
	if dto.MinTotalOrders != nil {
		sc.MinTotalOrders = *dto.MinTotalOrders
	}
	if dto.MaxActiveDeliveries != nil {
		sc.MaxActiveDeliveries = *dto.MaxActiveDeliveries
	}
	if dto.MaxDeliveryDistance != nil {
		sc.MaxDeliveryDistance = *dto.MaxDeliveryDistance
	}
	if dto.MinShipperRating != nil {
		sc.MinShipperRating = *dto.MinShipperRating
	}
	if dto.MaxDeliveryTimeMin != nil {
		sc.MaxDeliveryTimeMin = *dto.MaxDeliveryTimeMin
	}
	if dto.BaseDistanceKm != nil {
		sc.BaseDistanceKm = *dto.BaseDistanceKm
	}
	if dto.BaseShippingFee != nil {
		sc.BaseShippingFee = *dto.BaseShippingFee
	}
	if dto.Tier2DistanceKm != nil {
		sc.Tier2DistanceKm = *dto.Tier2DistanceKm
	}
	if dto.Tier2ShippingFee != nil {
		sc.Tier2ShippingFee = *dto.Tier2ShippingFee
	}
	if dto.Tier3ShippingFee != nil {
		sc.Tier3ShippingFee = *dto.Tier3ShippingFee
	}
}
