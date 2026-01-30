package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ADDRESS ENTITY ====================

// Address model - migrated from address.entity.ts
type Address struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// Address Components
	Street   string `gorm:"not null" json:"street"`
	Ward     string `json:"ward,omitempty"`
	District string `json:"district,omitempty"`
	City     string `gorm:"not null" json:"city"`

	// Coordinates
	Latitude  *float64 `gorm:"type:double precision" json:"latitude,omitempty"`
	Longitude *float64 `gorm:"type:double precision" json:"longitude,omitempty"`

	// Flags
	IsDefault   bool   `gorm:"column:is_default;default:false" json:"isDefault"`
	IsTemporary bool   `gorm:"column:is_temporary;default:false" json:"isTemporary"`
	Label       string `json:"label,omitempty"` // "home", "work", etc.

	// Timestamps
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`

	// ========== Foreign Keys ==========
	UserID *string `gorm:"column:user_id;type:varchar(28)" json:"userId,omitempty"`

	// ========== Relations ==========
	User        *User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Restaurants []Restaurant `gorm:"foreignKey:AddressID" json:"restaurants,omitempty"`
}

// TableName specifies custom table name
func (Address) TableName() string {
	return "addresses"
}

// BeforeCreate hook - generate UUID if not provided
func (a *Address) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

// GetFullAddress returns formatted full address string
func (a *Address) GetFullAddress() string {
	parts := []string{}
	if a.Street != "" {
		parts = append(parts, a.Street)
	}
	if a.Ward != "" {
		parts = append(parts, a.Ward)
	}
	if a.District != "" {
		parts = append(parts, a.District)
	}
	if a.City != "" {
		parts = append(parts, a.City)
	}

	result := ""
	for i, part := range parts {
		if i > 0 {
			result += ", "
		}
		result += part
	}
	return result
}

// ==================== ADDRESS DTOs ====================

// CreateAddressDTO - equivalent to create-address.dto.ts
type CreateAddressDTO struct {
	Street    string   `json:"street" binding:"required"`
	Ward      *string  `json:"ward" binding:"omitempty"`
	District  *string  `json:"district" binding:"omitempty"`
	City      string   `json:"city" binding:"required"`
	Latitude  *float64 `json:"latitude" binding:"omitempty"`
	Longitude *float64 `json:"longitude" binding:"omitempty"`
	Label     *string  `json:"label" binding:"omitempty"`
	IsDefault *bool    `json:"isDefault" binding:"omitempty"`
	UserID    *string  `json:"userId" binding:"omitempty,uuid"`
}

func (dto *CreateAddressDTO) ToAddress() *Address {
	a := &Address{
		Street: dto.Street,
		City:   dto.City,
	}
	if dto.Ward != nil {
		a.Ward = *dto.Ward
	}
	if dto.District != nil {
		a.District = *dto.District
	}
	if dto.Latitude != nil {
		a.Latitude = dto.Latitude
	}
	if dto.Longitude != nil {
		a.Longitude = dto.Longitude
	}
	if dto.Label != nil {
		a.Label = *dto.Label
	}
	if dto.IsDefault != nil {
		a.IsDefault = *dto.IsDefault
	}
	if dto.UserID != nil {
		a.UserID = dto.UserID
	}
	return a
}

// UpdateAddressDTO - equivalent to update-address.dto.ts
type UpdateAddressDTO struct {
	Street    *string  `json:"street" binding:"omitempty"`
	Ward      *string  `json:"ward" binding:"omitempty"`
	District  *string  `json:"district" binding:"omitempty"`
	City      *string  `json:"city" binding:"omitempty"`
	Latitude  *float64 `json:"latitude" binding:"omitempty"`
	Longitude *float64 `json:"longitude" binding:"omitempty"`
	Label     *string  `json:"label" binding:"omitempty"`
	IsDefault *bool    `json:"isDefault" binding:"omitempty"`
}

func (dto *UpdateAddressDTO) ApplyToAddress(a *Address) {
	if dto.Street != nil {
		a.Street = *dto.Street
	}
	if dto.Ward != nil {
		a.Ward = *dto.Ward
	}
	if dto.District != nil {
		a.District = *dto.District
	}
	if dto.City != nil {
		a.City = *dto.City
	}
	if dto.Latitude != nil {
		a.Latitude = dto.Latitude
	}
	if dto.Longitude != nil {
		a.Longitude = dto.Longitude
	}
	if dto.Label != nil {
		a.Label = *dto.Label
	}
	if dto.IsDefault != nil {
		a.IsDefault = *dto.IsDefault
	}
}

// AddressResponse - API response DTO
type AddressResponse struct {
	ID          string    `json:"id"`
	Street      string    `json:"street"`
	Ward        string    `json:"ward,omitempty"`
	District    string    `json:"district,omitempty"`
	City        string    `json:"city"`
	Latitude    *float64  `json:"latitude,omitempty"`
	Longitude   *float64  `json:"longitude,omitempty"`
	IsDefault   bool      `json:"isDefault"`
	Label       string    `json:"label,omitempty"`
	FullAddress string    `json:"fullAddress"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (a *Address) ToResponse() AddressResponse {
	return AddressResponse{
		ID:          a.ID,
		Street:      a.Street,
		Ward:        a.Ward,
		District:    a.District,
		City:        a.City,
		Latitude:    a.Latitude,
		Longitude:   a.Longitude,
		IsDefault:   a.IsDefault,
		Label:       a.Label,
		FullAddress: a.GetFullAddress(),
		CreatedAt:   a.CreatedAt,
	}
}
