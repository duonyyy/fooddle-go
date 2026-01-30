package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== CATEGORY ENTITY ====================

// Category model - migrated from category.entity.ts
type Category struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	Name  string `json:"name,omitempty"`
	Image string `json:"image,omitempty"`

	// Timestamps (implied by typical Gorm application, though not explicit in base entity, useful for API)
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

	// Relations
	Foods []Food `gorm:"foreignKey:CategoryID" json:"foods,omitempty"`
}

// TableName specifies custom table name
func (Category) TableName() string {
	return "categories"
}

// BeforeCreate hook - generate UUID if not provided
func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

// ==================== CATEGORY DTOs ====================

// CreateCategoryDTO - equivalent to create-category.dto.ts
type CreateCategoryDTO struct {
	Name  string  `json:"name" binding:"required"`
	Image *string `json:"image" binding:"omitempty"`
}

func (dto *CreateCategoryDTO) ToCategory() *Category {
	c := &Category{
		Name: dto.Name,
	}
	if dto.Image != nil {
		c.Image = *dto.Image
	}
	return c
}

// UpdateCategoryDTO - equivalent to update-category.dto.ts
type UpdateCategoryDTO struct {
	Name  *string `json:"name" binding:"omitempty"`
	Image *string `json:"image" binding:"omitempty"`
}

func (dto *UpdateCategoryDTO) ApplyToCategory(c *Category) {
	if dto.Name != nil {
		c.Name = *dto.Name
	}
	if dto.Image != nil {
		c.Image = *dto.Image
	}
}

// CategoryResponse - API response DTO
type CategoryResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Image     string    `json:"image,omitempty"`
	FoodCount int       `json:"foodCount,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

func (c *Category) ToResponse() CategoryResponse {
	return CategoryResponse{
		ID:        c.ID,
		Name:      c.Name,
		Image:     c.Image,
		FoodCount: len(c.Foods),
		CreatedAt: c.CreatedAt,
	}
}
