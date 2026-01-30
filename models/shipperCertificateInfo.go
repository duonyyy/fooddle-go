package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ==================== ENUMS ====================

type CertificateStatus string

const (
	CertificateStatusPending  CertificateStatus = "PENDING"
	CertificateStatusApproved CertificateStatus = "APPROVED"
	CertificateStatusRejected CertificateStatus = "REJECTED"
)

// ==================== SHIPPER CERTIFICATE INFO ENTITY ====================

type ShipperCertificateInfo struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	CCCD          string            `json:"cccd,omitempty"`
	DriverLicense string            `json:"driverLicense,omitempty"`
	Status        CertificateStatus `gorm:"type:varchar(20);default:'PENDING'" json:"status"`
	VerifiedAt    *time.Time        `json:"verifiedAt,omitempty"`

	// Foreign Keys
	UserID *string `gorm:"column:user_id;type:varchar(28)" json:"userId,omitempty"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (ShipperCertificateInfo) TableName() string {
	return "shipper_certificate_infos"
}

func (sci *ShipperCertificateInfo) BeforeCreate(tx *gorm.DB) error {
	if sci.ID == "" {
		sci.ID = uuid.New().String()
	}
	return nil
}

// ==================== DTOs ====================

type CreateShipperCertificateDTO struct {
	UserID        string `json:"userId" binding:"required"`
	CCCD          string `json:"cccd" binding:"omitempty"`
	DriverLicense string `json:"driverLicense" binding:"omitempty"`
}

func (dto *CreateShipperCertificateDTO) ToCertificate() *ShipperCertificateInfo {
	return &ShipperCertificateInfo{
		UserID:        &dto.UserID,
		CCCD:          dto.CCCD,
		DriverLicense: dto.DriverLicense,
		Status:        CertificateStatusPending,
	}
}

type UpdateCertificateStatusDTO struct {
	Status CertificateStatus `json:"status" binding:"required"`
}

type ShipperCertificateResponse struct {
	ID            string            `json:"id"`
	UserID        string            `json:"userId"`
	CCCD          string            `json:"cccd,omitempty"`
	DriverLicense string            `json:"driverLicense,omitempty"`
	Status        CertificateStatus `json:"status"`
}

func (sci *ShipperCertificateInfo) ToResponse() ShipperCertificateResponse {
	resp := ShipperCertificateResponse{
		ID:            sci.ID,
		CCCD:          sci.CCCD,
		DriverLicense: sci.DriverLicense,
		Status:        sci.Status,
	}
	if sci.UserID != nil {
		resp.UserID = *sci.UserID
	}
	return resp
}
