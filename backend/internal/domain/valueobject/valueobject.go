package valueobject

import "bengkel-api/pkg/apperror"

// VehicleStatus represents the health status of a vehicle.
type VehicleStatus string

const (
	StatusHealthy      VehicleStatus = "healthy"
	StatusNeedsService VehicleStatus = "needs_service"
	StatusInService    VehicleStatus = "in_service"
	StatusCritical     VehicleStatus = "critical"
)

// Valid checks if the status value is a recognized status.
func (s VehicleStatus) Valid() bool {
	switch s {
	case StatusHealthy, StatusNeedsService, StatusInService, StatusCritical:
		return true
	}
	return false
}

// String returns the string representation.
func (s VehicleStatus) String() string {
	return string(s)
}

// ServiceRecordStatus represents the status of a service record.
type ServiceRecordStatus string

const (
	ServiceStatusPending    ServiceRecordStatus = "pending"
	ServiceStatusInProgress ServiceRecordStatus = "in_progress"
	ServiceStatusCompleted  ServiceRecordStatus = "completed"
	ServiceStatusCancelled  ServiceRecordStatus = "cancelled"
)

// Valid checks if the status value is recognized.
func (s ServiceRecordStatus) Valid() bool {
	switch s {
	case ServiceStatusPending, ServiceStatusInProgress, ServiceStatusCompleted, ServiceStatusCancelled:
		return true
	}
	return false
}

// ServiceType represents the type of service performed.
type ServiceType string

const (
	ServiceTypeRoutine    ServiceType = "routine"
	ServiceTypeRepair     ServiceType = "repair"
	ServiceTypeInspection ServiceType = "inspection"
	ServiceTypeEmergency  ServiceType = "emergency"
	ServiceTypeOverhaul   ServiceType = "overhaul"
)

// Valid checks if the service type value is recognized.
func (s ServiceType) Valid() bool {
	switch s {
	case ServiceTypeRoutine, ServiceTypeRepair, ServiceTypeInspection, ServiceTypeEmergency, ServiceTypeOverhaul:
		return true
	}
	return false
}

// Odometer represents an odometer reading value object.
type Odometer struct {
	Value int
}

// NewOdometer creates a new odometer value with validation.
func NewOdometer(value int) (Odometer, error) {
	if value < 0 {
		return Odometer{}, apperror.NewValidation("odometer value cannot be negative")
	}
	return Odometer{Value: value}, nil
}

// ValidateNotDecreasing validates that new odometer is not less than previous.
func (o Odometer) ValidateNotDecreasing(previous int) error {
	if o.Value < previous {
		return apperror.NewBusinessRule(
			"odometer reading cannot be less than previous reading: " +
				"new=" + itoa(o.Value) + ", previous=" + itoa(previous),
		)
	}
	return nil
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
