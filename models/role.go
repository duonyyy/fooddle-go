package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

// DefaultRole enum - tương đương TypeScript enum
type DefaultRole string

const (
	RoleSuperAdmin    DefaultRole = "super_admin"
	RoleAdministrator DefaultRole = "administrator"
	RoleUser          DefaultRole = "user"
	RoleShopOwner     DefaultRole = "shop_owner"
	RoleShipper       DefaultRole = "shipper"
)

// ==================== ROLE ENTITY ====================

// Role model - chuyển từ role.entity.ts
type Role struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// Role name (enum)
	Name DefaultRole `gorm:"type:varchar(50);unique;default:'user'" json:"name"`

	// Display name for UI
	DisplayName string `gorm:"column:display_name;type:varchar(255)" json:"displayName,omitempty"`

	// Description of the role
	Description string `gorm:"type:text" json:"description,omitempty"`

	// System role cannot be deleted
	IsSystem bool `gorm:"column:is_system;default:false" json:"isSystem"`

	// Timestamps
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`

	// Relations
	Users       []User       `gorm:"foreignKey:RoleID" json:"users,omitempty"`
	Permissions []Permission `gorm:"many2many:role_permissions;joinForeignKey:role_id;joinReferences:permission_id" json:"permissions,omitempty"`
}

// TableName specifies custom table name
func (Role) TableName() string {
	return "roles"
}

// BeforeCreate hook - generate UUID if not provided
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

// ==================== CREATE ROLE DTO ====================
// Tương đương create-role.dto.ts

type CreateRoleDTO struct {
	DisplayName string `json:"displayName" binding:"required"`
	Description string `json:"description" binding:"omitempty"`
}

// ToRole converts DTO to Role entity
func (dto *CreateRoleDTO) ToRole() *Role {
	return &Role{
		DisplayName: dto.DisplayName,
		Description: dto.Description,
		Name:        RoleUser, // Default role
		IsSystem:    false,
	}
}

// ==================== UPDATE ROLE DTO ====================
// Tương đương update-role.dto.ts

type UpdateRoleDTO struct {
	DisplayName *string `json:"displayName" binding:"omitempty,max=255"`
	Description *string `json:"description" binding:"omitempty"`
}

// ApplyToRole applies DTO changes to existing Role
func (dto *UpdateRoleDTO) ApplyToRole(role *Role) {
	if dto.DisplayName != nil {
		role.DisplayName = *dto.DisplayName
	}
	if dto.Description != nil {
		role.Description = *dto.Description
	}
}

// ==================== ROLE DETAILS DTO ====================
// Tương đương role-details.dto.ts

type RoleDetailsDTO struct {
	ID          string       `json:"id"`
	Name        DefaultRole  `json:"name"`
	DisplayName string       `json:"displayName"`
	Description string       `json:"description,omitempty"`
	IsSystem    bool         `json:"isSystem"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
	Permissions []Permission `json:"permissions,omitempty"`
	UserCount   int          `json:"userCount"`
	Users       []User       `json:"users,omitempty"`
}

// ToDetailsDTO converts Role to detailed response DTO
func (r *Role) ToDetailsDTO() RoleDetailsDTO {
	return RoleDetailsDTO{
		ID:          r.ID,
		Name:        r.Name,
		DisplayName: r.DisplayName,
		Description: r.Description,
		IsSystem:    r.IsSystem,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
		Permissions: r.Permissions,
		UserCount:   len(r.Users),
		Users:       r.Users,
	}
}

// ==================== ROLE RESPONSE DTO ====================
// Simple response without users list

type RoleResponse struct {
	ID          string      `json:"id"`
	Name        DefaultRole `json:"name"`
	DisplayName string      `json:"displayName"`
	Description string      `json:"description,omitempty"`
	IsSystem    bool        `json:"isSystem"`
}

// ToResponse converts Role to simple API response
func (r *Role) ToResponse() RoleResponse {
	return RoleResponse{
		ID:          r.ID,
		Name:        r.Name,
		DisplayName: r.DisplayName,
		Description: r.Description,
		IsSystem:    r.IsSystem,
	}
}
