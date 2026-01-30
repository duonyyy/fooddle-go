package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

// AuthProvider enum - tương đương TypeScript enum
type AuthProvider string

const (
	AuthProviderEmail    AuthProvider = "email"
	AuthProviderGoogle   AuthProvider = "google"
	AuthProviderFacebook AuthProvider = "facebook"
)

// ==================== USER ENTITY ====================

// User model 
type User struct {
	// Primary key - varchar(28) như Firebase UID
	ID string `gorm:"type:varchar(28);primaryKey;unique;not null" json:"id"`

	// ========== Basic Authentication ==========
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"-"` // json:"-" không trả về password
	Email    string `gorm:"unique" json:"email,omitempty"`

	// ========== Profile Info ==========
	Name     string    `json:"name,omitempty"`
	Phone    string    `gorm:"unique" json:"phone,omitempty"`
	Avatar   string    `json:"avatar,omitempty"`
	Birthday time.Time `gorm:"not null" json:"birthday"`
	IsActive bool      `gorm:"column:is_active;default:true" json:"isActive"`

	// ========== Timestamps ==========
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"createdAt"`
	LastLoginAt  *time.Time `json:"lastLoginAt,omitempty"`
	LastActiveAt *time.Time `json:"lastActiveAt,omitempty"`

	// ========== OAuth Authentication ==========
	AuthProvider AuthProvider `gorm:"type:varchar(20);default:'email'" json:"authProvider"`
	GoogleID     *string      `gorm:"column:google_id" json:"googleId,omitempty"`

	// ========== Password Reset (không expose) ==========
	ResetPasswordToken   *string    `gorm:"column:reset_password_token" json:"-"`
	ResetPasswordExpires *time.Time `gorm:"column:reset_password_expires" json:"-"`

	// ========== Foreign Keys ==========
	RoleID *string `gorm:"column:role_id;type:uuid" json:"roleId,omitempty"`

	// ========== Relations ==========
	Role                   *Role                   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Addresses              []Address               `gorm:"foreignKey:UserID" json:"addresses,omitempty"`
	ShipperCertificateInfo *ShipperCertificateInfo `gorm:"foreignKey:UserID" json:"shipperCertificateInfo,omitempty"`
	Checkouts              []Checkout              `gorm:"foreignKey:UserID" json:"checkouts,omitempty"`
	Orders                 []Order                 `gorm:"foreignKey:UserID" json:"orders,omitempty"`
	Restaurants            []Restaurant            `gorm:"foreignKey:OwnerID" json:"restaurants,omitempty"`

	// Chat relations (không expose trong JSON)
	ConversationsAsParticipant1 []Conversation `gorm:"foreignKey:Participant1ID" json:"-"`
	ConversationsAsParticipant2 []Conversation `gorm:"foreignKey:Participant2ID" json:"-"`
	SentMessages                []Message      `gorm:"foreignKey:SenderID" json:"-"`

	// ========== Shipper: Delivery Stats ==========
	CompletedDeliveries int `gorm:"default:0" json:"completedDeliveries"`
	FailedDeliveries    int `gorm:"default:0" json:"failedDeliveries"`
	ActiveDeliveries    int `gorm:"default:0" json:"activeDeliveries"`
	RejectedOrders      int `gorm:"default:0" json:"rejectedOrders"`

	// ========== Shipper: Rating ==========
	AverageRating float64 `gorm:"type:float;default:5.0" json:"averageRating"`
	TotalRatings  int     `gorm:"default:0" json:"totalRatings"`

	// ========== Shipper: Time Metrics ==========
	AverageDeliveryTime float64 `gorm:"type:float;default:0" json:"averageDeliveryTime"` // minutes
	ResponseTimeMinutes float64 `gorm:"type:float;default:0" json:"responseTimeMinutes"`
	OnTimeDeliveries    int     `gorm:"default:0" json:"onTimeDeliveries"`
	LateDeliveries      int     `gorm:"default:0" json:"lateDeliveries"`

	// ========== Shipper: Earnings (Thu nhập) ==========
	TotalEarnings   float64 `gorm:"type:float;default:0" json:"totalEarnings"`
	MonthlyEarnings float64 `gorm:"type:float;default:0" json:"monthlyEarnings"`
	WeeklyEarnings  float64 `gorm:"type:float;default:0" json:"weeklyEarnings"`
	DailyEarnings   float64 `gorm:"type:float;default:0" json:"dailyEarnings"`
}

// TableName specifies custom table name
func (User) TableName() string {
	return "users"
}

// BeforeCreate hook - generate ID if not provided
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()[:28]
	}
	return nil
}

// ==================== CREATE USER DTO ====================


type CreateUserDTO struct {
	// Required fields
	Username string    `json:"username" binding:"required"`
	Password string    `json:"password" binding:"omitempty"` // Optional vì có OAuth
	Birthday time.Time `json:"birthday" binding:"required"`
	RoleID   string    `json:"role" binding:"required,uuid"`

	// Optional fields
	Email        *string      `json:"email" binding:"omitempty,email"`
	Name         *string      `json:"name" binding:"omitempty"`
	Phone        *string      `json:"phone" binding:"omitempty"`
	Avatar       *string      `json:"avatar" binding:"omitempty"`
	IsActive     *bool        `json:"isActive" binding:"omitempty"`
	AuthProvider AuthProvider `json:"authProvider" binding:"omitempty"`
	GoogleID     *string      `json:"googleId" binding:"omitempty"`
}

// ToUser converts DTO to User entity
func (dto *CreateUserDTO) ToUser() *User {
	user := &User{
		Username:     dto.Username,
		Password:     dto.Password,
		Birthday:     dto.Birthday,
		RoleID:       &dto.RoleID,
		AuthProvider: AuthProviderEmail,
		IsActive:     true,
	}

	if dto.Email != nil {
		user.Email = *dto.Email
	}
	if dto.Name != nil {
		user.Name = *dto.Name
	}
	if dto.Phone != nil {
		user.Phone = *dto.Phone
	}
	if dto.Avatar != nil {
		user.Avatar = *dto.Avatar
	}
	if dto.IsActive != nil {
		user.IsActive = *dto.IsActive
	}
	if dto.AuthProvider != "" {
		user.AuthProvider = dto.AuthProvider
	}
	if dto.GoogleID != nil {
		user.GoogleID = dto.GoogleID
	}

	return user
}

// ==================== UPDATE USER DTO ====================
// Tương đương update-users.dto.ts (PartialType của CreateUserDTO)

type UpdateUserDTO struct {
	Username     *string       `json:"username" binding:"omitempty"`
	Password     *string       `json:"password" binding:"omitempty"`
	Email        *string       `json:"email" binding:"omitempty,email"`
	Name         *string       `json:"name" binding:"omitempty"`
	Phone        *string       `json:"phone" binding:"omitempty"`
	Avatar       *string       `json:"avatar" binding:"omitempty"`
	Birthday     *time.Time    `json:"birthday" binding:"omitempty"`
	IsActive     *bool         `json:"isActive" binding:"omitempty"`
	RoleID       *string       `json:"role" binding:"omitempty,uuid"`
	AuthProvider *AuthProvider `json:"authProvider" binding:"omitempty"`
	GoogleID     *string       `json:"googleId" binding:"omitempty"`

	// Nested addresses (như UpdateUserDto trong NestJS)
	Addresses []CreateAddressDTO `json:"addresses" binding:"omitempty,dive"`
}

// ApplyToUser applies DTO changes to existing User
func (dto *UpdateUserDTO) ApplyToUser(user *User) {
	if dto.Username != nil {
		user.Username = *dto.Username
	}
	if dto.Password != nil {
		user.Password = *dto.Password
	}
	if dto.Email != nil {
		user.Email = *dto.Email
	}
	if dto.Name != nil {
		user.Name = *dto.Name
	}
	if dto.Phone != nil {
		user.Phone = *dto.Phone
	}
	if dto.Avatar != nil {
		user.Avatar = *dto.Avatar
	}
	if dto.Birthday != nil {
		user.Birthday = *dto.Birthday
	}
	if dto.IsActive != nil {
		user.IsActive = *dto.IsActive
	}
	if dto.RoleID != nil {
		user.RoleID = dto.RoleID
	}
	if dto.AuthProvider != nil {
		user.AuthProvider = *dto.AuthProvider
	}
	if dto.GoogleID != nil {
		user.GoogleID = dto.GoogleID
	}
}

// ==================== USER RESPONSE DTO ====================
// Safe response - không chứa password và sensitive data

type UserResponse struct {
	ID           string       `json:"id"`
	Username     string       `json:"username"`
	Email        string       `json:"email,omitempty"`
	Name         string       `json:"name,omitempty"`
	Phone        string       `json:"phone,omitempty"`
	Avatar       string       `json:"avatar,omitempty"`
	Birthday     time.Time    `json:"birthday"`
	IsActive     bool         `json:"isActive"`
	CreatedAt    time.Time    `json:"createdAt"`
	AuthProvider AuthProvider `json:"authProvider"`

	// Relations
	Role      *Role     `json:"role,omitempty"`
	Addresses []Address `json:"addresses,omitempty"`

	// Shipper stats (optional)
	CompletedDeliveries int     `json:"completedDeliveries,omitempty"`
	AverageRating       float64 `json:"averageRating,omitempty"`
}

// ToResponse converts User to safe API response
func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:                  u.ID,
		Username:            u.Username,
		Email:               u.Email,
		Name:                u.Name,
		Phone:               u.Phone,
		Avatar:              u.Avatar,
		Birthday:            u.Birthday,
		IsActive:            u.IsActive,
		CreatedAt:           u.CreatedAt,
		AuthProvider:        u.AuthProvider,
		Role:                u.Role,
		Addresses:           u.Addresses,
		CompletedDeliveries: u.CompletedDeliveries,
		AverageRating:       u.AverageRating,
	}
}

// ==================== ADDRESS DTO (for nested create) ====================

// type CreateAddressDTO struct {
// 	Street    string   `json:"street" binding:"required"`
// 	Ward      string   `json:"ward" binding:"required"`
// 	District  string   `json:"district" binding:"required"`
// 	City      string   `json:"city" binding:"required"`
// 	Latitude  *float64 `json:"latitude" binding:"omitempty"`
// 	Longitude *float64 `json:"longitude" binding:"omitempty"`
// }
