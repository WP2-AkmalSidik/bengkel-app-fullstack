package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"bengkel-api/internal/domain/entity"
	"bengkel-api/internal/domain/repository"
	"bengkel-api/pkg/logger"
)

// DealerUsecase handles dealer business logic.
type DealerUsecase struct {
	dealerRepo repository.DealerRepository
	log        *logger.Logger
}

// NewDealerUsecase creates a new DealerUsecase.
func NewDealerUsecase(dr repository.DealerRepository, log *logger.Logger) *DealerUsecase {
	return &DealerUsecase{dealerRepo: dr, log: log}
}

func (u *DealerUsecase) Create(ctx context.Context, dealer *entity.Dealer) error {
	u.log.Info(ctx, "creating dealer", map[string]interface{}{"name": dealer.Name})
	return u.dealerRepo.Create(ctx, dealer)
}

func (u *DealerUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Dealer, error) {
	return u.dealerRepo.GetByID(ctx, id)
}

func (u *DealerUsecase) List(ctx context.Context, params repository.ListParams) ([]entity.Dealer, int64, error) {
	return u.dealerRepo.List(ctx, params)
}

func (u *DealerUsecase) Update(ctx context.Context, dealer *entity.Dealer) error {
	if _, err := u.dealerRepo.GetByID(ctx, dealer.ID); err != nil {
		return err
	}
	u.log.Info(ctx, "updating dealer", map[string]interface{}{"dealer_id": dealer.ID})
	return u.dealerRepo.Update(ctx, dealer)
}

func (u *DealerUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	u.log.Info(ctx, "deleting dealer", map[string]interface{}{"dealer_id": id})
	return u.dealerRepo.Delete(ctx, id)
}

// MechanicUsecase handles mechanic business logic.
type MechanicUsecase struct {
	mechanicRepo repository.MechanicRepository
	dealerRepo   repository.DealerRepository
	log          *logger.Logger
}

// NewMechanicUsecase creates a new MechanicUsecase.
func NewMechanicUsecase(mr repository.MechanicRepository, dr repository.DealerRepository, log *logger.Logger) *MechanicUsecase {
	return &MechanicUsecase{mechanicRepo: mr, dealerRepo: dr, log: log}
}

func (u *MechanicUsecase) Create(ctx context.Context, mechanic *entity.Mechanic) error {
	// Validate dealer exists
	if _, err := u.dealerRepo.GetByID(ctx, mechanic.DealerID); err != nil {
		return fmt.Errorf("validating dealer: %w", err)
	}
	u.log.Info(ctx, "creating mechanic", map[string]interface{}{
		"name":      mechanic.Name,
		"dealer_id": mechanic.DealerID,
	})
	return u.mechanicRepo.Create(ctx, mechanic)
}

func (u *MechanicUsecase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Mechanic, error) {
	return u.mechanicRepo.GetByID(ctx, id)
}

func (u *MechanicUsecase) List(ctx context.Context, params repository.ListParams) ([]entity.Mechanic, int64, error) {
	return u.mechanicRepo.List(ctx, params)
}

func (u *MechanicUsecase) Update(ctx context.Context, mechanic *entity.Mechanic) error {
	if _, err := u.mechanicRepo.GetByID(ctx, mechanic.ID); err != nil {
		return err
	}
	if _, err := u.dealerRepo.GetByID(ctx, mechanic.DealerID); err != nil {
		return fmt.Errorf("validating dealer: %w", err)
	}
	u.log.Info(ctx, "updating mechanic", map[string]interface{}{"mechanic_id": mechanic.ID})
	return u.mechanicRepo.Update(ctx, mechanic)
}

func (u *MechanicUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	u.log.Info(ctx, "deleting mechanic", map[string]interface{}{"mechanic_id": id})
	return u.mechanicRepo.Delete(ctx, id)
}
