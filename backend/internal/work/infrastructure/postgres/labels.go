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
	uxLabelProjectName = "ux_project_labels_project_name"
	labelSelectColumns = `id::text, project_id::text, name, color, created_at, updated_at`
)

// Labels stores Project Labels and Work Item Label associations in PostgreSQL.
type Labels struct {
	pool *pgxpool.Pool
}

// NewLabels returns a Labels repository backed by pool.
func NewLabels(pool *pgxpool.Pool) *Labels {
	return &Labels{pool: pool}
}

// List returns all Labels in projectID ordered by name ignoring case.
func (r *Labels) List(ctx context.Context, projectID domain.ProjectID) ([]domain.Label, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+labelSelectColumns+`
		FROM project_labels
		WHERE project_id = $1
		ORDER BY lower(name), id`, string(projectID))
	if err != nil {
		return nil, fmt.Errorf("list project labels: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Label, error) {
		return scanLabel(row)
	})
}

// Find returns one Label inside projectID, or domain.ErrLabelNotFound.
func (r *Labels) Find(ctx context.Context, projectID domain.ProjectID, id domain.LabelID) (domain.Label, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+labelSelectColumns+`
		FROM project_labels
		WHERE project_id = $1 AND id = $2`, string(projectID), string(id))
	lbl, err := scanLabel(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Label{}, domain.ErrLabelNotFound
	}
	if err != nil {
		return domain.Label{}, fmt.Errorf("find project label: %w", err)
	}
	return lbl, nil
}

// Create inserts a new Project Label.
func (r *Labels) Create(ctx context.Context, in application.NewLabel) (domain.Label, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO project_labels (project_id, name, color)
		VALUES ($1, $2, $3)
		RETURNING `+labelSelectColumns, string(in.ProjectID), in.Name, in.Color)
	lbl, err := scanLabel(row)
	if err != nil {
		return domain.Label{}, mapLabelError("create project label", err)
	}
	return lbl, nil
}

// Update saves name and color changes on a Project Label.
func (r *Labels) Update(ctx context.Context, in application.LabelUpdate) (domain.Label, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE project_labels
		SET name = $3, color = $4, updated_at = NOW()
		WHERE project_id = $1 AND id = $2
		RETURNING `+labelSelectColumns, string(in.ProjectID), string(in.ID), in.Name, in.Color)
	lbl, err := scanLabel(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Label{}, domain.ErrLabelNotFound
	}
	if err != nil {
		return domain.Label{}, mapLabelError("update project label", err)
	}
	return lbl, nil
}

// Delete removes a Project Label and cascades Work Item Label associations.
func (r *Labels) Delete(ctx context.Context, projectID domain.ProjectID, id domain.LabelID) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM project_labels
		WHERE project_id = $1 AND id = $2`, string(projectID), string(id))
	if err != nil {
		return fmt.Errorf("delete project label: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrLabelNotFound
	}
	return nil
}

// ListForWorkItem returns every Label attached to workItemID ordered by name.
func (r *Labels) ListForWorkItem(ctx context.Context, workItemID domain.WorkItemID) ([]domain.Label, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT pl.id::text, pl.project_id::text, pl.name, pl.color, pl.created_at, pl.updated_at
		FROM work_item_labels wil
		JOIN project_labels pl ON pl.id = wil.label_id
		WHERE wil.work_item_id = $1
		ORDER BY lower(pl.name), pl.id`, string(workItemID))
	if err != nil {
		return nil, fmt.Errorf("list work item labels: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Label, error) {
		return scanLabel(row)
	})
}

// Attach links labelID to workItemID inside projectID.
func (r *Labels) Attach(ctx context.Context, projectID domain.ProjectID, workItemID domain.WorkItemID, labelID domain.LabelID) (domain.Label, error) {
	row := r.pool.QueryRow(ctx, `
		WITH inserted AS (
			INSERT INTO work_item_labels (work_item_id, label_id, project_id)
			VALUES ($1, $2, $3)
			RETURNING label_id
		)
		SELECT pl.id::text, pl.project_id::text, pl.name, pl.color, pl.created_at, pl.updated_at
		FROM inserted i
		JOIN project_labels pl ON pl.id = i.label_id`,
		string(workItemID), string(labelID), string(projectID))
	lbl, err := scanLabel(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return domain.Label{}, domain.ErrWorkItemLabelExists
		}
		return domain.Label{}, fmt.Errorf("attach work item label: %w", err)
	}
	return lbl, nil
}

// Detach removes labelID from workItemID.
func (r *Labels) Detach(ctx context.Context, workItemID domain.WorkItemID, labelID domain.LabelID) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM work_item_labels
		WHERE work_item_id = $1 AND label_id = $2`, string(workItemID), string(labelID))
	if err != nil {
		return fmt.Errorf("detach work item label: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrLabelNotFound
	}
	return nil
}

func scanLabel(row pgx.Row) (domain.Label, error) {
	var (
		lbl           domain.Label
		id, projectID string
	)
	if err := row.Scan(&id, &projectID, &lbl.Name, &lbl.Color, &lbl.CreatedAt, &lbl.UpdatedAt); err != nil {
		return domain.Label{}, err
	}
	lbl.ID = domain.LabelID(id)
	lbl.ProjectID = domain.ProjectID(projectID)
	return lbl, nil
}

func mapLabelError(op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == uxLabelProjectName {
		return domain.ErrLabelNameInUse
	}
	return fmt.Errorf("%s: %w", op, err)
}
