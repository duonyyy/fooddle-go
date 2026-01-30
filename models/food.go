package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== FOOD ENTITY ====================

// Food model - chuyển từ food.entity.ts
type Food struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// Basic Info
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Image       string `json:"image,omitempty"`
	ImageUrls   string `gorm:"column:image_urls;type:text" json:"imageUrls,omitempty"` // comma separated
	Status      string `json:"status,omitempty"`
	Tag         string `json:"tag,omitempty"`

	// Pricing
	Price           float64 `gorm:"type:decimal(10,2)" json:"price,omitempty"`
	DiscountPercent float64 `gorm:"column:discount_percent;type:decimal(5,2)" json:"discountPercent,omitempty"`

	// Stats
	Rating          float64 `gorm:"type:decimal(3,2)" json:"rating,omitempty"`
	SoldCount       int     `gorm:"column:sold_count;default:0" json:"soldCount"`
	PurchasedNumber int     `gorm:"column:purchased_number;default:0" json:"purchasedNumber"`

	// Time
	PreparationTime int `gorm:"column:preparation_time" json:"preparationTime,omitempty"` // minutes

	// Timestamps
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`

	// ========== Foreign Keys ==========
	CategoryID   *string `gorm:"column:category_id;type:uuid" json:"categoryId,omitempty"`
	RestaurantID *string `gorm:"column:restaurant_id;type:uuid" json:"restaurantId,omitempty"`

	// ========== Relations ==========
	Category     *Category     `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Restaurant   *Restaurant   `gorm:"foreignKey:RestaurantID" json:"restaurant,omitempty"`
	OrderDetails []OrderDetail `gorm:"foreignKey:FoodID" json:"orderDetails,omitempty"`
	Reviews      []Review      `gorm:"foreignKey:FoodID" json:"reviews,omitempty"`
	Toppings     []Topping     `gorm:"foreignKey:FoodID" json:"toppings,omitempty"`
}

func (Food) TableName() string {
	return "foods"
}

func (f *Food) BeforeCreate(tx *gorm.DB) error {
	if f.ID == "" {
		f.ID = uuid.New().String()
	}
	return nil
}

// Helper to get image URLs as slice
func (f *Food) GetImageUrls() []string {
	if f.ImageUrls == "" {
		return []string{}
	}
	return strings.Split(f.ImageUrls, ",")
}

// Helper to set image URLs from slice
func (f *Food) SetImageUrls(urls []string) {
	f.ImageUrls = strings.Join(urls, ",")
}

// ==================== CREATE FOOD DTO ====================
// Tương đương create-food.dto.ts

type CreateFoodDTO struct {
	// Required
	Name         string `json:"name" binding:"required"`
	Price        string `json:"price" binding:"required"` // NumberString như NestJS
	RestaurantID string `json:"restaurantId" binding:"required"`

	// Optional
	Description     *string  `json:"description" binding:"omitempty"`
	Image           *string  `json:"image" binding:"omitempty"`
	ImageUrls       []string `json:"imageUrls" binding:"omitempty"`
	DiscountPercent *string  `json:"discountPercent" binding:"omitempty"`
	Status          *string  `json:"status" binding:"omitempty"`
	PurchasedNumber *string  `json:"purchasedNumber" binding:"omitempty"`
	CategoryID      *string  `json:"categoryId" binding:"omitempty"`
	PreparationTime *string  `json:"preparationTime" binding:"omitempty"`
	Tag             *string  `json:"tag" binding:"omitempty"`

	// Nested toppings
	Toppings []CreateToppingDTO `json:"toppings" binding:"omitempty,dive"`
}

func (dto *CreateFoodDTO) ToFood() *Food {
	// Parse price
	var price float64
	_, _ = fmt.Sscanf(dto.Price, "%f", &price)

	f := &Food{
		Name:         dto.Name,
		Price:        price,
		RestaurantID: &dto.RestaurantID,
	}

	if dto.Description != nil {
		f.Description = *dto.Description
	}
	if dto.Image != nil {
		f.Image = *dto.Image
	}
	if dto.ImageUrls != nil {
		f.SetImageUrls(dto.ImageUrls)
	}
	if dto.DiscountPercent != nil {
		var discount float64
		_, _ = fmt.Sscanf(*dto.DiscountPercent, "%f", &discount)
		f.DiscountPercent = discount
	}
	if dto.Status != nil {
		f.Status = *dto.Status
	}
	if dto.PurchasedNumber != nil {
		var num int
		_, _ = fmt.Sscanf(*dto.PurchasedNumber, "%d", &num)
		f.PurchasedNumber = num
	}
	if dto.CategoryID != nil {
		f.CategoryID = dto.CategoryID
	}
	if dto.PreparationTime != nil {
		var time int
		_, _ = fmt.Sscanf(*dto.PreparationTime, "%d", &time)
		f.PreparationTime = time
	}
	if dto.Tag != nil {
		f.Tag = *dto.Tag
	}

	// Convert toppings
	if dto.Toppings != nil {
		for _, toppingDto := range dto.Toppings {
			f.Toppings = append(f.Toppings, *toppingDto.ToTopping())
		}
	}

	return f
}

// ==================== UPDATE FOOD DTO ====================
// Tương đương update-food.dto.ts (PartialType)

type UpdateFoodDTO struct {
	Name            *string  `json:"name" binding:"omitempty"`
	Price           *string  `json:"price" binding:"omitempty"`
	Description     *string  `json:"description" binding:"omitempty"`
	Image           *string  `json:"image" binding:"omitempty"`
	ImageUrls       []string `json:"imageUrls" binding:"omitempty"`
	DiscountPercent *string  `json:"discountPercent" binding:"omitempty"`
	Status          *string  `json:"status" binding:"omitempty"`
	CategoryID      *string  `json:"categoryId" binding:"omitempty"`
	PreparationTime *string  `json:"preparationTime" binding:"omitempty"`
	Tag             *string  `json:"tag" binding:"omitempty"`
	RestaurantID    *string  `json:"restaurantId" binding:"omitempty"`

	// Nested toppings for update
	Toppings []CreateToppingDTO `json:"toppings" binding:"omitempty,dive"`
}

func (dto *UpdateFoodDTO) ApplyToFood(f *Food) {
	if dto.Name != nil {
		f.Name = *dto.Name
	}
	if dto.Price != nil {
		var price float64
		_, _ = fmt.Sscanf(*dto.Price, "%f", &price)
		f.Price = price
	}
	if dto.Description != nil {
		f.Description = *dto.Description
	}
	if dto.Image != nil {
		f.Image = *dto.Image
	}
	if dto.ImageUrls != nil {
		f.SetImageUrls(dto.ImageUrls)
	}
	if dto.DiscountPercent != nil {
		var discount float64
		_, _ = fmt.Sscanf(*dto.DiscountPercent, "%f", &discount)
		f.DiscountPercent = discount
	}
	if dto.Status != nil {
		f.Status = *dto.Status
	}
	if dto.CategoryID != nil {
		f.CategoryID = dto.CategoryID
	}
	if dto.PreparationTime != nil {
		var time int
		_, _ = fmt.Sscanf(*dto.PreparationTime, "%d", &time)
		f.PreparationTime = time
	}
	if dto.Tag != nil {
		f.Tag = *dto.Tag
	}
	if dto.RestaurantID != nil {
		f.RestaurantID = dto.RestaurantID
	}
}

// ==================== FOOD RESPONSE DTO ====================

type FoodResponse struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Description     string              `json:"description,omitempty"`
	Image           string              `json:"image,omitempty"`
	ImageUrls       []string            `json:"imageUrls,omitempty"`
	Price           float64             `json:"price"`
	DiscountPercent float64             `json:"discountPercent,omitempty"`
	Rating          float64             `json:"rating"`
	SoldCount       int                 `json:"soldCount"`
	Status          string              `json:"status,omitempty"`
	Tag             string              `json:"tag,omitempty"`
	PreparationTime int                 `json:"preparationTime,omitempty"`
	CreatedAt       time.Time           `json:"createdAt"`
	Category        *Category           `json:"category,omitempty"`
	Restaurant      *RestaurantResponse `json:"restaurant,omitempty"`
	Toppings        []ToppingResponse   `json:"toppings,omitempty"`

	// Computed fields
	Distance     *float64 `json:"distance,omitempty"`
	DeliveryTime *int     `json:"deliveryTime,omitempty"`
}

func (f *Food) ToResponse() FoodResponse {
	resp := FoodResponse{
		ID:              f.ID,
		Name:            f.Name,
		Description:     f.Description,
		Image:           f.Image,
		ImageUrls:       f.GetImageUrls(),
		Price:           f.Price,
		DiscountPercent: f.DiscountPercent,
		Rating:          f.Rating,
		SoldCount:       f.SoldCount,
		Status:          f.Status,
		Tag:             f.Tag,
		PreparationTime: f.PreparationTime,
		CreatedAt:       f.CreatedAt,
		Category:        f.Category,
	}

	if f.Restaurant != nil {
		r := f.Restaurant.ToResponse()
		resp.Restaurant = &r
	}

	// Convert toppings
	for _, t := range f.Toppings {
		resp.Toppings = append(resp.Toppings, t.ToResponse())
	}

	return resp
}
