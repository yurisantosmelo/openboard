--liquibase formatted sql

--changeset openboard:20261128100501
--comment: Project Modules group related Work Items into logical divisions (product-vision.md, ADR 0007, ADR 0010).
CREATE TABLE project_modules (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID         NOT NULL,
    name        VARCHAR(100) NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    status      VARCHAR(16)  NOT NULL DEFAULT 'planned',
    start_date  DATE,
    target_date DATE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

ALTER TABLE work_items
    ADD COLUMN module_id UUID;

--rollback ALTER TABLE work_items DROP COLUMN module_id;
--rollback DROP TABLE project_modules;
