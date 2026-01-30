package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

type ReviewType string

const (
	ReviewTypeFood    ReviewType = "food"
	ReviewTypeShipper ReviewType = "shipper"
)

// ==================== REVIEW ENTITY ====================

type Review struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	Image   string     `json:"image,omitempty"`
	Comment string     `gorm:"type:text" json:"comment,omitempty"`
	Rating  float64    `json:"rating"`
	Type    ReviewType `gorm:"type:varchar(20)" json:"type"`

	// Timestamps
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`

	// Foreign Keys
	UserID    *string `gorm:"column:user_id;type:varchar(28)" json:"userId,omitempty"`
	FoodID    *string `gorm:"column:food_id;type:uuid" json:"foodId,omitempty"`
	ShipperID *string `gorm:"column:shipper_id;type:varchar(28)" json:"shipperId,omitempty"`

	// Relations
	User    *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Food    *Food `gorm:"foreignKey:FoodID" json:"food,omitempty"`
	Shipper *User `gorm:"foreignKey:ShipperID" json:"shipper,omitempty"` // Shipper is also a User
}

func (Review) TableName() string {
	return "reviews"
}

func (r *Review) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

// ==================== REVIEW DTOs ====================

// CreateFoodReviewDTO
type CreateFoodReviewDTO struct {
	FoodID  string  `json:"foodId" binding:"required,uuid"`
	Comment string  `json:"comment" binding:"required"`
	Image   *string `json:"image" binding:"omitempty"`
	Rating  float64 `json:"rating" binding:"required"`
}

func (dto *CreateFoodReviewDTO) ToReview(userID string) *Review {
	r := &Review{
		FoodID:  &dto.FoodID,
		Comment: dto.Comment,
		Rating:  dto.Rating,
		Type:    ReviewTypeFood,
		UserID:  &userID,
	}
	if dto.Image != nil {
		r.Image = *dto.Image
	}
	return r
}

// CreateShipperReviewDTO
type CreateShipperReviewDTO struct {
	ShipperID string  `json:"shipperId" binding:"required"`
	Comment   string  `json:"comment" binding:"required"`
	Rating    float64 `json:"rating" binding:"required"`
}

func (dto *CreateShipperReviewDTO) ToReview(userID string) *Review {
	return &Review{
		ShipperID: &dto.ShipperID,
		Comment:   dto.Comment,
		Rating:    dto.Rating,
		Type:      ReviewTypeShipper,
		UserID:    &userID,
	}
}

// UpdateReviewDTO
type UpdateReviewDTO struct {
	Comment *string  `json:"comment" binding:"omitempty"`
	Rating  *float64 `json:"rating" binding:"omitempty"`
}

func (dto *UpdateReviewDTO) ApplyToReview(r *Review) {
	if dto.Comment != nil {
		r.Comment = *dto.Comment
	}
	if dto.Rating != nil {
		r.Rating = *dto.Rating
	}
}

// ReviewResponse
type ReviewResponse struct {
	ID        string        `json:"id"`
	Image     string        `json:"image,omitempty"`
	Comment   string        `json:"comment,omitempty"`
	Rating    float64       `json:"rating"`
	Type      ReviewType    `json:"type"`
	CreatedAt time.Time     `json:"createdAt"`
	User      *UserResponse `json:"user,omitempty"`
}

func (r *Review) ToResponse() ReviewResponse {
	resp := ReviewResponse{
		ID:        r.ID,
		Image:     r.Image,
		Comment:   r.Comment,
		Rating:    r.Rating,
		Type:      r.Type,
		CreatedAt: r.CreatedAt,
	}
	if r.User != nil {
		u := r.User.ToResponse()
		resp.User = &u
	}
	return resp
}
