--liquibase formatted sql

--changeset openboard:20261128100001
--comment: Add persistent ordering position per Project Status column to Work Items.
ALTER TABLE work_items
    ADD COLUMN position DOUBLE PRECISION NOT NULL DEFAULT 0;

WITH ranked AS (
    SELECT id,
           ROW_NUMBER() OVER (PARTITION BY project_id, status_id ORDER BY created_at DESC, id DESC) * 1024.0 AS pos
    FROM work_items
)
UPDATE work_items wi
SET position = ranked.pos
FROM ranked
WHERE wi.id = ranked.id;

--rollback ALTER TABLE work_items DROP COLUMN position;
