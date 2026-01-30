package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

type OrderStatus string

const (
	OrderStatusPending           OrderStatus = "pending"
	OrderStatusConfirmed         OrderStatus = "confirmed"
	OrderStatusDelivering        OrderStatus = "delivering"
	OrderStatusShipperReceived   OrderStatus = "shipper_received"
	OrderStatusCompleted         OrderStatus = "completed"
	OrderStatusCanceled          OrderStatus = "canceled"
	OrderStatusProcessingPayment OrderStatus = "processing_payment"
)

type DeliveryType string

const (
	DeliveryTypeASAP      DeliveryType = "asap"
	DeliveryTypeScheduled DeliveryType = "scheduled"
)

// ==================== ORDER ENTITY ====================

type Order struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// Order Info
	Total float64 `json:"total,omitempty"`
	Note  string  `json:"note,omitempty"`
	Date  string  `json:"date,omitempty"` // Usually YYYY-MM-DD for reporting or simplified view

	// Status
	Status OrderStatus `gorm:"type:varchar(30);default:'pending'" json:"status"`

	// Payment
	PaymentMethod string `json:"paymentMethod,omitempty"`
	PaymentDate   string `json:"paymentDate,omitempty"`
	IsPaid        bool   `gorm:"default:false" json:"isPaid"`

	// Delivery
	DeliveryDistance      *float64     `gorm:"type:float" json:"deliveryDistance,omitempty"`
	EstimatedDeliveryTime *int         `gorm:"type:int" json:"estimatedDeliveryTime,omitempty"` // in minutes
	DeliveryType          DeliveryType `gorm:"default:'asap'" json:"deliveryType,omitempty"`
	RequestedDeliveryTime *string      `json:"requestedDeliveryTime,omitempty"` // ISO string
	ShippingFee           *int         `gorm:"type:int" json:"shippingFee,omitempty"`

	// Shipper Earnings
	ShipperEarnings       *int     `gorm:"type:int" json:"shipperEarnings,omitempty"`
	ShipperCommissionRate *float64 `gorm:"type:float;default:0.8" json:"shipperCommissionRate,omitempty"`

	// Timestamps
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

	// Foreign Keys
	UserID           *string `gorm:"column:user_id;type:varchar(28)" json:"userId,omitempty"`
	RestaurantID     *string `gorm:"column:restaurant_id;type:uuid" json:"restaurantId,omitempty"`
	AddressID        *string `gorm:"column:address_id;type:uuid" json:"addressId,omitempty"`
	PromotionID      *string `gorm:"column:promotion_id;type:uuid" json:"promotionId,omitempty"`
	ShippingDetailID *string `gorm:"column:shipping_detail_id;type:uuid" json:"shippingDetailId,omitempty"`

	// Relations
	User           *User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Restaurant     *Restaurant     `gorm:"foreignKey:RestaurantID" json:"restaurant,omitempty"`
	Address        *Address        `gorm:"foreignKey:AddressID" json:"address,omitempty"`
	PromotionCode  *Promotion      `gorm:"foreignKey:PromotionID" json:"promotionCode,omitempty"`
	ShippingDetail *ShippingDetail `gorm:"foreignKey:ShippingDetailID" json:"shippingDetail,omitempty"`
	OrderDetails   []OrderDetail   `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"orderDetails,omitempty"`
	Checkouts      []Checkout      `gorm:"foreignKey:OrderID" json:"checkouts,omitempty"`
}

func (Order) TableName() string {
	return "orders"
}

func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		o.ID = uuid.New().String()
	}
	// Default status if not set
	if o.Status == "" {
		o.Status = OrderStatusPending
	}
	return nil
}

// ==================== ORDER DTOs ====================

// SelectedToppingDTO - nested in CreateOrderDetailDTO
type SelectedToppingDTO struct {
	ID    string  `json:"id" binding:"required"`
	Name  string  `json:"name" binding:"required"`
	Price float64 `json:"price" binding:"required"`
}

// CreateOrderDetailDTO - nested in CreateOrderDTO
type CreateOrderDetailDTO struct {
	FoodID           string               `json:"foodId" binding:"required"`
	Quantity         int                  `json:"quantity" binding:"required"` // Changed string to int simplify
	Price            float64              `json:"price" binding:"required"`    // Changed string to float for ease
	Note             *string              `json:"note" binding:"omitempty"`
	DiscountPercent  *float64             `json:"discountPercent" binding:"omitempty"`
	SelectedToppings []SelectedToppingDTO `json:"selectedToppings" binding:"omitempty,dive"`
}

// CreateOrderDTO - equivalent to create-order.dto.ts
type CreateOrderDTO struct {
	UserID                string                 `json:"userId" binding:"required"`
	RestaurantID          string                 `json:"restaurantId" binding:"required,uuid"`
	AddressID             string                 `json:"addressId" binding:"required,uuid"`
	Total                 *float64               `json:"total" binding:"omitempty"`
	Note                  *string                `json:"note" binding:"omitempty"`
	PaymentMethod         *string                `json:"paymentMethod" binding:"omitempty"`
	PromotionCode         *string                `json:"promotionCode" binding:"omitempty"` // This is usually a string code like "SAVE20", not ID
	RequestedDeliveryTime *int                   `json:"requestedDeliveryTime" binding:"omitempty,min=30,max=1440"`
	DeliveryType          *string                `json:"deliveryType" binding:"omitempty,oneof=asap scheduled"` // 'asap' | 'scheduled'
	OrderDetails          []CreateOrderDetailDTO `json:"orderDetails" binding:"required,dive"`
}

// ToOrder converts DTO to Order entity (excludes OrderDetails logic which needs separate handling)
func (dto *CreateOrderDTO) ToOrder() *Order {
	o := &Order{
		UserID:       &dto.UserID,
		RestaurantID: &dto.RestaurantID,
		AddressID:    &dto.AddressID,
	}
	if dto.Total != nil {
		o.Total = *dto.Total
	}
	if dto.Note != nil {
		o.Note = *dto.Note
	}
	if dto.PaymentMethod != nil {
		o.PaymentMethod = *dto.PaymentMethod
	}
	if dto.DeliveryType != nil {
		o.DeliveryType = DeliveryType(*dto.DeliveryType)
	} else {
		o.DeliveryType = DeliveryTypeASAP
	}

	// Handle requested delivery time if needed (convert int minutes to time string or store as is?)
	// NestJS DTO has it as number (minutes). Entity has it as string (ISO).
	// Logic to convert minutes to actual time should be in service.

	return o
}

// UpdateOrderDTO - almost same as CreateOrder but used for updates
type UpdateOrderDTO struct {
	Status        *OrderStatus `json:"status" binding:"omitempty"`
	Note          *string      `json:"note" binding:"omitempty"`
	PaymentMethod *string      `json:"paymentMethod" binding:"omitempty"`
	IsPaid        *bool        `json:"isPaid" binding:"omitempty"`
	ShippingFee   *int         `json:"shippingFee" binding:"omitempty"`
	// Can add more fields from CreateOrderDTO if needed
}

func (dto *UpdateOrderDTO) ApplyToOrder(o *Order) {
	if dto.Status != nil {
		o.Status = *dto.Status
	}
	if dto.Note != nil {
		o.Note = *dto.Note
	}
	if dto.PaymentMethod != nil {
		o.PaymentMethod = *dto.PaymentMethod
	}
	if dto.IsPaid != nil {
		o.IsPaid = *dto.IsPaid
	}
	if dto.ShippingFee != nil {
		o.ShippingFee = dto.ShippingFee
	}
}

// PaymentDTO - equivalent to payment.dto.ts
type PaymentDTO struct {
	Method      string  `json:"method" binding:"required,oneof=credit_card paypal cash"`
	CardNumber  *string `json:"cardNumber" binding:"omitempty"`
	ExpiryDate  *string `json:"expiryDate" binding:"omitempty"`
	CVV         *string `json:"cvv" binding:"omitempty"`
	PaypalToken *string `json:"paypalToken" binding:"omitempty"`
}

// OrderResponse - API response DTO
type OrderResponse struct {
	ID                    string       `json:"id"`
	Total                 float64      `json:"total"`
	Note                  string       `json:"note,omitempty"`
	Status                OrderStatus  `json:"status"`
	PaymentMethod         string       `json:"paymentMethod,omitempty"`
	IsPaid                bool         `json:"isPaid"`
	DeliveryDistance      *float64     `json:"deliveryDistance,omitempty"`
	EstimatedDeliveryTime *int         `json:"estimatedDeliveryTime,omitempty"`
	DeliveryType          DeliveryType `json:"deliveryType,omitempty"`
	ShippingFee           *int         `json:"shippingFee,omitempty"`
	ShipperEarnings       *int         `json:"shipperEarnings,omitempty"`
	CreatedAt             time.Time    `json:"createdAt"`
	UpdatedAt             time.Time    `json:"updatedAt"`

	User          *UserResponse       `json:"user,omitempty"`
	Restaurant    *RestaurantResponse `json:"restaurant,omitempty"`
	Address       *Address            `json:"address,omitempty"`
	PromotionCode *PromotionResponse  `json:"promotionCode,omitempty"`
	Date          string              `json:"date,omitempty"`

	// OrderDetails will be handled in separate response struct or included here if needed
	// OrderDetails []OrderDetailResponse `json:"orderDetails,omitempty"`
}

func (o *Order) ToResponse() OrderResponse {
	resp := OrderResponse{
		ID:                    o.ID,
		Total:                 o.Total,
		Note:                  o.Note,
		Status:                o.Status,
		PaymentMethod:         o.PaymentMethod,
		IsPaid:                o.IsPaid,
		DeliveryDistance:      o.DeliveryDistance,
		EstimatedDeliveryTime: o.EstimatedDeliveryTime,
		DeliveryType:          o.DeliveryType,
		ShippingFee:           o.ShippingFee,
		ShipperEarnings:       o.ShipperEarnings,
		CreatedAt:             o.CreatedAt,
		UpdatedAt:             o.UpdatedAt,
		Date:                  o.Date,
		Address:               o.Address,
	}
	if o.User != nil {
		u := o.User.ToResponse()
		resp.User = &u
	}
	if o.Restaurant != nil {
		r := o.Restaurant.ToResponse()
		resp.Restaurant = &r
	}
	if o.PromotionCode != nil {
		p := o.PromotionCode.ToResponse()
		resp.PromotionCode = &p
	}
	return resp
}
