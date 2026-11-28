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

const attachmentSelectColumns = `
	a.id::text, a.organization_id::text, a.project_id::text, a.work_item_id::text,
	a.uploaded_by::text, u.username, u.name,
	a.filename, a.content_type, a.size_bytes, a.storage_key, a.created_at`

// Attachments stores Work Item Attachment metadata in PostgreSQL.
type Attachments struct {
	pool *pgxpool.Pool
}

// NewAttachments returns an Attachments repository backed by pool.
func NewAttachments(pool *pgxpool.Pool) *Attachments {
	return &Attachments{pool: pool}
}

// List returns all Attachments of workItemID ordered chronologically.
func (r *Attachments) List(ctx context.Context, workItemID domain.WorkItemID) ([]domain.Attachment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+attachmentSelectColumns+`
		FROM work_item_attachments a
		JOIN users u ON u.id = a.uploaded_by
		WHERE a.work_item_id = $1
		ORDER BY a.created_at ASC, a.id ASC`, string(workItemID))
	if err != nil {
		return nil, fmt.Errorf("list work item attachments: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Attachment, error) {
		return scanAttachment(row)
	})
}

// Find returns one Attachment on workItemID, or domain.ErrAttachmentNotFound.
func (r *Attachments) Find(ctx context.Context, workItemID domain.WorkItemID, id domain.AttachmentID) (domain.Attachment, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+attachmentSelectColumns+`
		FROM work_item_attachments a
		JOIN users u ON u.id = a.uploaded_by
		WHERE a.work_item_id = $1 AND a.id = $2`, string(workItemID), string(id))
	att, err := scanAttachment(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Attachment{}, domain.ErrAttachmentNotFound
	}
	if err != nil {
		return domain.Attachment{}, fmt.Errorf("find work item attachment: %w", err)
	}
	return att, nil
}

// Create inserts a Work Item Attachment metadata row.
func (r *Attachments) Create(ctx context.Context, in application.NewAttachment) (domain.Attachment, error) {
	row := r.pool.QueryRow(ctx, `
		WITH inserted AS (
			INSERT INTO work_item_attachments (
				organization_id, project_id, work_item_id, uploaded_by,
				filename, content_type, size_bytes, storage_key
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING *
		)
		SELECT `+attachmentSelectColumns+`
		FROM inserted a
		JOIN users u ON u.id = a.uploaded_by`,
		string(in.OrganizationID), string(in.ProjectID), string(in.WorkItemID), string(in.UploadedBy),
		in.Filename, in.ContentType, in.SizeBytes, in.StorageKey)
	att, err := scanAttachment(row)
	if err != nil {
		return domain.Attachment{}, fmt.Errorf("create work item attachment: %w", err)
	}
	return att, nil
}

// Delete removes an Attachment row from workItemID.
func (r *Attachments) Delete(ctx context.Context, workItemID domain.WorkItemID, id domain.AttachmentID) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM work_item_attachments
		WHERE work_item_id = $1 AND id = $2`, string(workItemID), string(id))
	if err != nil {
		return fmt.Errorf("delete work item attachment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrAttachmentNotFound
	}
	return nil
}

func scanAttachment(row pgx.Row) (domain.Attachment, error) {
	var (
		a                                            domain.Attachment
		id, orgID, projectID, workItemID, uploadedBy string
	)
	if err := row.Scan(
		&id, &orgID, &projectID, &workItemID, &uploadedBy,
		&a.UploaderUsername, &a.UploaderName,
		&a.Filename, &a.ContentType, &a.SizeBytes, &a.StorageKey, &a.CreatedAt,
	); err != nil {
		return domain.Attachment{}, err
	}
	a.ID = domain.AttachmentID(id)
	a.OrganizationID = domain.OrganizationID(orgID)
	a.ProjectID = domain.ProjectID(projectID)
	a.WorkItemID = domain.WorkItemID(workItemID)
	a.UploadedBy = domain.UserID(uploadedBy)
	return a, nil
}
