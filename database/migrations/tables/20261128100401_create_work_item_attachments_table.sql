--liquibase formatted sql

--changeset openboard:20261128100401
--comment: File attachments metadata on Work Items (ADR 0003, ADR 0007).
CREATE TABLE work_item_attachments (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID         NOT NULL,
    project_id      UUID         NOT NULL,
    work_item_id    UUID         NOT NULL,
    uploaded_by     UUID         NOT NULL,
    filename        VARCHAR(255) NOT NULL,
    content_type    VARCHAR(127) NOT NULL,
    size_bytes      BIGINT       NOT NULL,
    storage_key     VARCHAR(255) NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

--rollback DROP TABLE work_item_attachments;
