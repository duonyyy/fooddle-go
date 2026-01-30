package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

// RestaurantStatus enum
type RestaurantStatus string

const (
	RestaurantStatusPending  RestaurantStatus = "pending"
	RestaurantStatusApproved RestaurantStatus = "approved"
	RestaurantStatusRejected RestaurantStatus = "rejected"
)

// ==================== RESTAURANT ENTITY ====================

// Restaurant model - chuyển từ restaurant.entity.ts
type Restaurant struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// Basic Info
	Name            string `gorm:"not null" json:"name"`
	PhoneNumber     string `gorm:"column:phone_number" json:"phoneNumber,omitempty"`
	Description     string `json:"description,omitempty"`
	Avatar          string `json:"avatar,omitempty"`
	BackgroundImage string `gorm:"column:background_image" json:"backgroundImage,omitempty"`

	// Address (as string)
	Address string `json:"address,omitempty"`

	// Location coordinates
	Latitude  *float64 `gorm:"type:float" json:"latitude,omitempty"`
	Longitude *float64 `gorm:"type:float" json:"longitude,omitempty"`

	// Operating Hours
	OpenTime  string `gorm:"column:open_time" json:"openTime,omitempty"`
	CloseTime string `gorm:"column:close_time" json:"closeTime,omitempty"`

	// License & Certificate
	LicenseCode      string `gorm:"column:license_code" json:"licenseCode,omitempty"`
	CertificateImage string `gorm:"column:certificate_image" json:"certificateImage,omitempty"`

	// Status
	Status RestaurantStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`

	// Timestamps
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

	// ========== Foreign Keys ==========
	OwnerID   *string `gorm:"column:owner_id;type:varchar(28)" json:"ownerId,omitempty"`
	AddressID *string `gorm:"column:address_id;type:uuid" json:"addressId,omitempty"`

	// ========== Relations ==========
	Owner         *User    `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	AddressEntity *Address `gorm:"foreignKey:AddressID" json:"addressEntity,omitempty"`
	Foods         []Food   `gorm:"foreignKey:RestaurantID" json:"foods,omitempty"`
	Orders        []Order  `gorm:"foreignKey:RestaurantID" json:"orders,omitempty"`
}

// TableName specifies custom table name
func (Restaurant) TableName() string {
	return "restaurants"
}

// BeforeCreate hook - generate UUID if not provided
func (r *Restaurant) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

// ==================== CREATE RESTAURANT DTO ====================
// Tương đương create-restaurant.dto.ts

type CreateRestaurantDTO struct {
	// Required
	Name    string `json:"name" binding:"required"`
	OwnerID string `json:"ownerId" binding:"required"`

	// Optional - Basic Info
	PhoneNumber     *string `json:"phoneNumber" binding:"omitempty"`
	Description     *string `json:"description" binding:"omitempty"`
	Avatar          *string `json:"avatar" binding:"omitempty"`
	BackgroundImage *string `json:"backgroundImage" binding:"omitempty"`

	// Optional - Address
	Address         *string `json:"address" binding:"omitempty"`
	AddressStreet   *string `json:"addressStreet" binding:"omitempty"`
	AddressWard     *string `json:"addressWard" binding:"omitempty"`
	AddressDistrict *string `json:"addressDistrict" binding:"omitempty"`
	AddressCity     *string `json:"addressCity" binding:"omitempty"`

	// Optional - Location
	Latitude  *string `json:"latitude" binding:"omitempty"`
	Longitude *string `json:"longitude" binding:"omitempty"`

	// Optional - Operating Hours
	OpenTime  *string `json:"openTime" binding:"omitempty"`
	CloseTime *string `json:"closeTime" binding:"omitempty"`

	// Optional - License
	LicenseCode      *string           `json:"licenseCode" binding:"omitempty"`
	CertificateImage *string           `json:"certificateImage" binding:"omitempty"`
	Status           *RestaurantStatus `json:"status" binding:"omitempty"`
}

// ToRestaurant converts DTO to Restaurant entity
func (dto *CreateRestaurantDTO) ToRestaurant() *Restaurant {
	r := &Restaurant{
		Name:    dto.Name,
		OwnerID: &dto.OwnerID,
		Status:  RestaurantStatusPending,
	}

	if dto.PhoneNumber != nil {
		r.PhoneNumber = *dto.PhoneNumber
	}
	if dto.Description != nil {
		r.Description = *dto.Description
	}
	if dto.Avatar != nil {
		r.Avatar = *dto.Avatar
	}
	if dto.BackgroundImage != nil {
		r.BackgroundImage = *dto.BackgroundImage
	}
	if dto.Address != nil {
		r.Address = *dto.Address
	}
	if dto.OpenTime != nil {
		r.OpenTime = *dto.OpenTime
	}
	if dto.CloseTime != nil {
		r.CloseTime = *dto.CloseTime
	}
	if dto.LicenseCode != nil {
		r.LicenseCode = *dto.LicenseCode
	}
	if dto.CertificateImage != nil {
		r.CertificateImage = *dto.CertificateImage
	}
	if dto.Status != nil {
		r.Status = *dto.Status
	}

	return r
}

// ==================== UPDATE RESTAURANT DTO ====================
// Tương đương update-restaurant.dto.ts (PartialType)

type UpdateRestaurantDTO struct {
	Name             *string           `json:"name" binding:"omitempty"`
	OwnerID          *string           `json:"ownerId" binding:"omitempty"`
	PhoneNumber      *string           `json:"phoneNumber" binding:"omitempty"`
	Description      *string           `json:"description" binding:"omitempty"`
	Avatar           *string           `json:"avatar" binding:"omitempty"`
	BackgroundImage  *string           `json:"backgroundImage" binding:"omitempty"`
	Address          *string           `json:"address" binding:"omitempty"`
	AddressStreet    *string           `json:"addressStreet" binding:"omitempty"`
	AddressWard      *string           `json:"addressWard" binding:"omitempty"`
	AddressDistrict  *string           `json:"addressDistrict" binding:"omitempty"`
	AddressCity      *string           `json:"addressCity" binding:"omitempty"`
	Latitude         *string           `json:"latitude" binding:"omitempty"`
	Longitude        *string           `json:"longitude" binding:"omitempty"`
	OpenTime         *string           `json:"openTime" binding:"omitempty"`
	CloseTime        *string           `json:"closeTime" binding:"omitempty"`
	LicenseCode      *string           `json:"licenseCode" binding:"omitempty"`
	CertificateImage *string           `json:"certificateImage" binding:"omitempty"`
	Status           *RestaurantStatus `json:"status" binding:"omitempty"`
}

// ApplyToRestaurant applies DTO changes to existing Restaurant
func (dto *UpdateRestaurantDTO) ApplyToRestaurant(r *Restaurant) {
	if dto.Name != nil {
		r.Name = *dto.Name
	}
	if dto.OwnerID != nil {
		r.OwnerID = dto.OwnerID
	}
	if dto.PhoneNumber != nil {
		r.PhoneNumber = *dto.PhoneNumber
	}
	if dto.Description != nil {
		r.Description = *dto.Description
	}
	if dto.Avatar != nil {
		r.Avatar = *dto.Avatar
	}
	if dto.BackgroundImage != nil {
		r.BackgroundImage = *dto.BackgroundImage
	}
	if dto.Address != nil {
		r.Address = *dto.Address
	}
	if dto.OpenTime != nil {
		r.OpenTime = *dto.OpenTime
	}
	if dto.CloseTime != nil {
		r.CloseTime = *dto.CloseTime
	}
	if dto.LicenseCode != nil {
		r.LicenseCode = *dto.LicenseCode
	}
	if dto.CertificateImage != nil {
		r.CertificateImage = *dto.CertificateImage
	}
	if dto.Status != nil {
		r.Status = *dto.Status
	}
}

// ==================== RESTAURANT RESPONSE DTO ====================

type RestaurantResponse struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	PhoneNumber     string           `json:"phoneNumber,omitempty"`
	Description     string           `json:"description,omitempty"`
	Avatar          string           `json:"avatar,omitempty"`
	BackgroundImage string           `json:"backgroundImage,omitempty"`
	Address         string           `json:"address,omitempty"`
	Latitude        *float64         `json:"latitude,omitempty"`
	Longitude       *float64         `json:"longitude,omitempty"`
	OpenTime        string           `json:"openTime,omitempty"`
	CloseTime       string           `json:"closeTime,omitempty"`
	Status          RestaurantStatus `json:"status"`
	CreatedAt       time.Time        `json:"createdAt"`
	Owner           *UserResponse    `json:"owner,omitempty"`

	// Computed fields (like in NestJS service)
	Distance     *float64 `json:"distance,omitempty"`
	DeliveryTime *int     `json:"deliveryTime,omitempty"`
}

// ToResponse converts Restaurant to API response
func (r *Restaurant) ToResponse() RestaurantResponse {
	resp := RestaurantResponse{
		ID:              r.ID,
		Name:            r.Name,
		PhoneNumber:     r.PhoneNumber,
		Description:     r.Description,
		Avatar:          r.Avatar,
		BackgroundImage: r.BackgroundImage,
		Address:         r.Address,
		Latitude:        r.Latitude,
		Longitude:       r.Longitude,
		OpenTime:        r.OpenTime,
		CloseTime:       r.CloseTime,
		Status:          r.Status,
		CreatedAt:       r.CreatedAt,
	}

	if r.Owner != nil {
		ownerResp := r.Owner.ToResponse()
		resp.Owner = &ownerResp
	}

	return resp
}
