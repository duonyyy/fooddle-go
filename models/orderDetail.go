package models

import (
	"encoding/json"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ORDER DETAIL ENTITY ====================

type OrderDetail struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	Varity       string  `json:"varity,omitempty"`
	Quantity     int     `json:"quantity"`
	Price        float64 `gorm:"type:decimal(10,2)" json:"price"`
	Note         string  `json:"note,omitempty"`
	ToppingTotal float64 `gorm:"type:decimal(10,2);default:0" json:"toppingTotal"`

	// JSON column for selected toppings
	// Structure: Array of {id: string, name: string, price: number}
	SelectedToppings json.RawMessage `gorm:"type:jsonb" json:"selectedToppings,omitempty"`

	// Foreign Keys
	OrderID *string `gorm:"column:order_id;type:uuid" json:"orderId,omitempty"`
	FoodID  *string `gorm:"column:food_id;type:uuid" json:"foodId,omitempty"`

	// Relations
	// Order *Order `gorm:"foreignKey:OrderID" json:"order,omitempty"` // Avoid circular dependency if not needed, or use pointer
	Food *Food `gorm:"foreignKey:FoodID" json:"food,omitempty"`
}

func (OrderDetail) TableName() string {
	return "order_details"
}

func (od *OrderDetail) BeforeCreate(tx *gorm.DB) error {
	if od.ID == "" {
		od.ID = uuid.New().String()
	}
	return nil
}

// ==================== DTOs ====================

// Note: CreateOrderDetailDTO is likely nested within CreateOrderDTO (in order.go)
// But we might need Response DTO here if utilized separately.

type OrderDetailResponse struct {
	ID               string        `json:"id"`
	Varity           string        `json:"varity,omitempty"`
	Quantity         int           `json:"quantity"`
	Price            float64       `json:"price"`
	Note             string        `json:"note,omitempty"`
	ToppingTotal     float64       `json:"toppingTotal"`
	SelectedToppings []interface{} `json:"selectedToppings,omitempty"`
	Food             *FoodResponse `json:"food,omitempty"`
}

func (od *OrderDetail) ToResponse() OrderDetailResponse {
	var toppings []interface{}
	if len(od.SelectedToppings) > 0 {
		_ = json.Unmarshal(od.SelectedToppings, &toppings)
	}

	resp := OrderDetailResponse{
		ID:               od.ID,
		Varity:           od.Varity,
		Quantity:         od.Quantity,
		Price:            od.Price,
		Note:             od.Note,
		ToppingTotal:     od.ToppingTotal,
		SelectedToppings: toppings,
	}
	if od.Food != nil {
		f := od.Food.ToResponse()
		resp.Food = &f
	}
	return resp
}
