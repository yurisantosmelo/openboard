--liquibase formatted sql

--changeset openboard:20261128100301
--comment: Comments on Work Items preserving User authorship (CONTEXT.md, ADR 0007).
CREATE TABLE work_item_comments (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    work_item_id UUID        NOT NULL,
    project_id   UUID        NOT NULL,
    author_id    UUID        NOT NULL,
    body         TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

--rollback DROP TABLE work_item_comments;
