package entity

import (
	"time"

	"github.com/google/uuid"

	"bengkel-api/internal/domain/valueobject"
)

// Vehicle represents a registered vehicle in the system.
type Vehicle struct {
	ID           uuid.UUID                 `json:"id"`
	DealerID     uuid.UUID                 `json:"dealer_id"`
	PlateNumber  string                    `json:"plate_number"`
	Brand        string                    `json:"brand"`
	Model        string                    `json:"model"`
	Year         int                       `json:"year"`
	Color        string                    `json:"color,omitempty"`
	VIN          string                    `json:"vin,omitempty"`
	LastOdometer int                       `json:"last_odometer"`
	HealthStatus valueobject.VehicleStatus `json:"health_status"`
	CreatedAt    time.Time                 `json:"created_at"`
	UpdatedAt    time.Time                 `json:"updated_at"`
	DeletedAt    *time.Time                `json:"deleted_at,omitempty"`

	// Relations (populated when needed)
	Dealer         *Dealer         `json:"dealer,omitempty"`
	ServiceRecords []ServiceRecord `json:"service_records,omitempty"`
}

// UpdateHealthStatus determines vehicle health based on the latest service record.
func (v *Vehicle) UpdateHealthStatus(latestRecord *ServiceRecord) {
	if latestRecord == nil {
		v.HealthStatus = valueobject.StatusHealthy
		return
	}

	switch {
	case latestRecord.Status == valueobject.ServiceStatusInProgress:
		v.HealthStatus = valueobject.StatusInService
	case latestRecord.ServiceType == valueobject.ServiceTypeEmergency:
		v.HealthStatus = valueobject.StatusCritical
	case latestRecord.ServiceType == valueobject.ServiceTypeRepair && latestRecord.Status == valueobject.ServiceStatusPending:
		v.HealthStatus = valueobject.StatusNeedsService
	default:
		v.HealthStatus = valueobject.StatusHealthy
	}
}
