package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== PERMISSION ENTITY ====================

// Permission model - chuyển từ permission.entity.ts
type Permission struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// Permission name
	Name string `gorm:"type:varchar(255)" json:"name,omitempty"`

	// Description of the permission
	Description string `gorm:"type:text" json:"description,omitempty"`

	// Whether this permission is active
	IsActive bool `gorm:"column:is_active;default:true" json:"isActive"`

	// Timestamps
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`

	// Relations - Many-to-Many with Role
	Roles []Role `gorm:"many2many:role_permissions;joinForeignKey:permission_id;joinReferences:role_id" json:"roles,omitempty"`
}

// TableName specifies custom table name
func (Permission) TableName() string {
	return "permissions"
}

// BeforeCreate hook - generate UUID if not provided
func (p *Permission) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

// ==================== PERMISSION DTOs ====================

type CreatePermissionDTO struct {
	Name        string `json:"name" binding:"required,max=255"`
	Description string `json:"description" binding:"omitempty"`
	IsActive    *bool  `json:"isActive" binding:"omitempty"`
}

func (dto *CreatePermissionDTO) ToPermission() *Permission {
	isActive := true
	if dto.IsActive != nil {
		isActive = *dto.IsActive
	}
	return &Permission{
		Name:        dto.Name,
		Description: dto.Description,
		IsActive:    isActive,
	}
}

type UpdatePermissionDTO struct {
	Name        *string `json:"name" binding:"omitempty,max=255"`
	Description *string `json:"description" binding:"omitempty"`
	IsActive    *bool   `json:"isActive" binding:"omitempty"`
}

func (dto *UpdatePermissionDTO) ApplyToPermission(p *Permission) {
	if dto.Name != nil {
		p.Name = *dto.Name
	}
	if dto.Description != nil {
		p.Description = *dto.Description
	}
	if dto.IsActive != nil {
		p.IsActive = *dto.IsActive
	}
}

type PermissionResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	IsActive    bool      `json:"isActive"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (p *Permission) ToResponse() PermissionResponse {
	return PermissionResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		IsActive:    p.IsActive,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
