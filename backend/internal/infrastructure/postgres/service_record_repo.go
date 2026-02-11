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
	"bengkel-api/pkg/apperror"
)

type serviceRecordRepo struct {
	db *pgxpool.Pool
}

// NewServiceRecordRepo creates a new ServiceRecordRepository implementation.
func NewServiceRecordRepo(db *pgxpool.Pool) repository.ServiceRecordRepository {
	return &serviceRecordRepo{db: db}
}

func (r *serviceRecordRepo) Create(ctx context.Context, sr *entity.ServiceRecord) error {
	sr.ID = uuid.New()
	now := time.Now()
	sr.CreatedAt = now
	sr.UpdatedAt = now

	query := `
		INSERT INTO service_records (id, vehicle_id, mechanic_id, dealer_id, odometer, service_type, description, parts_used, cost, status, service_date, completed_at, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`

	_, err := r.db.Exec(ctx, query,
		sr.ID, sr.VehicleID, sr.MechanicID, sr.DealerID, sr.Odometer,
		sr.ServiceType, sr.Description, sr.PartsUsed, sr.Cost, sr.Status,
		sr.ServiceDate, sr.CompletedAt, sr.Notes, sr.CreatedAt, sr.UpdatedAt,
	)
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("inserting service record: %w", err))
	}
	return nil
}

func (r *serviceRecordRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.ServiceRecord, error) {
	query := `
		SELECT sr.id, sr.vehicle_id, sr.mechanic_id, sr.dealer_id, sr.odometer, sr.service_type, sr.description,
		       sr.parts_used, sr.cost, sr.status, sr.service_date, sr.completed_at, sr.notes, sr.created_at, sr.updated_at,
		       v.plate_number, v.brand, v.model,
		       m.name AS mechanic_name,
		       d.name AS dealer_name
		FROM service_records sr
		LEFT JOIN vehicles v ON sr.vehicle_id = v.id
		LEFT JOIN mechanics m ON sr.mechanic_id = m.id
		LEFT JOIN dealers d ON sr.dealer_id = d.id
		WHERE sr.id = $1 AND sr.deleted_at IS NULL`

	var sr entity.ServiceRecord
	var platNumber, brand, model, mechanicName, dealerName string

	err := r.db.QueryRow(ctx, query, id).Scan(
		&sr.ID, &sr.VehicleID, &sr.MechanicID, &sr.DealerID, &sr.Odometer,
		&sr.ServiceType, &sr.Description, &sr.PartsUsed, &sr.Cost, &sr.Status,
		&sr.ServiceDate, &sr.CompletedAt, &sr.Notes, &sr.CreatedAt, &sr.UpdatedAt,
		&platNumber, &brand, &model, &mechanicName, &dealerName,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NewNotFound("service_record", id.String())
		}
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying service record: %w", err))
	}

	sr.Vehicle = &entity.Vehicle{PlateNumber: platNumber, Brand: brand, Model: model}
	sr.Mechanic = &entity.Mechanic{Name: mechanicName}
	sr.Dealer = &entity.Dealer{Name: dealerName}

	return &sr, nil
}

func (r *serviceRecordRepo) List(ctx context.Context, params repository.ListParams) ([]entity.ServiceRecord, int64, error) {
	countQuery := `SELECT COUNT(*) FROM service_records WHERE deleted_at IS NULL`

	var total int64
	if err := r.db.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("counting service records: %w", err))
	}

	dataQuery := `
		SELECT id, vehicle_id, mechanic_id, dealer_id, odometer, service_type, description,
		       parts_used, cost, status, service_date, completed_at, notes, created_at, updated_at
		FROM service_records
		WHERE deleted_at IS NULL
		ORDER BY service_date DESC, created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(ctx, dataQuery, params.Limit(), params.Offset())
	if err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("listing service records: %w", err))
	}
	defer rows.Close()

	var records []entity.ServiceRecord
	for rows.Next() {
		var sr entity.ServiceRecord
		if err := rows.Scan(
			&sr.ID, &sr.VehicleID, &sr.MechanicID, &sr.DealerID, &sr.Odometer,
			&sr.ServiceType, &sr.Description, &sr.PartsUsed, &sr.Cost, &sr.Status,
			&sr.ServiceDate, &sr.CompletedAt, &sr.Notes, &sr.CreatedAt, &sr.UpdatedAt,
		); err != nil {
			return nil, 0, apperror.NewDatabaseError(fmt.Errorf("scanning service record: %w", err))
		}
		records = append(records, sr)
	}
	return records, total, nil
}

func (r *serviceRecordRepo) ListByVehicleID(ctx context.Context, vehicleID uuid.UUID, params repository.ListParams) ([]entity.ServiceRecord, int64, error) {
	countQuery := `SELECT COUNT(*) FROM service_records WHERE vehicle_id = $1 AND deleted_at IS NULL`
	dataQuery := `
		SELECT id, vehicle_id, mechanic_id, dealer_id, odometer, service_type, description,
		       parts_used, cost, status, service_date, completed_at, notes, created_at, updated_at
		FROM service_records
		WHERE vehicle_id = $1 AND deleted_at IS NULL
		ORDER BY service_date DESC, created_at DESC
		LIMIT $2 OFFSET $3`

	var total int64
	if err := r.db.QueryRow(ctx, countQuery, vehicleID).Scan(&total); err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("counting service records by vehicle: %w", err))
	}

	rows, err := r.db.Query(ctx, dataQuery, vehicleID, params.Limit(), params.Offset())
	if err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("listing service records by vehicle: %w", err))
	}
	defer rows.Close()

	var records []entity.ServiceRecord
	for rows.Next() {
		var sr entity.ServiceRecord
		if err := rows.Scan(
			&sr.ID, &sr.VehicleID, &sr.MechanicID, &sr.DealerID, &sr.Odometer,
			&sr.ServiceType, &sr.Description, &sr.PartsUsed, &sr.Cost, &sr.Status,
			&sr.ServiceDate, &sr.CompletedAt, &sr.Notes, &sr.CreatedAt, &sr.UpdatedAt,
		); err != nil {
			return nil, 0, apperror.NewDatabaseError(fmt.Errorf("scanning service record: %w", err))
		}
		records = append(records, sr)
	}
	return records, total, nil
}

func (r *serviceRecordRepo) ListByMechanicID(ctx context.Context, mechanicID uuid.UUID, params repository.ListParams) ([]entity.ServiceRecord, int64, error) {
	countQuery := `SELECT COUNT(*) FROM service_records WHERE mechanic_id = $1 AND deleted_at IS NULL`
	dataQuery := `
		SELECT id, vehicle_id, mechanic_id, dealer_id, odometer, service_type, description,
		       parts_used, cost, status, service_date, completed_at, notes, created_at, updated_at
		FROM service_records
		WHERE mechanic_id = $1 AND deleted_at IS NULL
		ORDER BY service_date DESC, created_at DESC
		LIMIT $2 OFFSET $3`

	var total int64
	if err := r.db.QueryRow(ctx, countQuery, mechanicID).Scan(&total); err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("counting service records by mechanic: %w", err))
	}

	rows, err := r.db.Query(ctx, dataQuery, mechanicID, params.Limit(), params.Offset())
	if err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("listing service records by mechanic: %w", err))
	}
	defer rows.Close()

	var records []entity.ServiceRecord
	for rows.Next() {
		var sr entity.ServiceRecord
		if err := rows.Scan(
			&sr.ID, &sr.VehicleID, &sr.MechanicID, &sr.DealerID, &sr.Odometer,
			&sr.ServiceType, &sr.Description, &sr.PartsUsed, &sr.Cost, &sr.Status,
			&sr.ServiceDate, &sr.CompletedAt, &sr.Notes, &sr.CreatedAt, &sr.UpdatedAt,
		); err != nil {
			return nil, 0, apperror.NewDatabaseError(fmt.Errorf("scanning service record: %w", err))
		}
		records = append(records, sr)
	}
	return records, total, nil
}

func (r *serviceRecordRepo) Update(ctx context.Context, sr *entity.ServiceRecord) error {
	sr.UpdatedAt = time.Now()
	query := `
		UPDATE service_records
		SET vehicle_id = $2, mechanic_id = $3, dealer_id = $4, odometer = $5,
		    service_type = $6, description = $7, parts_used = $8, cost = $9,
		    status = $10, service_date = $11, completed_at = $12, notes = $13, updated_at = $14
		WHERE id = $1 AND deleted_at IS NULL`

	ct, err := r.db.Exec(ctx, query,
		sr.ID, sr.VehicleID, sr.MechanicID, sr.DealerID, sr.Odometer,
		sr.ServiceType, sr.Description, sr.PartsUsed, sr.Cost, sr.Status,
		sr.ServiceDate, sr.CompletedAt, sr.Notes, sr.UpdatedAt,
	)
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("updating service record: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFound("service_record", sr.ID.String())
	}
	return nil
}

func (r *serviceRecordRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE service_records SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL`
	ct, err := r.db.Exec(ctx, query, id, time.Now())
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("deleting service record: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFound("service_record", id.String())
	}
	return nil
}

func (r *serviceRecordRepo) GetLatestByVehicleID(ctx context.Context, vehicleID uuid.UUID) (*entity.ServiceRecord, error) {
	query := `
		SELECT id, vehicle_id, mechanic_id, dealer_id, odometer, service_type, description,
		       parts_used, cost, status, service_date, completed_at, notes, created_at, updated_at
		FROM service_records
		WHERE vehicle_id = $1 AND deleted_at IS NULL
		ORDER BY service_date DESC, created_at DESC
		LIMIT 1`

	var sr entity.ServiceRecord
	err := r.db.QueryRow(ctx, query, vehicleID).Scan(
		&sr.ID, &sr.VehicleID, &sr.MechanicID, &sr.DealerID, &sr.Odometer,
		&sr.ServiceType, &sr.Description, &sr.PartsUsed, &sr.Cost, &sr.Status,
		&sr.ServiceDate, &sr.CompletedAt, &sr.Notes, &sr.CreatedAt, &sr.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // No records yet, not an error
		}
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying latest service record: %w", err))
	}
	return &sr, nil
}

func (r *serviceRecordRepo) CountByStatus(ctx context.Context) (map[string]int64, error) {
	query := `
		SELECT status, COUNT(*)
		FROM service_records
		WHERE deleted_at IS NULL
		GROUP BY status`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, apperror.NewDatabaseError(fmt.Errorf("counting service records by status: %w", err))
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

func (r *serviceRecordRepo) GetRecentRecords(ctx context.Context, limit int) ([]entity.ServiceRecord, error) {
	query := `
		SELECT sr.id, sr.vehicle_id, sr.mechanic_id, sr.dealer_id, sr.odometer, sr.service_type,
		       sr.description, sr.parts_used, sr.cost, sr.status, sr.service_date,
		       sr.completed_at, sr.notes, sr.created_at, sr.updated_at,
		       v.plate_number, v.brand, v.model,
		       m.name AS mechanic_name
		FROM service_records sr
		LEFT JOIN vehicles v ON sr.vehicle_id = v.id
		LEFT JOIN mechanics m ON sr.mechanic_id = m.id
		WHERE sr.deleted_at IS NULL
		ORDER BY sr.created_at DESC
		LIMIT $1`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying recent records: %w", err))
	}
	defer rows.Close()

	var records []entity.ServiceRecord
	for rows.Next() {
		var sr entity.ServiceRecord
		var plateNumber, brand, model, mechanicName string
		if err := rows.Scan(
			&sr.ID, &sr.VehicleID, &sr.MechanicID, &sr.DealerID, &sr.Odometer,
			&sr.ServiceType, &sr.Description, &sr.PartsUsed, &sr.Cost, &sr.Status,
			&sr.ServiceDate, &sr.CompletedAt, &sr.Notes, &sr.CreatedAt, &sr.UpdatedAt,
			&plateNumber, &brand, &model, &mechanicName,
		); err != nil {
			return nil, apperror.NewDatabaseError(fmt.Errorf("scanning recent record: %w", err))
		}
		sr.Vehicle = &entity.Vehicle{PlateNumber: plateNumber, Brand: brand, Model: model}
		sr.Mechanic = &entity.Mechanic{Name: mechanicName}
		records = append(records, sr)
	}
	return records, nil
}
