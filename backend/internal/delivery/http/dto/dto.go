package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// === REQUEST DTOs ===

type CreateDealerRequest struct {
	Name    string `json:"name" validate:"required,min=2,max=255"`
	Address string `json:"address" validate:"omitempty,max=500"`
	Phone   string `json:"phone" validate:"omitempty,max=20"`
	Email   string `json:"email" validate:"omitempty,email"`
}

type UpdateDealerRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=255"`
	Address  string `json:"address" validate:"omitempty,max=500"`
	Phone    string `json:"phone" validate:"omitempty,max=20"`
	Email    string `json:"email" validate:"omitempty,email"`
	IsActive *bool  `json:"is_active" validate:"required"`
}

type CreateMechanicRequest struct {
	DealerID       uuid.UUID `json:"dealer_id" validate:"required,uuid"`
	Name           string    `json:"name" validate:"required,min=2,max=255"`
	Phone          string    `json:"phone" validate:"omitempty,max=20"`
	Specialization string    `json:"specialization" validate:"omitempty,max=100"`
}

type UpdateMechanicRequest struct {
	DealerID       uuid.UUID `json:"dealer_id" validate:"required,uuid"`
	Name           string    `json:"name" validate:"required,min=2,max=255"`
	Phone          string    `json:"phone" validate:"omitempty,max=20"`
	Specialization string    `json:"specialization" validate:"omitempty,max=100"`
	IsActive       *bool     `json:"is_active" validate:"required"`
}

type CreateVehicleRequest struct {
	DealerID    uuid.UUID `json:"dealer_id" validate:"required,uuid"`
	PlateNumber string    `json:"plate_number" validate:"required,min=2,max=20"`
	Brand       string    `json:"brand" validate:"required,min=1,max=100"`
	Model       string    `json:"model" validate:"required,min=1,max=100"`
	Year        int       `json:"year" validate:"required,gte=1900,lte=2100"`
	Color       string    `json:"color" validate:"omitempty,max=50"`
	VIN         string    `json:"vin" validate:"omitempty,max=50"`
}

type UpdateVehicleRequest struct {
	DealerID    uuid.UUID `json:"dealer_id" validate:"required,uuid"`
	PlateNumber string    `json:"plate_number" validate:"required,min=2,max=20"`
	Brand       string    `json:"brand" validate:"required,min=1,max=100"`
	Model       string    `json:"model" validate:"required,min=1,max=100"`
	Year        int       `json:"year" validate:"required,gte=1900,lte=2100"`
	Color       string    `json:"color" validate:"omitempty,max=50"`
	VIN         string    `json:"vin" validate:"omitempty,max=50"`
}

type CreateServiceRecordRequest struct {
	VehicleID   uuid.UUID       `json:"vehicle_id" validate:"required,uuid"`
	MechanicID  uuid.UUID       `json:"mechanic_id" validate:"required,uuid"`
	DealerID    uuid.UUID       `json:"dealer_id" validate:"required,uuid"`
	Odometer    int             `json:"odometer" validate:"required,gte=0"`
	ServiceType string          `json:"service_type" validate:"required,oneof=routine repair inspection emergency overhaul"`
	Description string          `json:"description" validate:"omitempty,max=1000"`
	PartsUsed   json.RawMessage `json:"parts_used" validate:"omitempty"`
	Cost        float64         `json:"cost" validate:"gte=0"`
	ServiceDate string          `json:"service_date" validate:"required"`
	Notes       string          `json:"notes" validate:"omitempty,max=1000"`
}

type UpdateServiceRecordRequest struct {
	MechanicID  uuid.UUID       `json:"mechanic_id" validate:"required,uuid"`
	Odometer    int             `json:"odometer" validate:"required,gte=0"`
	ServiceType string          `json:"service_type" validate:"required,oneof=routine repair inspection emergency overhaul"`
	Description string          `json:"description" validate:"omitempty,max=1000"`
	PartsUsed   json.RawMessage `json:"parts_used" validate:"omitempty"`
	Cost        float64         `json:"cost" validate:"gte=0"`
	Status      string          `json:"status" validate:"required,oneof=pending in_progress completed cancelled"`
	ServiceDate string          `json:"service_date" validate:"required"`
	Notes       string          `json:"notes" validate:"omitempty,max=1000"`
}

// === RESPONSE DTOs ===

type DealerResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MechanicResponse struct {
	ID             uuid.UUID `json:"id"`
	DealerID       uuid.UUID `json:"dealer_id"`
	Name           string    `json:"name"`
	Phone          string    `json:"phone"`
	Specialization string    `json:"specialization"`
	IsActive       bool      `json:"is_active"`
	DealerName     string    `json:"dealer_name,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type VehicleResponse struct {
	ID           uuid.UUID `json:"id"`
	DealerID     uuid.UUID `json:"dealer_id"`
	PlateNumber  string    `json:"plate_number"`
	Brand        string    `json:"brand"`
	Model        string    `json:"model"`
	Year         int       `json:"year"`
	Color        string    `json:"color"`
	VIN          string    `json:"vin"`
	LastOdometer int       `json:"last_odometer"`
	HealthStatus string    `json:"health_status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ServiceRecordResponse struct {
	ID           uuid.UUID       `json:"id"`
	VehicleID    uuid.UUID       `json:"vehicle_id"`
	MechanicID   uuid.UUID       `json:"mechanic_id"`
	DealerID     uuid.UUID       `json:"dealer_id"`
	Odometer     int             `json:"odometer"`
	ServiceType  string          `json:"service_type"`
	Description  string          `json:"description"`
	PartsUsed    json.RawMessage `json:"parts_used"`
	Cost         float64         `json:"cost"`
	Status       string          `json:"status"`
	ServiceDate  time.Time       `json:"service_date"`
	CompletedAt  *time.Time      `json:"completed_at,omitempty"`
	Notes        string          `json:"notes"`
	VehicleInfo  string          `json:"vehicle_info,omitempty"`
	MechanicName string          `json:"mechanic_name,omitempty"`
	DealerName   string          `json:"dealer_name,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}
