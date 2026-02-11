package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"bengkel-api/internal/domain/entity"
	"bengkel-api/internal/domain/repository"
	"bengkel-api/pkg/apperror"
	"bengkel-api/pkg/logger"
)

// VehicleUsecase handles vehicle business logic.
type VehicleUsecase struct {
	vehicleRepo repository.VehicleRepository
	dealerRepo  repository.DealerRepository
	log         *logger.Logger
}

// NewVehicleUsecase creates a new VehicleUsecase.
func NewVehicleUsecase(vr repository.VehicleRepository, dr repository.DealerRepository, log *logger.Logger) *VehicleUsecase {
	return &VehicleUsecase{vehicleRepo: vr, dealerRepo: dr, log: log}
}

func (u *VehicleUsecase) Create(ctx context.Context, vehicle *entity.Vehicle) error {
	// Validate dealer exists
	_, err := u.dealerRepo.GetByID(ctx, vehicle.DealerID)
	if err != nil {
		return fmt.Errorf("validating dealer: %w", err)
	}

	// Check plate number uniqueness
	existing, err := u.vehicleRepo.GetByPlateNumber(ctx, vehicle.PlateNumber)
	if err == nil && existing != nil {
		return apperror.NewConflict("vehicle with this plate number already exists")
	}

	u.log.Info(ctx, "creating vehicle", map[string]interface{}{
		"plate_number": vehicle.PlateNumber,
		"dealer_id":    vehicle.DealerID,
	})

	return u.vehicleRepo.Create(ctx, vehicle)
}

func (u *VehicleUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Vehicle, error) {
	return u.vehicleRepo.GetByID(ctx, id)
}

func (u *VehicleUsecase) List(ctx context.Context, params repository.ListParams) ([]entity.Vehicle, int64, error) {
	return u.vehicleRepo.List(ctx, params)
}

func (u *VehicleUsecase) Update(ctx context.Context, vehicle *entity.Vehicle) error {
	// Verify vehicle exists
	existing, err := u.vehicleRepo.GetByID(ctx, vehicle.ID)
	if err != nil {
		return err
	}

	// Validate dealer exists if changed
	if vehicle.DealerID != existing.DealerID {
		_, err := u.dealerRepo.GetByID(ctx, vehicle.DealerID)
		if err != nil {
			return fmt.Errorf("validating dealer: %w", err)
		}
	}

	u.log.Info(ctx, "updating vehicle", map[string]interface{}{
		"vehicle_id": vehicle.ID,
	})

	return u.vehicleRepo.Update(ctx, vehicle)
}

func (u *VehicleUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	u.log.Info(ctx, "deleting vehicle", map[string]interface{}{"vehicle_id": id})
	return u.vehicleRepo.Delete(ctx, id)
}
