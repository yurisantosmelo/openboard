--liquibase formatted sql

--changeset openboard:20261128100002
--comment: Index Work Items by Project, Status and persistent board position.
CREATE INDEX ix_work_items_project_status_position
    ON work_items (project_id, status_id, position ASC, created_at DESC, id DESC);

--rollback DROP INDEX ix_work_items_project_status_position;
