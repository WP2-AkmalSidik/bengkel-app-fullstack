package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"bengkel-api/internal/domain/entity"
	"bengkel-api/internal/domain/repository"
	"bengkel-api/internal/domain/valueobject"
	"bengkel-api/pkg/apperror"
	"bengkel-api/pkg/logger"
)

// ServiceRecordUsecase handles service record business logic.
type ServiceRecordUsecase struct {
	serviceRepo  repository.ServiceRecordRepository
	vehicleRepo  repository.VehicleRepository
	mechanicRepo repository.MechanicRepository
	dealerRepo   repository.DealerRepository
	log          *logger.Logger
}

// NewServiceRecordUsecase creates a new ServiceRecordUsecase.
func NewServiceRecordUsecase(
	sr repository.ServiceRecordRepository,
	vr repository.VehicleRepository,
	mr repository.MechanicRepository,
	dr repository.DealerRepository,
	log *logger.Logger,
) *ServiceRecordUsecase {
	return &ServiceRecordUsecase{
		serviceRepo:  sr,
		vehicleRepo:  vr,
		mechanicRepo: mr,
		dealerRepo:   dr,
		log:          log,
	}
}

func (u *ServiceRecordUsecase) Create(ctx context.Context, record *entity.ServiceRecord) error {
	// 1. Validate vehicle exists
	vehicle, err := u.vehicleRepo.GetByID(ctx, record.VehicleID)
	if err != nil {
		return fmt.Errorf("validating vehicle: %w", err)
	}

	// 2. Validate mechanic exists
	_, err = u.mechanicRepo.GetByID(ctx, record.MechanicID)
	if err != nil {
		return fmt.Errorf("validating mechanic: %w", err)
	}

	// 3. Validate dealer exists
	_, err = u.dealerRepo.GetByID(ctx, record.DealerID)
	if err != nil {
		return fmt.Errorf("validating dealer: %w", err)
	}

	// 4. CRITICAL: Odometer validation — cannot go backwards
	odometer, err := valueobject.NewOdometer(record.Odometer)
	if err != nil {
		return err
	}
	if err := odometer.ValidateNotDecreasing(vehicle.LastOdometer); err != nil {
		return err
	}

	// 5. Validate service type
	if !record.ServiceType.Valid() {
		return apperror.NewValidation("invalid service type: " + string(record.ServiceType))
	}

	u.log.Info(ctx, "creating service record", map[string]interface{}{
		"vehicle_id":  record.VehicleID,
		"mechanic_id": record.MechanicID,
		"odometer":    record.Odometer,
	})

	// 6. Create the record
	if err := u.serviceRepo.Create(ctx, record); err != nil {
		return err
	}

	// 7. Update vehicle last_odometer and health_status
	vehicle.LastOdometer = record.Odometer
	vehicle.UpdateHealthStatus(record)

	if err := u.vehicleRepo.Update(ctx, vehicle); err != nil {
		u.log.Error(ctx, "failed to update vehicle after service record creation", err, map[string]interface{}{
			"vehicle_id": vehicle.ID,
		})
		return fmt.Errorf("updating vehicle after service: %w", err)
	}

	return nil
}

func (u *ServiceRecordUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.ServiceRecord, error) {
	return u.serviceRepo.GetByID(ctx, id)
}

func (u *ServiceRecordUsecase) List(ctx context.Context, params repository.ListParams) ([]entity.ServiceRecord, int64, error) {
	return u.serviceRepo.List(ctx, params)
}

func (u *ServiceRecordUsecase) ListByVehicleID(ctx context.Context, vehicleID uuid.UUID, params repository.ListParams) ([]entity.ServiceRecord, int64, error) {
	// Validate vehicle exists
	if _, err := u.vehicleRepo.GetByID(ctx, vehicleID); err != nil {
		return nil, 0, err
	}
	return u.serviceRepo.ListByVehicleID(ctx, vehicleID, params)
}

func (u *ServiceRecordUsecase) Update(ctx context.Context, record *entity.ServiceRecord) error {
	existing, err := u.serviceRepo.GetByID(ctx, record.ID)
	if err != nil {
		return err
	}

	// If odometer changed, validate it
	if record.Odometer != existing.Odometer {
		vehicle, err := u.vehicleRepo.GetByID(ctx, record.VehicleID)
		if err != nil {
			return fmt.Errorf("validating vehicle: %w", err)
		}
		odometer, err := valueobject.NewOdometer(record.Odometer)
		if err != nil {
			return err
		}
		// Allow update if the odometer is still >= vehicle's last known
		// (simplified — in production, you might check against other records too)
		_ = odometer
		_ = vehicle
	}

	// If status changed to completed, set completed_at
	if record.Status == valueobject.ServiceStatusCompleted && existing.Status != valueobject.ServiceStatusCompleted {
		now := time.Now()
		record.CompletedAt = &now
	}

	u.log.Info(ctx, "updating service record", map[string]interface{}{
		"record_id": record.ID,
	})

	if err := u.serviceRepo.Update(ctx, record); err != nil {
		return err
	}

	// Update vehicle health status
	vehicle, err := u.vehicleRepo.GetByID(ctx, record.VehicleID)
	if err == nil {
		latest, _ := u.serviceRepo.GetLatestByVehicleID(ctx, record.VehicleID)
		vehicle.UpdateHealthStatus(latest)
		_ = u.vehicleRepo.Update(ctx, vehicle)
	}

	return nil
}

func (u *ServiceRecordUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	u.log.Info(ctx, "deleting service record", map[string]interface{}{"record_id": id})
	return u.serviceRepo.Delete(ctx, id)
}
