package usecase

import (
	"context"

	"bengkel-api/internal/domain/repository"
	"bengkel-api/pkg/logger"
)

// DashboardStats holds all dashboard statistics.
type DashboardStats struct {
	TotalVehicles       int64                       `json:"total_vehicles"`
	TotalMechanics      int64                       `json:"total_mechanics"`
	TotalServiceRecords int64                       `json:"total_service_records"`
	TotalDealers        int64                       `json:"total_dealers"`
	VehiclesByStatus    map[string]int64            `json:"vehicles_by_status"`
	ServicesByStatus    map[string]int64            `json:"services_by_status"`
	MonthlyServices     []repository.MonthlyCount   `json:"monthly_services"`
	TopMechanics        []repository.MechanicStats  `json:"top_mechanics"`
	MonthlyRevenue      []repository.MonthlyRevenue `json:"monthly_revenue"`
}

// DashboardUsecase handles dashboard business logic.
type DashboardUsecase struct {
	dashboardRepo repository.DashboardRepository
	vehicleRepo   repository.VehicleRepository
	serviceRepo   repository.ServiceRecordRepository
	log           *logger.Logger
}

// NewDashboardUsecase creates a new DashboardUsecase.
func NewDashboardUsecase(
	dr repository.DashboardRepository,
	vr repository.VehicleRepository,
	sr repository.ServiceRecordRepository,
	log *logger.Logger,
) *DashboardUsecase {
	return &DashboardUsecase{
		dashboardRepo: dr,
		vehicleRepo:   vr,
		serviceRepo:   sr,
		log:           log,
	}
}

func (u *DashboardUsecase) GetStats(ctx context.Context) (*DashboardStats, error) {
	u.log.Info(ctx, "fetching dashboard statistics")

	stats := &DashboardStats{}
	var err error

	stats.TotalVehicles, err = u.dashboardRepo.GetTotalVehicles(ctx)
	if err != nil {
		return nil, err
	}

	stats.TotalMechanics, err = u.dashboardRepo.GetTotalMechanics(ctx)
	if err != nil {
		return nil, err
	}

	stats.TotalServiceRecords, err = u.dashboardRepo.GetTotalServiceRecords(ctx)
	if err != nil {
		return nil, err
	}

	stats.TotalDealers, err = u.dashboardRepo.GetTotalDealers(ctx)
	if err != nil {
		return nil, err
	}

	stats.VehiclesByStatus, err = u.vehicleRepo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}

	stats.ServicesByStatus, err = u.serviceRepo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}

	stats.MonthlyServices, err = u.dashboardRepo.GetMonthlyServiceCount(ctx, 12)
	if err != nil {
		return nil, err
	}

	stats.TopMechanics, err = u.dashboardRepo.GetTopMechanics(ctx, 5)
	if err != nil {
		return nil, err
	}

	stats.MonthlyRevenue, err = u.dashboardRepo.GetRevenueByMonth(ctx, 12)
	if err != nil {
		return nil, err
	}

	return stats, nil
}
