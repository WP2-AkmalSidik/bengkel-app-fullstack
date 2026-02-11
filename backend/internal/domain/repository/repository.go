package repository

import (
	"context"

	"github.com/google/uuid"

	"bengkel-api/internal/domain/entity"
)

// ListParams holds common pagination/filter parameters.
type ListParams struct {
	Page    int
	PerPage int
	Search  string
}

// Offset calculates the SQL offset from page and per_page.
func (p ListParams) Offset() int {
	if p.Page <= 0 {
		p.Page = 1
	}
	return (p.Page - 1) * p.PerPage
}

// Limit returns the per_page value with a default.
func (p ListParams) Limit() int {
	if p.PerPage <= 0 {
		return 10
	}
	if p.PerPage > 100 {
		return 100
	}
	return p.PerPage
}

// DealerRepository defines the contract for dealer data access.
type DealerRepository interface {
	Create(ctx context.Context, dealer *entity.Dealer) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Dealer, error)
	List(ctx context.Context, params ListParams) ([]entity.Dealer, int64, error)
	Update(ctx context.Context, dealer *entity.Dealer) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// MechanicRepository defines the contract for mechanic data access.
type MechanicRepository interface {
	Create(ctx context.Context, mechanic *entity.Mechanic) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Mechanic, error)
	List(ctx context.Context, params ListParams) ([]entity.Mechanic, int64, error)
	ListByDealerID(ctx context.Context, dealerID uuid.UUID, params ListParams) ([]entity.Mechanic, int64, error)
	Update(ctx context.Context, mechanic *entity.Mechanic) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// VehicleRepository defines the contract for vehicle data access.
type VehicleRepository interface {
	Create(ctx context.Context, vehicle *entity.Vehicle) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Vehicle, error)
	GetByPlateNumber(ctx context.Context, plateNumber string) (*entity.Vehicle, error)
	List(ctx context.Context, params ListParams) ([]entity.Vehicle, int64, error)
	ListByDealerID(ctx context.Context, dealerID uuid.UUID, params ListParams) ([]entity.Vehicle, int64, error)
	Update(ctx context.Context, vehicle *entity.Vehicle) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByStatus(ctx context.Context) (map[string]int64, error)
}

// ServiceRecordRepository defines the contract for service record data access.
type ServiceRecordRepository interface {
	Create(ctx context.Context, record *entity.ServiceRecord) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.ServiceRecord, error)
	List(ctx context.Context, params ListParams) ([]entity.ServiceRecord, int64, error)
	ListByVehicleID(ctx context.Context, vehicleID uuid.UUID, params ListParams) ([]entity.ServiceRecord, int64, error)
	ListByMechanicID(ctx context.Context, mechanicID uuid.UUID, params ListParams) ([]entity.ServiceRecord, int64, error)
	Update(ctx context.Context, record *entity.ServiceRecord) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetLatestByVehicleID(ctx context.Context, vehicleID uuid.UUID) (*entity.ServiceRecord, error)
	CountByStatus(ctx context.Context) (map[string]int64, error)
	GetRecentRecords(ctx context.Context, limit int) ([]entity.ServiceRecord, error)
}

// DashboardRepository defines the contract for dashboard statistics.
type DashboardRepository interface {
	GetTotalVehicles(ctx context.Context) (int64, error)
	GetTotalMechanics(ctx context.Context) (int64, error)
	GetTotalServiceRecords(ctx context.Context) (int64, error)
	GetTotalDealers(ctx context.Context) (int64, error)
	GetMonthlyServiceCount(ctx context.Context, months int) ([]MonthlyCount, error)
	GetTopMechanics(ctx context.Context, limit int) ([]MechanicStats, error)
	GetRevenueByMonth(ctx context.Context, months int) ([]MonthlyRevenue, error)
}

// MonthlyCount holds service count grouped by month.
type MonthlyCount struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

// MechanicStats holds mechanic performance stats.
type MechanicStats struct {
	MechanicID   uuid.UUID `json:"mechanic_id"`
	MechanicName string    `json:"mechanic_name"`
	TotalJobs    int64     `json:"total_jobs"`
}

// MonthlyRevenue holds revenue grouped by month.
type MonthlyRevenue struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
}
