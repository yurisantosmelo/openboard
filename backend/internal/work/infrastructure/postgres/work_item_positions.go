package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

// ListColumnPositions returns the ordered Work Item IDs and positions in a Project Status column.
func (r *WorkItems) ListColumnPositions(ctx context.Context, projectID domain.ProjectID, statusID domain.StatusID) ([]domain.PositionedWorkItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, position
		FROM work_items
		WHERE project_id = $1 AND status_id = $2
		ORDER BY position ASC, created_at DESC, id DESC`,
		string(projectID), string(statusID))
	if err != nil {
		return nil, fmt.Errorf("list column positions: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.PositionedWorkItem, error) {
		var (
			id  string
			pos float64
		)
		if err := row.Scan(&id, &pos); err != nil {
			return domain.PositionedWorkItem{}, err
		}
		return domain.PositionedWorkItem{ID: domain.WorkItemID(id), Position: pos}, nil
	})
}

// RebalancePositions updates positions for every Work Item in positions atomically inside a transaction.
func (r *WorkItems) RebalancePositions(
	ctx context.Context,
	projectID domain.ProjectID,
	statusID domain.StatusID,
	positions map[domain.WorkItemID]float64,
) error {
	if len(positions) == 0 {
		return nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin rebalance positions: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for id, pos := range positions {
		if _, err := tx.Exec(ctx, `
			UPDATE work_items
			SET position = $1
			WHERE id = $2 AND project_id = $3 AND status_id = $4`,
			pos, string(id), string(projectID), string(statusID)); err != nil {
			return fmt.Errorf("rebalance position %s: %w", id, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit rebalance positions: %w", err)
	}
	return nil
}

// UpdateStatusPosition transitions a Work Item to statusID and updates its board position.
func (r *WorkItems) UpdateStatusPosition(ctx context.Context, id domain.WorkItemID, statusID domain.StatusID, position float64) (domain.WorkItem, error) {
	row := r.pool.QueryRow(ctx, `
		WITH updated AS (
			UPDATE work_items
			SET status_id = $2, position = $3, updated_at = NOW()
			WHERE id = $1
			RETURNING *
		)
		SELECT `+workItemSelectColumns+`
		FROM updated wi
		LEFT JOIN users u ON u.id = wi.assignee_id`,
		string(id), string(statusID), position)
	item, err := scanWorkItem(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.WorkItem{}, domain.ErrWorkItemNotFound
	}
	if err != nil {
		return domain.WorkItem{}, fmt.Errorf("transition work item position: %w", err)
	}
	return item, nil
}
