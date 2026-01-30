package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

type ShippingStatus string

const (
	ShippingStatusPending   ShippingStatus = "PENDING"
	ShippingStatusShipping  ShippingStatus = "SHIPPING"
	ShippingStatusDelivered ShippingStatus = "DELIVERED"
	ShippingStatusCancelled ShippingStatus = "CANCELLED"
	ShippingStatusReturned  ShippingStatus = "RETURNED"
	ShippingStatusCompleted ShippingStatus = "COMPLETED"
)

// ==================== SHIPPING DETAIL ENTITY ====================

type ShippingDetail struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	Status                ShippingStatus `gorm:"type:varchar(20);default:'PENDING'" json:"status"`
	EstimatedDeliveryTime *time.Time     `json:"estimatedDeliveryTime,omitempty"`
	ActualDeliveryTime    *time.Time     `json:"actualDeliveryTime,omitempty"`
	TrackingNumber        string         `json:"trackingNumber,omitempty"`

	// Foreign Keys
	ShipperID *string `gorm:"column:shipper_id;type:varchar(28)" json:"shipperId,omitempty"`
	OrderID   *string `gorm:"column:order_id;type:uuid" json:"orderId,omitempty"`

	// Relations
	Shipper *User `gorm:"foreignKey:ShipperID" json:"shipper,omitempty"`
	// Order   *Order `gorm:"foreignKey:OrderID" json:"order,omitempty"` // Avoid circular
}

func (ShippingDetail) TableName() string {
	return "shipping_details"
}

func (sd *ShippingDetail) BeforeCreate(tx *gorm.DB) error {
	if sd.ID == "" {
		sd.ID = uuid.New().String()
	}
	return nil
}

// ==================== DTOs ====================

type CreateShippingDetailDTO struct {
	OrderID               string          `json:"orderId" binding:"required,uuid"`
	ShipperID             *string         `json:"shipperId" binding:"omitempty"`
	Status                *ShippingStatus `json:"status" binding:"omitempty"`
	EstimatedDeliveryTime *time.Time      `json:"estimatedDeliveryTime" binding:"omitempty"`
	TrackingNumber        *string         `json:"trackingNumber" binding:"omitempty"`
}

func (dto *CreateShippingDetailDTO) ToShippingDetail() *ShippingDetail {
	sd := &ShippingDetail{
		OrderID: &dto.OrderID,
	}
	if dto.ShipperID != nil {
		sd.ShipperID = dto.ShipperID
	}
	if dto.Status != nil {
		sd.Status = *dto.Status
	}
	if dto.EstimatedDeliveryTime != nil {
		sd.EstimatedDeliveryTime = dto.EstimatedDeliveryTime
	}
	if dto.TrackingNumber != nil {
		sd.TrackingNumber = *dto.TrackingNumber
	}
	return sd
}

type UpdateShippingDetailDTO struct {
	Status             *ShippingStatus `json:"status" binding:"omitempty"`
	ShipperID          *string         `json:"shipperId" binding:"omitempty"`
	ActualDeliveryTime *time.Time      `json:"actualDeliveryTime" binding:"omitempty"`
	TrackingNumber     *string         `json:"trackingNumber" binding:"omitempty"`
}

func (dto *UpdateShippingDetailDTO) ApplyToShippingDetail(sd *ShippingDetail) {
	if dto.Status != nil {
		sd.Status = *dto.Status
	}
	if dto.ShipperID != nil {
		sd.ShipperID = dto.ShipperID
	}
	if dto.ActualDeliveryTime != nil {
		sd.ActualDeliveryTime = dto.ActualDeliveryTime
	}
	if dto.TrackingNumber != nil {
		sd.TrackingNumber = *dto.TrackingNumber
	}
}

// ShippingDetailResponse - API response DTO
type ShippingDetailResponse struct {
	ID                    string         `json:"id"`
	Status                ShippingStatus `json:"status"`
	ShipperID             *string        `json:"shipperId,omitempty"`
	OrderID               *string        `json:"orderId,omitempty"`
	EstimatedDeliveryTime *time.Time     `json:"estimatedDeliveryTime,omitempty"`
	ActualDeliveryTime    *time.Time     `json:"actualDeliveryTime,omitempty"`
	TrackingNumber        string         `json:"trackingNumber,omitempty"`
	Shipper               *UserResponse  `json:"shipper,omitempty"`
}

func (sd *ShippingDetail) ToResponse() ShippingDetailResponse {
	resp := ShippingDetailResponse{
		ID:                    sd.ID,
		Status:                sd.Status,
		ShipperID:             sd.ShipperID,
		OrderID:               sd.OrderID,
		EstimatedDeliveryTime: sd.EstimatedDeliveryTime,
		ActualDeliveryTime:    sd.ActualDeliveryTime,
		TrackingNumber:        sd.TrackingNumber,
	}
	if sd.Shipper != nil {
		u := sd.Shipper.ToResponse()
		resp.Shipper = &u
	}
	return resp
}
