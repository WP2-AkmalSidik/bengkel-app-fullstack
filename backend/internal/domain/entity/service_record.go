package entity

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"bengkel-api/internal/domain/valueobject"
)

// ServiceRecord represents a single service event for a vehicle.
type ServiceRecord struct {
	ID          uuid.UUID                       `json:"id"`
	VehicleID   uuid.UUID                       `json:"vehicle_id"`
	MechanicID  uuid.UUID                       `json:"mechanic_id"`
	DealerID    uuid.UUID                       `json:"dealer_id"`
	Odometer    int                             `json:"odometer"`
	ServiceType valueobject.ServiceType         `json:"service_type"`
	Description string                          `json:"description,omitempty"`
	PartsUsed   json.RawMessage                 `json:"parts_used,omitempty"`
	Cost        float64                         `json:"cost"`
	Status      valueobject.ServiceRecordStatus `json:"status"`
	ServiceDate time.Time                       `json:"service_date"`
	CompletedAt *time.Time                      `json:"completed_at,omitempty"`
	Notes       string                          `json:"notes,omitempty"`
	CreatedAt   time.Time                       `json:"created_at"`
	UpdatedAt   time.Time                       `json:"updated_at"`
	DeletedAt   *time.Time                      `json:"deleted_at,omitempty"`

	// Relations (populated when needed)
	Vehicle  *Vehicle  `json:"vehicle,omitempty"`
	Mechanic *Mechanic `json:"mechanic,omitempty"`
	Dealer   *Dealer   `json:"dealer,omitempty"`
}
