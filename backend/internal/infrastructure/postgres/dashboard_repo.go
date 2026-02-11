package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"bengkel-api/internal/domain/repository"
	"bengkel-api/pkg/apperror"
)

type dashboardRepo struct {
	db *pgxpool.Pool
}

// NewDashboardRepo creates a new DashboardRepository implementation.
func NewDashboardRepo(db *pgxpool.Pool) repository.DashboardRepository {
	return &dashboardRepo{db: db}
}

func (r *dashboardRepo) GetTotalVehicles(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM vehicles WHERE deleted_at IS NULL`).Scan(&count)
	if err != nil {
		return 0, apperror.NewDatabaseError(fmt.Errorf("counting vehicles: %w", err))
	}
	return count, nil
}

func (r *dashboardRepo) GetTotalMechanics(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM mechanics WHERE deleted_at IS NULL`).Scan(&count)
	if err != nil {
		return 0, apperror.NewDatabaseError(fmt.Errorf("counting mechanics: %w", err))
	}
	return count, nil
}

func (r *dashboardRepo) GetTotalServiceRecords(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM service_records WHERE deleted_at IS NULL`).Scan(&count)
	if err != nil {
		return 0, apperror.NewDatabaseError(fmt.Errorf("counting service records: %w", err))
	}
	return count, nil
}

func (r *dashboardRepo) GetTotalDealers(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM dealers WHERE deleted_at IS NULL`).Scan(&count)
	if err != nil {
		return 0, apperror.NewDatabaseError(fmt.Errorf("counting dealers: %w", err))
	}
	return count, nil
}

func (r *dashboardRepo) GetMonthlyServiceCount(ctx context.Context, months int) ([]repository.MonthlyCount, error) {
	query := `
		SELECT TO_CHAR(service_date, 'YYYY-MM') AS month, COUNT(*) AS count
		FROM service_records
		WHERE deleted_at IS NULL
		  AND service_date >= DATE_TRUNC('month', CURRENT_DATE) - ($1::int::text || ' months')::INTERVAL
		GROUP BY month
		ORDER BY month`

	rows, err := r.db.Query(ctx, query, months)
	if err != nil {
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying monthly service count: %w", err))
	}
	defer rows.Close()

	var results []repository.MonthlyCount
	for rows.Next() {
		var mc repository.MonthlyCount
		if err := rows.Scan(&mc.Month, &mc.Count); err != nil {
			return nil, apperror.NewDatabaseError(fmt.Errorf("scanning monthly count: %w", err))
		}
		results = append(results, mc)
	}
	return results, nil
}

func (r *dashboardRepo) GetTopMechanics(ctx context.Context, limit int) ([]repository.MechanicStats, error) {
	query := `
		SELECT sr.mechanic_id, m.name, COUNT(*) AS total_jobs
		FROM service_records sr
		JOIN mechanics m ON sr.mechanic_id = m.id
		WHERE sr.deleted_at IS NULL
		GROUP BY sr.mechanic_id, m.name
		ORDER BY total_jobs DESC
		LIMIT $1`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying top mechanics: %w", err))
	}
	defer rows.Close()

	var results []repository.MechanicStats
	for rows.Next() {
		var ms repository.MechanicStats
		if err := rows.Scan(&ms.MechanicID, &ms.MechanicName, &ms.TotalJobs); err != nil {
			return nil, apperror.NewDatabaseError(fmt.Errorf("scanning mechanic stats: %w", err))
		}
		results = append(results, ms)
	}
	return results, nil
}

func (r *dashboardRepo) GetRevenueByMonth(ctx context.Context, months int) ([]repository.MonthlyRevenue, error) {
	query := `
		SELECT TO_CHAR(service_date, 'YYYY-MM') AS month, COALESCE(SUM(cost), 0) AS revenue
		FROM service_records
		WHERE deleted_at IS NULL
		  AND service_date >= DATE_TRUNC('month', CURRENT_DATE) - ($1::int::text || ' months')::INTERVAL
		GROUP BY month
		ORDER BY month`

	rows, err := r.db.Query(ctx, query, months)
	if err != nil {
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying revenue by month: %w", err))
	}
	defer rows.Close()

	var results []repository.MonthlyRevenue
	for rows.Next() {
		var mr repository.MonthlyRevenue
		if err := rows.Scan(&mr.Month, &mr.Revenue); err != nil {
			return nil, apperror.NewDatabaseError(fmt.Errorf("scanning monthly revenue: %w", err))
		}
		results = append(results, mr)
	}
	return results, nil
}
