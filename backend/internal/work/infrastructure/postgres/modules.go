package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/elyosemite/openboard/backend/internal/work/application"
	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

const (
	uxModuleProjectName = "ux_project_modules_project_name"
	moduleSelectColumns = `id::text, project_id::text, name, description, status, start_date, target_date, created_at, updated_at`
)

// Modules stores Project Modules in PostgreSQL.
type Modules struct {
	pool *pgxpool.Pool
}

// NewModules returns a Modules repository backed by pool.
func NewModules(pool *pgxpool.Pool) *Modules {
	return &Modules{pool: pool}
}

// List returns all Modules of projectID ordered by name ignoring case.
func (r *Modules) List(ctx context.Context, projectID domain.ProjectID) ([]domain.Module, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+moduleSelectColumns+`
		FROM project_modules
		WHERE project_id = $1
		ORDER BY lower(name), id`, string(projectID))
	if err != nil {
		return nil, fmt.Errorf("list project modules: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Module, error) {
		return scanModule(row)
	})
}

// Find returns one Module inside projectID, or domain.ErrModuleNotFound.
func (r *Modules) Find(ctx context.Context, projectID domain.ProjectID, id domain.ModuleID) (domain.Module, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+moduleSelectColumns+`
		FROM project_modules
		WHERE project_id = $1 AND id = $2`, string(projectID), string(id))
	m, err := scanModule(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Module{}, domain.ErrModuleNotFound
	}
	if err != nil {
		return domain.Module{}, fmt.Errorf("find project module: %w", err)
	}
	return m, nil
}

// Create inserts a new Project Module.
func (r *Modules) Create(ctx context.Context, in application.NewModule) (domain.Module, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO project_modules (project_id, name, description, status, start_date, target_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+moduleSelectColumns,
		string(in.ProjectID), in.Name, in.Description, string(in.Status), in.StartDate, in.TargetDate)
	m, err := scanModule(row)
	if err != nil {
		return domain.Module{}, mapModuleError("create project module", err)
	}
	return m, nil
}

// Update saves changes to a Project Module.
func (r *Modules) Update(ctx context.Context, in application.ModuleUpdate) (domain.Module, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE project_modules
		SET name = $3, description = $4, status = $5, start_date = $6, target_date = $7, updated_at = NOW()
		WHERE project_id = $1 AND id = $2
		RETURNING `+moduleSelectColumns,
		string(in.ProjectID), string(in.ID), in.Name, in.Description, string(in.Status), in.StartDate, in.TargetDate)
	m, err := scanModule(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Module{}, domain.ErrModuleNotFound
	}
	if err != nil {
		return domain.Module{}, mapModuleError("update project module", err)
	}
	return m, nil
}

// Delete removes a Project Module; Work Items keep existing with module_id cleared.
func (r *Modules) Delete(ctx context.Context, projectID domain.ProjectID, id domain.ModuleID) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM project_modules
		WHERE project_id = $1 AND id = $2`, string(projectID), string(id))
	if err != nil {
		return fmt.Errorf("delete project module: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrModuleNotFound
	}
	return nil
}

func scanModule(row pgx.Row) (domain.Module, error) {
	var (
		m                     domain.Module
		id, projectID, status string
	)
	if err := row.Scan(
		&id, &projectID, &m.Name, &m.Description, &status,
		&m.StartDate, &m.TargetDate, &m.CreatedAt, &m.UpdatedAt,
	); err != nil {
		return domain.Module{}, err
	}
	m.ID = domain.ModuleID(id)
	m.ProjectID = domain.ProjectID(projectID)
	m.Status = domain.ModuleStatus(status)
	return m, nil
}

func mapModuleError(op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == uxModuleProjectName {
		return domain.ErrModuleNameInUse
	}
	return fmt.Errorf("%s: %w", op, err)
}

func nullableModuleID(id *domain.ModuleID) *string {
	if id == nil {
		return nil
	}
	s := string(*id)
	return &s
}
