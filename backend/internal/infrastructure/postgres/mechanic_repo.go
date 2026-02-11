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

type mechanicRepo struct {
	db *pgxpool.Pool
}

// NewMechanicRepo creates a new MechanicRepository implementation.
func NewMechanicRepo(db *pgxpool.Pool) repository.MechanicRepository {
	return &mechanicRepo{db: db}
}

func (r *mechanicRepo) Create(ctx context.Context, m *entity.Mechanic) error {
	m.ID = uuid.New()
	now := time.Now()
	m.CreatedAt = now
	m.UpdatedAt = now
	m.IsActive = true

	query := `
		INSERT INTO mechanics (id, dealer_id, name, phone, specialization, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(ctx, query,
		m.ID, m.DealerID, m.Name, m.Phone, m.Specialization, m.IsActive, m.CreatedAt, m.UpdatedAt,
	)
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("inserting mechanic: %w", err))
	}
	return nil
}

func (r *mechanicRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.Mechanic, error) {
	query := `
		SELECT m.id, m.dealer_id, m.name, m.phone, m.specialization, m.is_active, m.created_at, m.updated_at,
		       d.name AS dealer_name
		FROM mechanics m
		LEFT JOIN dealers d ON m.dealer_id = d.id
		WHERE m.id = $1 AND m.deleted_at IS NULL`

	var m entity.Mechanic
	var dealerName string

	err := r.db.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.DealerID, &m.Name, &m.Phone, &m.Specialization, &m.IsActive, &m.CreatedAt, &m.UpdatedAt,
		&dealerName,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NewNotFound("mechanic", id.String())
		}
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying mechanic: %w", err))
	}
	m.Dealer = &entity.Dealer{Name: dealerName}
	return &m, nil
}

func (r *mechanicRepo) List(ctx context.Context, params repository.ListParams) ([]entity.Mechanic, int64, error) {
	countQuery := `SELECT COUNT(*) FROM mechanics WHERE deleted_at IS NULL`
	dataQuery := `
		SELECT id, dealer_id, name, phone, specialization, is_active, created_at, updated_at
		FROM mechanics
		WHERE deleted_at IS NULL`

	args := []interface{}{}
	argIdx := 1

	if params.Search != "" {
		filter := fmt.Sprintf(` AND (name ILIKE $%d OR specialization ILIKE $%d)`, argIdx, argIdx)
		countQuery += filter
		dataQuery += filter
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	var total int64
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)
	if err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("counting mechanics: %w", err))
	}

	dataQuery += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	args = append(args, params.Limit(), params.Offset())

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("listing mechanics: %w", err))
	}
	defer rows.Close()

	var mechanics []entity.Mechanic
	for rows.Next() {
		var m entity.Mechanic
		if err := rows.Scan(
			&m.ID, &m.DealerID, &m.Name, &m.Phone, &m.Specialization, &m.IsActive, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, 0, apperror.NewDatabaseError(fmt.Errorf("scanning mechanic: %w", err))
		}
		mechanics = append(mechanics, m)
	}
	return mechanics, total, nil
}

func (r *mechanicRepo) ListByDealerID(ctx context.Context, dealerID uuid.UUID, params repository.ListParams) ([]entity.Mechanic, int64, error) {
	countQuery := `SELECT COUNT(*) FROM mechanics WHERE dealer_id = $1 AND deleted_at IS NULL`
	dataQuery := `
		SELECT id, dealer_id, name, phone, specialization, is_active, created_at, updated_at
		FROM mechanics
		WHERE dealer_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	var total int64
	if err := r.db.QueryRow(ctx, countQuery, dealerID).Scan(&total); err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("counting mechanics by dealer: %w", err))
	}

	rows, err := r.db.Query(ctx, dataQuery, dealerID, params.Limit(), params.Offset())
	if err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("listing mechanics by dealer: %w", err))
	}
	defer rows.Close()

	var mechanics []entity.Mechanic
	for rows.Next() {
		var m entity.Mechanic
		if err := rows.Scan(
			&m.ID, &m.DealerID, &m.Name, &m.Phone, &m.Specialization, &m.IsActive, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, 0, apperror.NewDatabaseError(fmt.Errorf("scanning mechanic: %w", err))
		}
		mechanics = append(mechanics, m)
	}
	return mechanics, total, nil
}

func (r *mechanicRepo) Update(ctx context.Context, m *entity.Mechanic) error {
	m.UpdatedAt = time.Now()
	query := `
		UPDATE mechanics
		SET dealer_id = $2, name = $3, phone = $4, specialization = $5, is_active = $6, updated_at = $7
		WHERE id = $1 AND deleted_at IS NULL`

	ct, err := r.db.Exec(ctx, query,
		m.ID, m.DealerID, m.Name, m.Phone, m.Specialization, m.IsActive, m.UpdatedAt,
	)
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("updating mechanic: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFound("mechanic", m.ID.String())
	}
	return nil
}

func (r *mechanicRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE mechanics SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL`
	ct, err := r.db.Exec(ctx, query, id, time.Now())
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("deleting mechanic: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFound("mechanic", id.String())
	}
	return nil
}
