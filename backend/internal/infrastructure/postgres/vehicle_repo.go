package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"bengkel-api/internal/domain/entity"
	"bengkel-api/internal/domain/repository"
	"bengkel-api/internal/domain/valueobject"
	"bengkel-api/pkg/apperror"
)

type vehicleRepo struct {
	db *pgxpool.Pool
}

// NewVehicleRepo creates a new VehicleRepository implementation.
func NewVehicleRepo(db *pgxpool.Pool) repository.VehicleRepository {
	return &vehicleRepo{db: db}
}

func (r *vehicleRepo) Create(ctx context.Context, v *entity.Vehicle) error {
	v.ID = uuid.New()
	now := time.Now()
	v.CreatedAt = now
	v.UpdatedAt = now
	if v.HealthStatus == "" {
		v.HealthStatus = valueobject.StatusHealthy
	}

	query := `
		INSERT INTO vehicles (id, dealer_id, plate_number, brand, model, year, color, vin, last_odometer, health_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	_, err := r.db.Exec(ctx, query,
		v.ID, v.DealerID, v.PlateNumber, v.Brand, v.Model, v.Year,
		v.Color, v.VIN, v.LastOdometer, v.HealthStatus, v.CreatedAt, v.UpdatedAt,
	)
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("inserting vehicle: %w", err))
	}
	return nil
}

func (r *vehicleRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.Vehicle, error) {
	query := `
		SELECT id, dealer_id, plate_number, brand, model, year, color, vin, last_odometer, health_status, created_at, updated_at
		FROM vehicles
		WHERE id = $1 AND deleted_at IS NULL`

	var v entity.Vehicle
	err := r.db.QueryRow(ctx, query, id).Scan(
		&v.ID, &v.DealerID, &v.PlateNumber, &v.Brand, &v.Model, &v.Year,
		&v.Color, &v.VIN, &v.LastOdometer, &v.HealthStatus, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NewNotFound("vehicle", id.String())
		}
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying vehicle: %w", err))
	}
	return &v, nil
}

func (r *vehicleRepo) GetByPlateNumber(ctx context.Context, plateNumber string) (*entity.Vehicle, error) {
	query := `
		SELECT id, dealer_id, plate_number, brand, model, year, color, vin, last_odometer, health_status, created_at, updated_at
		FROM vehicles
		WHERE plate_number = $1 AND deleted_at IS NULL`

	var v entity.Vehicle
	err := r.db.QueryRow(ctx, query, plateNumber).Scan(
		&v.ID, &v.DealerID, &v.PlateNumber, &v.Brand, &v.Model, &v.Year,
		&v.Color, &v.VIN, &v.LastOdometer, &v.HealthStatus, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NewNotFound("vehicle", plateNumber)
		}
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying vehicle by plate: %w", err))
	}
	return &v, nil
}

func (r *vehicleRepo) List(ctx context.Context, params repository.ListParams) ([]entity.Vehicle, int64, error) {
	countQuery := `SELECT COUNT(*) FROM vehicles WHERE deleted_at IS NULL`
	dataQuery := `
		SELECT id, dealer_id, plate_number, brand, model, year, color, vin, last_odometer, health_status, created_at, updated_at
		FROM vehicles
		WHERE deleted_at IS NULL`

	args := []interface{}{}
	argIdx := 1

	if params.Search != "" {
		filter := fmt.Sprintf(` AND (plate_number ILIKE $%d OR brand ILIKE $%d OR model ILIKE $%d)`, argIdx, argIdx, argIdx)
		countQuery += filter
		dataQuery += filter
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	var total int64
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)
	if err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("counting vehicles: %w", err))
	}

	dataQuery += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	args = append(args, params.Limit(), params.Offset())

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("listing vehicles: %w", err))
	}
	defer rows.Close()

	var vehicles []entity.Vehicle
	for rows.Next() {
		var v entity.Vehicle
		if err := rows.Scan(
			&v.ID, &v.DealerID, &v.PlateNumber, &v.Brand, &v.Model, &v.Year,
			&v.Color, &v.VIN, &v.LastOdometer, &v.HealthStatus, &v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, 0, apperror.NewDatabaseError(fmt.Errorf("scanning vehicle: %w", err))
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, total, nil
}

func (r *vehicleRepo) ListByDealerID(ctx context.Context, dealerID uuid.UUID, params repository.ListParams) ([]entity.Vehicle, int64, error) {
	countQuery := `SELECT COUNT(*) FROM vehicles WHERE dealer_id = $1 AND deleted_at IS NULL`
	dataQuery := `
		SELECT id, dealer_id, plate_number, brand, model, year, color, vin, last_odometer, health_status, created_at, updated_at
		FROM vehicles
		WHERE dealer_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	var total int64
	if err := r.db.QueryRow(ctx, countQuery, dealerID).Scan(&total); err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("counting vehicles by dealer: %w", err))
	}

	rows, err := r.db.Query(ctx, dataQuery, dealerID, params.Limit(), params.Offset())
	if err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("listing vehicles by dealer: %w", err))
	}
	defer rows.Close()

	var vehicles []entity.Vehicle
	for rows.Next() {
		var v entity.Vehicle
		if err := rows.Scan(
			&v.ID, &v.DealerID, &v.PlateNumber, &v.Brand, &v.Model, &v.Year,
			&v.Color, &v.VIN, &v.LastOdometer, &v.HealthStatus, &v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, 0, apperror.NewDatabaseError(fmt.Errorf("scanning vehicle: %w", err))
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, total, nil
}

func (r *vehicleRepo) Update(ctx context.Context, v *entity.Vehicle) error {
	v.UpdatedAt = time.Now()
	query := `
		UPDATE vehicles
		SET dealer_id = $2, plate_number = $3, brand = $4, model = $5, year = $6,
		    color = $7, vin = $8, last_odometer = $9, health_status = $10, updated_at = $11
		WHERE id = $1 AND deleted_at IS NULL`

	ct, err := r.db.Exec(ctx, query,
		v.ID, v.DealerID, v.PlateNumber, v.Brand, v.Model, v.Year,
		v.Color, v.VIN, v.LastOdometer, v.HealthStatus, v.UpdatedAt,
	)
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("updating vehicle: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFound("vehicle", v.ID.String())
	}
	return nil
}

func (r *vehicleRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE vehicles SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL`
	ct, err := r.db.Exec(ctx, query, id, time.Now())
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("deleting vehicle: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFound("vehicle", id.String())
	}
	return nil
}

func (r *vehicleRepo) CountByStatus(ctx context.Context) (map[string]int64, error) {
	query := `
		SELECT health_status, COUNT(*)
		FROM vehicles
		WHERE deleted_at IS NULL
		GROUP BY health_status`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, apperror.NewDatabaseError(fmt.Errorf("counting vehicles by status: %w", err))
	}
	defer rows.Close()

	result := make(map[string]int64)
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, apperror.NewDatabaseError(fmt.Errorf("scanning status count: %w", err))
		}
		result[status] = count
	}
	return result, nil
}
