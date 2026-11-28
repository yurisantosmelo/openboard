package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/elyosemite/openboard/backend/internal/work/application"
	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

const commentSelectColumns = `
	c.id::text, c.work_item_id::text, c.project_id::text, c.author_id::text,
	u.username, u.name, c.body, c.created_at, c.updated_at`

// Comments stores Work Item Comments in PostgreSQL.
type Comments struct {
	pool *pgxpool.Pool
}

// NewComments returns a Comments repository backed by pool.
func NewComments(pool *pgxpool.Pool) *Comments {
	return &Comments{pool: pool}
}

// List returns one chronologically ordered page of Comments on workItemID.
func (r *Comments) List(ctx context.Context, workItemID domain.WorkItemID, page application.PageRequest) ([]domain.Comment, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM work_item_comments WHERE work_item_id = $1`, string(workItemID)).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count work item comments: %w", err)
	}
	rows, err := r.pool.Query(ctx, `
		SELECT `+commentSelectColumns+`
		FROM work_item_comments c
		JOIN users u ON u.id = c.author_id
		WHERE c.work_item_id = $1
		ORDER BY c.created_at ASC, c.id ASC
		LIMIT $2 OFFSET $3`, string(workItemID), page.Limit, page.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list work item comments: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Comment, error) {
		return scanComment(row)
	})
	if err != nil {
		return nil, 0, fmt.Errorf("scan work item comments: %w", err)
	}
	return items, total, nil
}

// Find returns one Comment on workItemID, or domain.ErrCommentNotFound.
func (r *Comments) Find(ctx context.Context, workItemID domain.WorkItemID, id domain.CommentID) (domain.Comment, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+commentSelectColumns+`
		FROM work_item_comments c
		JOIN users u ON u.id = c.author_id
		WHERE c.work_item_id = $1 AND c.id = $2`, string(workItemID), string(id))
	c, err := scanComment(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Comment{}, domain.ErrCommentNotFound
	}
	if err != nil {
		return domain.Comment{}, fmt.Errorf("find work item comment: %w", err)
	}
	return c, nil
}

// Create inserts a new Comment on a Work Item.
func (r *Comments) Create(ctx context.Context, in application.NewComment) (domain.Comment, error) {
	row := r.pool.QueryRow(ctx, `
		WITH inserted AS (
			INSERT INTO work_item_comments (work_item_id, project_id, author_id, body)
			VALUES ($1, $2, $3, $4)
			RETURNING *
		)
		SELECT `+commentSelectColumns+`
		FROM inserted c
		JOIN users u ON u.id = c.author_id`,
		string(in.WorkItemID), string(in.ProjectID), string(in.AuthorID), in.Body)
	c, err := scanComment(row)
	if err != nil {
		return domain.Comment{}, fmt.Errorf("create work item comment: %w", err)
	}
	return c, nil
}

// Update replaces a Comment's body.
func (r *Comments) Update(ctx context.Context, workItemID domain.WorkItemID, id domain.CommentID, body string) (domain.Comment, error) {
	row := r.pool.QueryRow(ctx, `
		WITH updated AS (
			UPDATE work_item_comments
			SET body = $3, updated_at = NOW()
			WHERE work_item_id = $1 AND id = $2
			RETURNING *
		)
		SELECT `+commentSelectColumns+`
		FROM updated c
		JOIN users u ON u.id = c.author_id`,
		string(workItemID), string(id), body)
	c, err := scanComment(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Comment{}, domain.ErrCommentNotFound
	}
	if err != nil {
		return domain.Comment{}, fmt.Errorf("update work item comment: %w", err)
	}
	return c, nil
}

// Delete removes one Comment from workItemID.
func (r *Comments) Delete(ctx context.Context, workItemID domain.WorkItemID, id domain.CommentID) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM work_item_comments
		WHERE work_item_id = $1 AND id = $2`, string(workItemID), string(id))
	if err != nil {
		return fmt.Errorf("delete work item comment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrCommentNotFound
	}
	return nil
}

func scanComment(row pgx.Row) (domain.Comment, error) {
	var (
		c                                 domain.Comment
		id, workItemID, projectID, author string
	)
	if err := row.Scan(
		&id, &workItemID, &projectID, &author,
		&c.AuthorUsername, &c.AuthorName, &c.Body, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return domain.Comment{}, err
	}
	c.ID = domain.CommentID(id)
	c.WorkItemID = domain.WorkItemID(workItemID)
	c.ProjectID = domain.ProjectID(projectID)
	c.AuthorID = domain.UserID(author)
	return c, nil
}
