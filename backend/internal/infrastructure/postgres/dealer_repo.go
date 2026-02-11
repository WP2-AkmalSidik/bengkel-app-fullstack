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

type dealerRepo struct {
	db *pgxpool.Pool
}

// NewDealerRepo creates a new DealerRepository implementation.
func NewDealerRepo(db *pgxpool.Pool) repository.DealerRepository {
	return &dealerRepo{db: db}
}

func (r *dealerRepo) Create(ctx context.Context, d *entity.Dealer) error {
	d.ID = uuid.New()
	now := time.Now()
	d.CreatedAt = now
	d.UpdatedAt = now
	d.IsActive = true

	query := `
		INSERT INTO dealers (id, name, address, phone, email, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := r.db.Exec(ctx, query,
		d.ID, d.Name, d.Address, d.Phone, d.Email, d.IsActive, d.CreatedAt, d.UpdatedAt,
	)
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("inserting dealer: %w", err))
	}
	return nil
}

func (r *dealerRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.Dealer, error) {
	query := `
		SELECT id, name, address, phone, email, is_active, created_at, updated_at
		FROM dealers
		WHERE id = $1 AND deleted_at IS NULL`

	var d entity.Dealer
	err := r.db.QueryRow(ctx, query, id).Scan(
		&d.ID, &d.Name, &d.Address, &d.Phone, &d.Email, &d.IsActive, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NewNotFound("dealer", id.String())
		}
		return nil, apperror.NewDatabaseError(fmt.Errorf("querying dealer: %w", err))
	}
	return &d, nil
}

func (r *dealerRepo) List(ctx context.Context, params repository.ListParams) ([]entity.Dealer, int64, error) {
	countQuery := `SELECT COUNT(*) FROM dealers WHERE deleted_at IS NULL`
	dataQuery := `
		SELECT id, name, address, phone, email, is_active, created_at, updated_at
		FROM dealers
		WHERE deleted_at IS NULL`

	args := []interface{}{}
	argIdx := 1

	if params.Search != "" {
		filter := fmt.Sprintf(` AND (name ILIKE $%d OR address ILIKE $%d)`, argIdx, argIdx)
		countQuery += filter
		dataQuery += filter
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	var total int64
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)
	if err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("counting dealers: %w", err))
	}

	dataQuery += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	args = append(args, params.Limit(), params.Offset())

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, apperror.NewDatabaseError(fmt.Errorf("listing dealers: %w", err))
	}
	defer rows.Close()

	var dealers []entity.Dealer
	for rows.Next() {
		var d entity.Dealer
		if err := rows.Scan(
			&d.ID, &d.Name, &d.Address, &d.Phone, &d.Email, &d.IsActive, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, 0, apperror.NewDatabaseError(fmt.Errorf("scanning dealer: %w", err))
		}
		dealers = append(dealers, d)
	}
	return dealers, total, nil
}

func (r *dealerRepo) Update(ctx context.Context, d *entity.Dealer) error {
	d.UpdatedAt = time.Now()
	query := `
		UPDATE dealers
		SET name = $2, address = $3, phone = $4, email = $5, is_active = $6, updated_at = $7
		WHERE id = $1 AND deleted_at IS NULL`

	ct, err := r.db.Exec(ctx, query,
		d.ID, d.Name, d.Address, d.Phone, d.Email, d.IsActive, d.UpdatedAt,
	)
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("updating dealer: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFound("dealer", d.ID.String())
	}
	return nil
}

func (r *dealerRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE dealers SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL`
	ct, err := r.db.Exec(ctx, query, id, time.Now())
	if err != nil {
		return apperror.NewDatabaseError(fmt.Errorf("deleting dealer: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return apperror.NewNotFound("dealer", id.String())
	}
	return nil
}
